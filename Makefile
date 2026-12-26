VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo v1.0.0)
LDFLAGS := -s -w -X tally/internal/version.Version=$(VERSION)

.PHONY: dev test build-linux build-linux-arm64 build-win tidy detect

tidy:
	go mod tidy

dev:
	go run .

test:
	go test -v -race ./...

# Zero-CGO static Linux amd64 binary (single executable with embedded PWA)
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/tally-linux-amd64 .

# Zero-CGO static Linux arm64 binary
build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/tally-linux-arm64 .

# Zero-CGO Windows amd64 binary
build-win:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o dist/tally-windows-amd64.exe .

detect:
	npx -y impeccable detect web/dist/
