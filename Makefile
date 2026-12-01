.PHONY: check build dev clean

check:
	go vet ./...
	go -C content vet ./...
	go test -race ./...
	go -C content test -race ./ds ./testkit ./trace ./manifest
	go -C content test ./...
	pnpm --dir web test
	pnpm --dir web exec tsc --noEmit && pnpm --dir web build
	go build -tags embedweb -o bin/needcode ./cmd/needcode

build:
	pnpm --dir web build
	go build -tags embedweb -o bin/needcode ./cmd/needcode

dev:
	go run ./cmd/needcode

clean:
	rm -rf bin web/dist
