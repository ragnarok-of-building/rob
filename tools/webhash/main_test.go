package main

import (
	"strings"
	"testing"
)

func TestFill(t *testing.T) {
	h := map[string]string{"app.wasm": "aaa", "icons/index.json": "bbb"}
	out, err := fill(`<script src="app.wasm?v=__H:app.wasm__"></script><script>robHash = __HASHES__;</script>`, h)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `app.wasm?v=aaa"`) || !strings.Contains(out, `"icons/index.json":"bbb"`) {
		t.Errorf("got %s", out)
	}
	if _, err := fill(`x?v=__H:gone.js__ __HASHES__`, h); err == nil {
		t.Error("a file the site lacks went through")
	}
	if _, err := fill(`no map here`, h); err == nil {
		t.Error("a page without __HASHES__ went through")
	}
}
