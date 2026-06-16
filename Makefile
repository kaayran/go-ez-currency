.PHONY: test lint build run vuln

test:
	go test -race -cover ./...

lint:
	go tool golangci-lint run

vuln:
	go tool govulncheck ./...

build:
	go build -o bin/go-ez-currency ./cmd/go-ez-currency

run:
	go run ./cmd/go-ez-currency
