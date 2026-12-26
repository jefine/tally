.PHONY: dev test build-linux build-win tidy detect

tidy:
	go mod tidy

dev:
	go run .

test:
	go test -v -race ./...

# Zero-CGO static Linux binary (single executable with embedded PWA)
build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/tally-linux-amd64 .

# Zero-CGO static Linux ARM64 binary
build-linux-arm64:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o dist/tally-linux-arm64 .

# Zero-CGO Windows binary
build-win:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/tally-windows-amd64.exe .

detect:
	npx -y impeccable detect web/dist/
