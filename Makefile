# Culto — build orchestration
# Includes the bundled `sent` presentation tool (see sent/).

PREFIX ?= $(HOME)/.local
GO ?= go

.PHONY: all deps deps-go deps-system build build-sent install install-sent test clean help

help:
	@echo "Targets:"
	@echo "  deps          Download Go module dependencies"
	@echo "  deps-system   Install system libraries needed to build sent (apt, sudo)"
	@echo "  build-sent    Build the bundled sent tool"
	@echo "  install-sent  Install sent to $(PREFIX)/bin"
	@echo "  build         Build the culto TUI"
	@echo "  test          Run Go tests"
	@echo "  all           deps + build-sent + build"
	@echo "  clean         Clean build artifacts"

deps: deps-go

deps-go:
	$(GO) mod download

deps-system:
	sudo apt-get update
	sudo apt-get install -y build-essential libx11-dev libxft-dev libfontconfig1-dev libfreetype6-dev pkg-config

build-sent:
	$(MAKE) -C sent

install-sent: build-sent
	$(MAKE) -C sent install PREFIX=$(PREFIX)

build:
	$(GO) build -o $(PREFIX)/bin/culto-tui ./cmd/culto

test:
	$(GO) test ./...

all: deps build-sent build

clean:
	$(GO) clean ./...
	$(MAKE) -C sent clean
