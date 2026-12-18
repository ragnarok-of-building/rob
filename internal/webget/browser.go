//go:build js

package webget

import (
	"context"
	"errors"
	"strings"
	"syscall/js"
)

// do runs the browser's fetch. JS callbacks only hand results over a
// buffered channel: they must never block.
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
	h := map[string]string{}
	each := js.FuncOf(func(_ js.Value, args []js.Value) any {
		h[strings.ToLower(args[1].String())] = args[0].String() // forEach(value, name)
		return nil
	})
	res.Get("headers").Call("forEach", each) // synchronous
	each.Release()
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
	return &Response{Status: res.Get("status").Int(), header: h, Body: b}, nil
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
