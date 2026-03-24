BINARY ?= obs
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -X github.com/jdiegosierra/agent-observability-cli/internal/version.Version=$(VERSION) \
	-X github.com/jdiegosierra/agent-observability-cli/internal/version.Commit=$(COMMIT) \
	-X github.com/jdiegosierra/agent-observability-cli/internal/version.Date=$(DATE)

.PHONY: fmt format-check test vet build lint

fmt:
	gofmt -w $$(find . -type f -name '*.go' -not -path './dist/*')

format-check:
	test -z "$$(gofmt -l .)"

test:
	go test ./...

vet:
	go vet ./...

lint: format-check vet

build:
	mkdir -p bin
	go build -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/obs
