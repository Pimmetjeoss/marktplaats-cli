.PHONY: build test lint install clean

build:
	go build -o bin/marktplaats-pp-cli ./cmd/marktplaats-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/marktplaats-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/marktplaats-pp-mcp ./cmd/marktplaats-pp-mcp

install-mcp:
	go install ./cmd/marktplaats-pp-mcp

build-all: build build-mcp
