// webhash writes the web page's index.html (make web, last step) with each
// file's URL carrying a hash of its contents ("app.wasm?v=3f2a..."): a
// release then makes browsers download again only the files that changed
// (a data update leaves the program cached, and the reverse). GitHub Pages
// sends no long cache headers, but an unchanged URL is answered from the
// browser's cache or with a 304.
//
//	go run ./tools/webhash -page web/index.html -dir dist/web
//
// A file whose bytes change from build to build with the same contents
// (catalog.gob.gz: gob writes maps in a random order) comes with a
// file.sum holding its hash (tools/websplit writes it); webhash takes that
// and removes the .sum, which the site does not need.
//
// In the page, __HASHES__ becomes a JSON object {file: hash} (cmd/web reads
// it as window.robHash), __H:file__ that file's hash and __VERSION__ the
// -version given.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// indexes are the files of the picture folders whose names do not change
// with their contents (the pictures themselves are named by their hash).
var indexes = []string{"icons/index.json", "sprites/index.json"}

func main() {
	page := flag.String("page", "web/index.html", "the page to fill in")
	dir := flag.String("dir", "dist/web", "the site: hashes its files, writes index.html there")
	version := flag.String("version", "dev", "the release the window shows")
	flag.Parse()
	hashes, sums, err := hashFiles(*dir)
	if err != nil {
		fail(err)
	}
	src, err := os.ReadFile(*page)
	if err != nil {
		fail(err)
	}
	out, err := fill(strings.ReplaceAll(string(src), "__VERSION__", *version), hashes)
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(filepath.Join(*dir, "index.html"), []byte(out), 0o644); err != nil {
		fail(err)
	}
	for _, s := range sums {
		if err := os.Remove(s); err != nil {
			fail(err)
		}
	}
	fmt.Printf("index.html: %d files hashed\n", len(hashes))
}

// hashFiles hashes the site's top-level files (but the page) and the
// picture folders' indexes; it also returns the .sum files it used.
func hashFiles(dir string) (hashes map[string]string, sums []string, err error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	var names []string
	for _, e := range ents {
		n := e.Name()
		if e.Type().IsRegular() && n != "index.html" && !strings.HasPrefix(n, ".") && !strings.HasSuffix(n, ".sum") {
			names = append(names, n)
		}
	}
	for _, n := range indexes {
		if _, err := os.Stat(filepath.Join(dir, n)); err == nil {
			names = append(names, n)
		}
	}
	hashes = map[string]string{}
	for _, n := range names {
		path := filepath.Join(dir, n)
		if s, err := os.ReadFile(path + ".sum"); err == nil {
			hashes[n] = strings.TrimSpace(string(s))
			sums = append(sums, path+".sum")
			continue
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}
		sum := sha256.Sum256(b)
		hashes[n] = hex.EncodeToString(sum[:6])
	}
	return hashes, sums, nil
}

var token = regexp.MustCompile(`__H:([A-Za-z0-9._/-]+)__`)

// fill puts the hashes in the page; a __H:file__ of a file the site lacks
// is an error, so a renamed file cannot go out unversioned.
func fill(page string, hashes map[string]string) (string, error) {
	var missing []string
	page = token.ReplaceAllStringFunc(page, func(t string) string {
		name := token.FindStringSubmatch(t)[1]
		h, ok := hashes[name]
		if !ok {
			missing = append(missing, name)
		}
		return h
	})
	if len(missing) > 0 {
		return "", fmt.Errorf("webhash: the page names files the site lacks: %s", strings.Join(missing, ", "))
	}
	js, err := json.Marshal(hashes)
	if err != nil {
		return "", err
	}
	if !strings.Contains(page, "__HASHES__") {
		return "", fmt.Errorf("webhash: the page has no __HASHES__")
	}
	return strings.ReplaceAll(page, "__HASHES__", string(js)), nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
