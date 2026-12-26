.PHONY: run build test vet fmt

run:
	go run ./cmd/api

build:
	go build -o bin/voxy-api ./cmd/api

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w .
