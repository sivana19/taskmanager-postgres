.PHONY: run build test vet tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

test:
	go test ./... -v

vet:
	go vet ./...

tidy:
	go mod tidy
