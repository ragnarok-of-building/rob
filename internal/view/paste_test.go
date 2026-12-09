package view

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"ragnarok-of-building/internal/calc"
)

// fakePaste is a dpaste.com stand-in: POST /api/v2/ stores the form's
// content, GET /ID.txt returns it.
func fakePaste(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	store := map[string]string{}
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Method == http.MethodPost {
			if r.URL.Path != "/api/v2/" || r.FormValue("expiry_days") != "365" {
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}
			store["Ab12"] = r.FormValue("content")
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, srv.URL+"/Ab12\n")
			return
		}
		body, ok := store[strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), ".txt")]
		if !ok || !strings.HasSuffix(r.URL.Path, ".txt") {
			http.NotFound(w, r)
			return
		}
		io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestPasteRoundTrip(t *testing.T) {
	ps := fakePaste(t)
	s, err := newTestServer(Options{Catalog: testCatalog(), PasteURL: ps.URL})
	if err != nil {
		t.Fatal(err)
	}
	code := encodeBuild(calc.Build{Job: 4252, BaseLv: 250, JobLv: 50, Stats: [6]int{120, 1, 1, 1, 1, 1}})
	ctx := context.Background()
	id, err := s.createPaste(ctx, code, "**Build** · Nv. 250/50")
	if err != nil || id != "Ab12" {
		t.Fatalf("create: %q %v", id, err)
	}
	// The ID, the paste's link and the simulator's short link all read it.
	for _, l := range []string{"Ab12", ps.URL + "/Ab12", ps.URL + "/Ab12.txt", "https://site.example/ro/#p=Ab12"} {
		if got, _, err := s.readPaste(ctx, l); err != nil || got != code {
			t.Errorf("read %q: %q %v", l, got, err)
		}
	}
	// Other hosts are never fetched.
	for _, u := range []string{"https://evil.example/Ab12", ps.URL + "/../x", ps.URL + "/a/b", "", "file:///etc/passwd", "#p=Ab12/../x"} {
		if _, status, err := s.readPaste(ctx, u); err == nil || status != http.StatusBadRequest {
			t.Errorf("%q: %d %v", u, status, err)
		}
	}
	if _, status, _ := s.readPaste(ctx, ps.URL+"/Zz99"); status != http.StatusNotFound {
		t.Errorf("missing paste: %d", status)
	}
}

func TestFindBuildCode(t *testing.T) {
	code := encodeBuild(calc.Build{Job: 4252, BaseLv: 200})
	for _, text := range []string{
		"http://localhost:8080/build?b=" + code,
		"blah\n\n" + code + "\n",
		"zNotAValidCodeAtAll1234 then " + code,
	} {
		if got := findBuildCode([]byte(text)); got != code {
			t.Errorf("%q: got %q", text, got)
		}
	}
	if got := findBuildCode([]byte("nothing here")); got != "" {
		t.Errorf("found %q", got)
	}
}
