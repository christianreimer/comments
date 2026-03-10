BINARY  := comments
MODULE  := github.com/christianreimer/comments
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: build clean test vet fmt

build:
	go build -o $(BINARY) .

clean:
	rm -f $(BINARY)

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
