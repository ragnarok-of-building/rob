.PHONY: test vet web web-serve

# The release the program shows (the web page carries it; each of its
# files' URLs carries a hash of the file instead, see tools/webhash).
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

test:
	go test ./...

vet:
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./internal/... ./cmd/web

# The browser version: a static site in dist/web. app.wasm also goes out
# gzipped (the page unzips it), so the download is small on any host.
# index.html comes last: tools/webhash gives each file's URL its hash.
web:
	rm -rf dist/web && mkdir -p dist/web
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o dist/web/app.wasm ./cmd/web
	gzip -9 -k -n dist/web/app.wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/web/
	cp web/icon.png dist/web/icon.png
	go run ./tools/websplit -in data/gen/catalog.json.gz -out dist/web
	cp -r web/icons dist/web/icons
	cp -r web/sprites dist/web/sprites
	touch dist/web/.nojekyll
	go run ./tools/webhash -page web/index.html -dir dist/web -version $(VERSION)

# Serve dist/web on http://localhost:8080.
web-serve: web
	go run ./tools/webserve
