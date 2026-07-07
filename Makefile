BINARY := statview
DIST   := dist
PKG    := .

# Version stamped into the binary via ldflags. Override on release, e.g.
# `make release VERSION=v1.2.3`. Defaults to the current git description.
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/statview/cli/cmd.version=$(VERSION)

# Platforms to cross-compile for (GOOS/GOARCH).
PLATFORMS := darwin/arm64 darwin/amd64 linux/amd64 linux/arm64

.PHONY: build install test vet release clean

## build: compile a binary for the current platform into ./$(BINARY)
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) $(PKG)

## install: install the binary into your GOPATH/bin
install:
	go install $(PKG)

## test: run the test suite
test:
	go test ./...

## vet: run go vet
vet:
	go vet ./...

## release: cross-compile binaries for all platforms into ./$(DIST)
release: clean
	@mkdir -p $(DIST)
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; \
		out=$(DIST)/$(BINARY)-$$os-$$arch; \
		echo "building $$out"; \
		GOOS=$$os GOARCH=$$arch CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o $$out $(PKG); \
	done
	@echo "done -> $(DIST)/"

## clean: remove build artifacts
clean:
	rm -rf $(DIST) $(BINARY)
