GO ?= go

.PHONY: all generate generate-remote catalog-check test vet fmt fmt-check check

all: check

generate:
	$(GO) run ./cmd/generate

generate-remote:
	$(GO) run ./cmd/generate --remote

catalog-check:
	$(GO) run ./cmd/generate --check

test:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

fmt-check:
	@files=$$(gofmt -l .); if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

check: fmt-check vet test
