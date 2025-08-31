# Makefile for WireGuard Exporter
# Makefile для WireGuard Exporter

BINARY=wg_exporter
CMD=cmd/wg_exporter

.PHONY: all build run clean lint test

all: build

build:
	@echo "Building $(BINARY)..."
	@go build -o bin/$(BINARY) ./$(CMD)

run: build
	./bin/$(BINARY) --web.listen-address=":9586" --interval=10s

clean:
	@echo "Cleaning..."
	@rm -rf bin

lint:
	@golangci-lint run

test:
	@go test ./...
