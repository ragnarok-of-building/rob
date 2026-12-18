.PHONY: run test vet build linux appimage web web-serve

# The release the program shows (the web page carries it; each of its
# files' URLs carries a hash of the file instead, see tools/webhash).
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

run:
	go run ./cmd/app

test:
	go test ./...

vet:
	go vet ./...
	GOOS=js GOARCH=wasm go vet ./internal/... ./cmd/web

# The Windows program as released (icon, version, zip in dist/).
build:
	go run ./tools/buildexe

# Linux: build next to the repository's data/ and open the window.
linux:
	go build -o RagnarokOfBuilding ./cmd/app && ./RagnarokOfBuilding

# Linux: the AppImage as released (dist/RagnarokOfBuilding-<version>-x86_64.AppImage).
appimage:
	tools/appimage.sh

# The browser version: a static site in dist/web. app.wasm also goes out
# gzipped (the page unzips it), so the download is small on any host.
# index.html comes last: tools/webhash gives each file's URL its hash.
web:
	rm -rf dist/web && mkdir -p dist/web
	GOOS=js GOARCH=wasm go build -trimpath -ldflags="-s -w" -o dist/web/app.wasm ./cmd/web
	gzip -9 -k -n dist/web/app.wasm
	cp "$$(go env GOROOT)/lib/wasm/wasm_exec.js" dist/web/
	cp cmd/app/icon.png dist/web/icon.png
	go run ./tools/websplit -in data/gen/catalog.json.gz -out dist/web
	cp -r web/icons dist/web/icons
	cp -r web/sprites dist/web/sprites
	touch dist/web/.nojekyll
	go run ./tools/webhash -page web/index.html -dir dist/web -version $(VERSION)

# Serve dist/web on http://localhost:8080.
web-serve: web
	go run ./tools/webserve
