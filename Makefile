BIN := scope-to-md
PREFIX ?= /usr/local

.PHONY: build test vet fmt install check

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o dist/$(BIN) ./cmd/$(BIN)

test:
	go test ./... -count=1

vet:
	go vet ./...

fmt:
	gofmt -l ./cmd ./internal

check: fmt vet test
	test -z "$(gofmt -l ./cmd ./internal)"

install: build
	install -m 0755 dist/$(BIN) $(PREFIX)/bin/$(BIN)
