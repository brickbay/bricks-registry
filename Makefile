GO ?= go
PORT ?= 8080

.PHONY: all generate generate-remote catalog-check site-build site-serve test vet fmt fmt-check check

all: check

generate:
	$(GO) run ./cmd/generate

generate-remote:
	$(GO) run ./cmd/generate --remote

catalog-check:
	$(GO) run ./cmd/generate --check

site-build:
	$(GO) run ./cmd/site

site-serve: site-build
	python3 -m http.server $(PORT) --directory _site

test:
	$(GO) test -race ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w .

fmt-check:
	@files=$$(gofmt -l .); if [ -n "$$files" ]; then echo "gofmt needed:"; echo "$$files"; exit 1; fi

check: fmt-check vet test
