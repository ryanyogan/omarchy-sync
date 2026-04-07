.PHONY: build test vet lint install clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X github.com/basecamp/omarchy-sync/cmd.Version=$(VERSION)

build:
	go build -ldflags "$(LDFLAGS)" -o omarchy-sync .

test:
	go test ./...

vet:
	go vet ./...

lint: vet
	go run github.com/golangci/golangci-lint/cmd/golangci-lint@latest run

install: build
	mkdir -p ~/.local/bin
	cp omarchy-sync ~/.local/bin/omarchy-sync

clean:
	rm -f omarchy-sync
	go clean
