.PHONY: help fmt test lint build run

help:
	@echo "Targets: fmt test lint build run"

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

test:
	go test ./...

lint:
	go vet ./...

build:
	mkdir -p bin
	go build -o bin/marlow-api ./cmd/server

run:
	go run ./cmd/server
