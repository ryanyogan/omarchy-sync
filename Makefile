.PHONY: build test vet install clean

build:
	go build -o omarchy-sync .

test:
	go test ./...

vet:
	go vet ./...

install: build
	mkdir -p ~/.local/bin
	cp omarchy-sync ~/.local/bin/omarchy-sync

clean:
	rm -f omarchy-sync
	go clean
