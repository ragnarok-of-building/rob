//go:build !js

package webget

import (
	"bytes"
	"context"
	"io"
	"net/http"
)

func do(ctx context.Context, method string, r *Request) (*Response, error) {
	var body io.Reader
	if r.Body != nil {
		body = bytes.NewReader(r.Body)
	}
	req, err := http.NewRequestWithContext(ctx, method, r.URL, body)
	if err != nil {
		return nil, err
	}
	for k, v := range r.Header {
		req.Header.Set(k, v)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var rd io.Reader = res.Body
	if r.MaxBody > 0 {
		rd = io.LimitReader(rd, r.MaxBody)
	}
	b, err := io.ReadAll(rd)
	if err != nil {
		return nil, err
	}
	return &Response{Status: res.StatusCode, header: res.Header.Get, Body: b}, nil
}
