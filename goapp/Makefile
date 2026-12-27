SHELL := /bin/bash
MAKEFLAGS += --no-print-directory

GOLANGCI_LINT_VERSION ?= v2.15.0
BIN_DIR := $(CURDIR)/bin
GOLANGCI_LINT := $(BIN_DIR)/golangci-lint

.PHONY: dev
dev:
	@go run ./cmd/server --dev=true

.PHONY: run
run:
	@go run ./cmd/server

.PHONY: lint
lint:
	@"$(GOLANGCI_LINT)" version 2>/dev/null | grep -qF " version $(GOLANGCI_LINT_VERSION:v%=%) " || $(MAKE) install-tools
	@"$(GOLANGCI_LINT)" run

.PHONY: install-tools
install-tools:
	@echo "➡️  goapp: install golangci-lint $(GOLANGCI_LINT_VERSION)"
	@mkdir -p $(BIN_DIR)
	@GOBIN=$(BIN_DIR) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
