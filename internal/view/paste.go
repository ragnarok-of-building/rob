package view

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Builds can be shared as a paste on dpaste.com (anonymous, no key, and it
// answers pages from other sites, which paste.rs does not), like Path of
// Building's pastebin links: the paste holds the build summary and its
// share code. The short link is the simulator's own address with the
// paste's ID ("#p=ID"); a dpaste link pasted into Import works too.

const defaultPasteURL = "https://dpaste.com"

// pasteDays is how long a paste lives: the most dpaste keeps one.
const pasteDays = 365

// maxPasteText caps the summary sent along with the code.
const maxPasteText = 8 << 10

var (
	pasteID     = regexp.MustCompile(`^/([A-Za-z0-9]{1,32})(?:\.[A-Za-z0-9]{1,8})?$`)
	pasteInLink = regexp.MustCompile(`[?&#]p=([A-Za-z0-9]{1,32})$`)
	barePaste   = regexp.MustCompile(`^[A-Za-z0-9]{1,32}$`)
	codeInLink  = regexp.MustCompile(`[?&#]b=([A-Za-z0-9_-]+)`)
	codeInPaste = regexp.MustCompile(`\b(z[A-Za-z0-9_-]{16,}|eyJ[A-Za-z0-9_-]{16,})`)
)

var pasteHTTP = &http.Client{Timeout: 15 * time.Second}

func (s *Server) pasteBase() string {
	if s.opt.PasteURL != "" {
		return strings.TrimSuffix(s.opt.PasteURL, "/")
	}
	return defaultPasteURL
}

// createPaste stores text and the build code on the paste service and
// returns the paste's ID.
func (s *Server) createPaste(ctx context.Context, code, text string) (string, error) {
	text = strings.TrimSpace(text)
	if len(text) > maxPasteText {
		text = text[:maxPasteText]
	}
	// The code always goes in, on its own line, so Import finds it.
	form := url.Values{
		"content":     {text + "\n\n" + code + "\n"},
		"syntax":      {"text"},
		"title":       {"Ragnarok of Building"},
		"expiry_days": {fmt.Sprint(pasteDays)},
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, s.pasteBase()+"/api/v2/", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := pasteHTTP.Do(req)
	if err != nil {
		return "", fmt.Errorf("paste service unreachable: %w", err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
	id, err := s.pasteIDOf(strings.TrimSpace(string(out)))
	if res.StatusCode != http.StatusCreated || err != nil {
		return "", fmt.Errorf("paste service refused (%d)", res.StatusCode)
	}
	return id, nil
}

// pasteIDOf finds the paste ID in a link: a paste on the paste service,
// or a simulator link with "#p=ID". Links to other hosts are refused (the
// program never fetches them).
func (s *Server) pasteIDOf(link string) (string, error) {
	link = strings.TrimSpace(link)
	if m := pasteInLink.FindStringSubmatch(link); m != nil {
		return m[1], nil
	}
	if !strings.Contains(link, "://") {
		link = "https://" + link // "dpaste.com/Ab12"
	}
	u, err := url.Parse(link)
	if err != nil {
		return "", err
	}
	base, _ := url.Parse(s.pasteBase())
	if u.Host != base.Host || (u.Scheme != "https" && u.Scheme != base.Scheme) {
		return "", errors.New("not a paste link")
	}
	m := pasteID.FindStringSubmatch(u.Path)
	if m == nil {
		return "", errors.New("not a paste link")
	}
	return m[1], nil
}

// readPaste fetches a paste (its ID or link) and returns the build code in
// it; on error, the HTTP status that fits.
func (s *Server) readPaste(ctx context.Context, link string) (string, int, error) {
	id := link
	if !barePaste.MatchString(id) {
		var err error
		if id, err = s.pasteIDOf(link); err != nil {
			return "", http.StatusBadRequest, err
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, s.pasteBase()+"/"+id+".txt", nil)
	res, err := pasteHTTP.Do(req)
	if err != nil {
		return "", http.StatusBadGateway, errors.New("paste service unreachable")
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", http.StatusNotFound, fmt.Errorf("paste not found (%d)", res.StatusCode)
	}
	text, _ := io.ReadAll(io.LimitReader(res.Body, maxBuildBody*2))
	code := findBuildCode(text)
	if code == "" {
		return "", http.StatusUnprocessableEntity, errors.New("no build code in the paste")
	}
	return code, 0, nil
}

// findBuildCode returns the first valid build code in a text: from a
// simulator link (?b=...) or a bare code.
func findBuildCode(text []byte) string {
	var cands [][]byte
	for _, m := range codeInLink.FindAllSubmatch(text, -1) {
		cands = append(cands, m[1])
	}
	for _, m := range codeInPaste.FindAllSubmatch(text, -1) {
		cands = append(cands, m[1])
	}
	for _, c := range cands {
		if _, ok := decodeBuild(string(c)); ok {
			return string(c)
		}
	}
	return ""
}
