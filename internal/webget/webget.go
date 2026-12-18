// Package webget makes the program's few HTTP requests (pastes, Divine
// Pride, the web page's own files): with net/http natively, and with the
// browser's fetch in the web build, which keeps net/http and its TLS out
// of app.wasm (about 3 MB of it). The browser does TLS itself.
package webget

import (
	"context"
	"strings"
	"time"
)

// Status codes the callers check.
const (
	StatusOK              = 200
	StatusCreated         = 201
	StatusNotFound        = 404
	StatusUnauthorized    = 401
	StatusTooManyRequests = 429
)

// Request is one request. Method "" is GET.
type Request struct {
	Method  string
	URL     string
	Header  map[string]string
	Body    []byte
	Timeout time.Duration // 0: only ctx ends it
	MaxBody int64         // the body is cut there; 0: no cap
}

// Response is a whole response: status, headers and body.
type Response struct {
	Status int
	header map[string]string // lowercase names
	Body   []byte
}

// Header returns a response header ("" when absent); the name's case does
// not matter.
func (r *Response) Header(name string) string { return r.header[strings.ToLower(name)] }

// Do sends the request and reads the whole answer. A non-2xx status is no
// error: the caller reads Status.
func Do(ctx context.Context, r *Request) (*Response, error) {
	if r.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.Timeout)
		defer cancel()
	}
	method := r.Method
	if method == "" {
		method = "GET"
	}
	return do(ctx, method, r)
}

// Get is Do for a plain GET.
func Get(ctx context.Context, url string, timeout time.Duration, maxBody int64) (*Response, error) {
	return Do(ctx, &Request{URL: url, Timeout: timeout, MaxBody: maxBody})
}
