.PHONY: test lint build run vuln

# On Windows the executable needs a .exe suffix, otherwise PowerShell/cmd refuse
# to run it ("Cannot run a document"). Git Bash tolerates the bare name, but the
# native shells do not, so name the artifact accordingly.
BINARY := go-ez-currency
ifeq ($(OS),Windows_NT)
	BINARY := go-ez-currency.exe
endif

test:
	go test -race -cover ./...

lint:
	go tool golangci-lint run

vuln:
	go tool govulncheck ./...

build:
	go build -o bin/$(BINARY) ./cmd/go-ez-currency

run:
	go run ./cmd/go-ez-currency
