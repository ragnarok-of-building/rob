//go:build js

package webget

import (
	"context"
	"errors"
	"syscall/js"
)

// do runs the browser's fetch. The only JS callbacks are the promises'
// (called from the event loop, never during a call into JS), and they only
// hand results over a buffered channel: they must never block.
func do(ctx context.Context, method string, r *Request) (*Response, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	abort := js.Global().Get("AbortController").New()
	headers := js.Global().Get("Headers").New()
	for k, v := range r.Header {
		headers.Call("append", k, v)
	}
	opts := map[string]any{"method": method, "headers": headers, "signal": abort.Get("signal")}
	if r.Body != nil {
		arr := js.Global().Get("Uint8Array").New(len(r.Body))
		js.CopyBytesToJS(arr, r.Body)
		opts["body"] = arr
	}
	res, err := await(ctx, abort, js.Global().Call("fetch", r.URL, opts))
	if err != nil {
		return nil, err
	}
	// Headers are read when asked (headers.get), never copied with
	// headers.forEach: a callback from JS into Go in the middle of a call
	// from Go into JS runs Go's event handling on this goroutine's stack,
	// which crashed the page ("unexpected return pc for
	// runtime.handleEvent") when a mouse event came in meanwhile. Go's
	// own net/http for js walks the headers without callbacks too.
	resHeaders := res.Get("headers")
	header := func(name string) string {
		v := resHeaders.Call("get", name)
		if v.Type() != js.TypeString {
			return ""
		}
		return v.String()
	}
	buf, err := await(ctx, abort, res.Call("arrayBuffer"))
	if err != nil {
		return nil, err
	}
	n := buf.Get("byteLength").Int()
	if r.MaxBody > 0 && int64(n) > r.MaxBody {
		n = int(r.MaxBody)
	}
	b := make([]byte, n)
	js.CopyBytesToGo(b, js.Global().Get("Uint8Array").New(buf, 0, n))
	return &Response{Status: res.Get("status").Int(), header: header, Body: b}, nil
}

// await waits for a promise; when ctx ends first, it aborts the request
// and returns ctx's error.
func await(ctx context.Context, abort, p js.Value) (js.Value, error) {
	type result struct {
		v   js.Value
		err error
	}
	ch := make(chan result, 2)
	ok := js.FuncOf(func(_ js.Value, args []js.Value) any {
		ch <- result{v: args[0]}
		return nil
	})
	fail := js.FuncOf(func(_ js.Value, args []js.Value) any {
		msg := "request failed"
		if len(args) > 0 && args[0].Truthy() {
			msg = args[0].Call("toString").String()
		}
		ch <- result{err: errors.New(msg)}
		return nil
	})
	defer ok.Release()
	defer fail.Release()
	p.Call("then", ok, fail)
	select {
	case r := <-ch:
		return r.v, r.err
	case <-ctx.Done():
		abort.Call("abort")
		<-ch // the promise settles (rejected) right after the abort
		return js.Value{}, ctx.Err()
	}
}
