export GOTOOLCHAIN := go1.27.5
GOCMD         ?= go
GOLANGCI_LINT ?= golangci-lint
GOVULNCHECK   ?= govulncheck
GORELEASER    ?= goreleaser
FABER         ?= faber

APP      := sator
BIN_DIR  := bin
BIN      := $(BIN_DIR)/$(APP)
ENTRY    := ./cmd/sator
PKG_LIST := ./...

PREFIX        ?= $(HOME)/.local
BINDIR         = $(PREFIX)/bin
INSTALLED_BIN  = $(BINDIR)/$(APP)

DOCS_HOST ?= 127.0.0.1
DOCS_PORT ?= 3000

VERSION ?= dev
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo dev)
LDFLAGS ?= -s -w -X github.com/opus-domini/sator/pkg/sator.version=$(VERSION) -X github.com/opus-domini/sator/pkg/sator.commit=$(COMMIT)

COVERAGE_PROFILE ?= .work/tmp/coverage.out
COVERAGE_HTML    ?= .work/tmp/coverage.html
COVERAGE_PKGS    ?=
COVERAGE_MIN     ?= 75
FUZZ_TIME        ?= 15s

# Pinned local tool versions. Keep in sync with mise.toml.
GOLANGCI_LINT_VERSION ?= v2.15.0
GOVULNCHECK_VERSION   ?= v1.10.0
GOVULNCHECK_DB        ?= https://vuln.go.dev

.DEFAULT_GOAL := help

# --- Development -----------------------------------------------

.PHONY: docs-serve
docs-serve: ## Serve Docsify docs locally on loopback [blocking]
	@command -v python3 >/dev/null 2>&1 || { echo "error: python3 is not installed (required for make docs-serve)"; exit 1; }
	@echo "Serving docs at http://$(DOCS_HOST):$(DOCS_PORT) (Ctrl-C to stop)"
	python3 -m http.server --bind $(DOCS_HOST) -d docs $(DOCS_PORT)

# --- Build -----------------------------------------------------

.PHONY: build
build: check-go ## Build the sator binary into $(BIN_DIR)
	@mkdir -p "$(BIN_DIR)"
	CGO_ENABLED=0 $(GOCMD) build -trimpath -ldflags="$(LDFLAGS)" -o "$(BIN)" $(ENTRY)

# --- Quality ---------------------------------------------------

.PHONY: test
test: check-go ## Run Go tests with race detection and shuffle
	$(GOCMD) test -race -shuffle=on $(PKG_LIST)

.PHONY: test-short
test-short: check-go ## Run fast Go tests (-short) with race detection and shuffle
	$(GOCMD) test -short -race -shuffle=on $(PKG_LIST)

.PHONY: test-generated
test-generated: build ## Run first-build gates for Go, embedded web and standalone TypeScript starters
	./scripts/test-generated.sh "$(BIN)"

.PHONY: example
example: build ## Build and keep a working flag-service under .work/tmp
	./examples/flag-service/run.sh "$(abspath $(BIN))" keep

.PHONY: test-example
test-example: build ## Verify the Go and TypeScript feature lessons and their mutation controls
	./examples/flag-service/run.sh "$(abspath $(BIN))" test
	./examples/pulse-service/run.sh "$(abspath $(BIN))" test

.PHONY: test-coverage
test-coverage: check-go ## Run Go tests with race detection and coverage gate
	@mkdir -p "$(dir $(COVERAGE_PROFILE))"
	@pkgs="$(COVERAGE_PKGS)"; \
	if [ -z "$$pkgs" ]; then \
	  pkgs="$$($(GOCMD) list $(PKG_LIST) | grep -v '/cmd/' | paste -sd, - || true)"; \
	fi; \
	test -n "$$pkgs" || { echo "error: coverage package set is empty"; exit 1; }; \
	$(GOCMD) test -race -shuffle=on -covermode=atomic -coverpkg="$$pkgs" -coverprofile="$(COVERAGE_PROFILE)" $(PKG_LIST)
	@total=$$($(GOCMD) tool cover -func="$(COVERAGE_PROFILE)" | awk '/^total:/ {sub(/%/,"",$$3); print $$3}'); \
	awk -v t="$$total" -v min="$(COVERAGE_MIN)" 'BEGIN { \
	  if (t+0 < min+0) { printf "coverage %.1f%% is below the %s%% minimum\n", t, min; exit 1 } \
	  printf "coverage %.1f%% meets the %s%% minimum\n", t, min }'

.PHONY: coverage-html
coverage-html: check-go ## Generate HTML coverage report in $(COVERAGE_HTML)
	@test -f "$(COVERAGE_PROFILE)" || $(MAKE) test-coverage
	@mkdir -p "$(dir $(COVERAGE_HTML))"
	$(GOCMD) tool cover -html="$(COVERAGE_PROFILE)" -o "$(COVERAGE_HTML)"
	@abs="$$(cd "$(dir $(COVERAGE_HTML))" && pwd)/$$(basename "$(COVERAGE_HTML)")"; \
	echo "Coverage report: file://$$abs"

.PHONY: fuzz
fuzz: check-go ## Run Go Fuzz* targets (FUZZ_TIME=$(FUZZ_TIME) per target)
	@found=0; \
	for pkg in $$($(GOCMD) list $(PKG_LIST)); do \
	  for target in $$($(GOCMD) test -list '^Fuzz' "$$pkg" 2>/dev/null | grep '^Fuzz' || true); do \
	    found=1; \
	    echo "==> fuzz $$pkg :: $$target ($(FUZZ_TIME))"; \
	    $(GOCMD) test -run='^$$' -fuzz="^$${target}$$" -fuzztime="$(FUZZ_TIME)" "$$pkg" || exit 1; \
	  done; \
	done; \
	if [ "$$found" -eq 0 ]; then \
	  echo "No Fuzz* targets found."; \
	fi

.PHONY: fmt
fmt: check-go check-lint ## Format Go code via golangci-lint fmt
	$(GOLANGCI_LINT) fmt

.PHONY: fmt-check
fmt-check: check-go check-lint ## Verify Go files are formatted cleanly
	@diff="$$($(GOLANGCI_LINT) fmt --diff)" || exit 1; \
	if [ -n "$$diff" ]; then \
	  echo "These files are not formatted cleanly (run 'make fmt'):"; \
	  echo "$$diff"; \
	  exit 1; \
	fi

.PHONY: vet
vet: check-go ## Run go vet
	$(GOCMD) vet $(PKG_LIST)

.PHONY: lint
lint: check-go check-lint ## Run golangci-lint (including depguard boundaries)
	$(GOLANGCI_LINT) run $(PKG_LIST)

.PHONY: tidy
tidy: check-go ## Tidy go.mod and go.sum
	$(GOCMD) mod tidy

.PHONY: tidy-check
tidy-check: check-go ## Verify go.mod and go.sum are tidy
	$(GOCMD) mod tidy -diff

.PHONY: fix
fix: fmt tidy ## Auto-format Go code and tidy module dependencies

.PHONY: docs-check
docs-check: check-go ## Validate sidebar, links, anchors, proof tables and documented CLI output
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsSidebar -count=1 -run '^TestDocsSidebar$$' ./internal/contract
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocsReferences -count=1 -run '^TestDocsReferences$$' ./internal/contract
	GOCMD="$(GOCMD)" ./scripts/go-test-nonempty.sh TestDocumentedWorkflow -count=1 -run '^TestDocumentedWorkflow$$' ./internal/cli

.PHONY: self-check
self-check: check-faber ## Audit this repository's Faber workflow and docs navigation
	$(FABER) check
	$(FABER) docs check

.PHONY: vuln
vuln: check-go check-govulncheck ## Run vulnerability scanner
	$(GOVULNCHECK) -db "$(GOVULNCHECK_DB)" $(PKG_LIST)

.PHONY: ci-fast
ci-fast: tidy-check fmt-check vet lint test-coverage docs-check build self-check ## Fast CI gate for pull requests

.PHONY: ci-full
ci-full: ci-fast test-install test-generated test-example vuln ## Full CI gate for mainline

.PHONY: ci
ci: ci-full ## Alias for ci-full

# --- Install ---------------------------------------------------

.PHONY: install
install: build ## Install sator binary to $(BINDIR)
	mkdir -p "$(BINDIR)" && install -m 755 "$(BIN)" "$(INSTALLED_BIN)"
	@echo "Installed $(APP) to $(INSTALLED_BIN)"

# --- Release ---------------------------------------------------

.PHONY: test-install
test-install: check-go ## Test installation, completions and checksum rejection in a temporary directory
	./scripts/test-install.sh

.PHONY: release-check
release-check: check-goreleaser ## Validate the GoReleaser configuration
	$(GORELEASER) check

.PHONY: release-snapshot
release-snapshot: check-goreleaser ## Build local archives, SBOMs and checksums without signing or publishing
	$(GORELEASER) release --snapshot --skip=sign --clean

# --- Maintenance -----------------------------------------------

.PHONY: clean
clean: ## Remove build, temp, and coverage artifacts (preserves .work/refs/ and .work/notes/)
	$(GOCMD) clean
	rm -rf "$(BIN_DIR)" dist .work/tmp coverage.txt cover.out coverage.out coverage.html test-results

.PHONY: help
help: ## Show available targets
	@if [ -t 1 ] && [ -z "$${NO_COLOR:-}" ] && [ "$${CLICOLOR:-}" != "0" ] && [ "$${TERM:-}" != "dumb" ]; then \
	  bold=$$(printf '\033[1m'); cyan=$$(printf '\033[36m'); reset=$$(printf '\033[0m'); \
	else \
	  bold=''; cyan=''; reset=''; \
	fi; \
	awk -v bold="$$bold" -v cyan="$$cyan" -v reset="$$reset" '\
		/^# --- / { printf "\n%s%s%s\n", bold, substr($$0, 7), reset } \
		/^[a-zA-Z_-]+:.*## / { \
			target = $$0; \
			sub(/:.*/, "", target); \
			desc = $$0; \
			sub(/.*## /, "", desc); \
			printf "  %s%-20s%s %s\n", cyan, target, reset, desc; \
		}' $(MAKEFILE_LIST)
	@echo

# Internal dependency checks
.PHONY: check-go check-lint check-govulncheck check-goreleaser check-faber

check-go:
	@command -v $(GOCMD) >/dev/null 2>&1 || { echo "error: go is not installed"; exit 1; }

check-lint:
	@command -v $(GOLANGCI_LINT) >/dev/null 2>&1 || { echo "error: golangci-lint $(GOLANGCI_LINT_VERSION) is not installed (see mise.toml)"; exit 1; }

check-govulncheck:
	@command -v $(GOVULNCHECK) >/dev/null 2>&1 || { echo "error: govulncheck $(GOVULNCHECK_VERSION) is not installed (see mise.toml)"; exit 1; }

check-goreleaser:
	@command -v $(GORELEASER) >/dev/null 2>&1 || { echo "error: goreleaser is not installed (https://goreleaser.com/install)"; exit 1; }

check-faber:
	@command -v $(FABER) >/dev/null 2>&1 || { echo "error: faber is not installed (https://opus-domini.github.io/faber/#/getting-started/installation)"; exit 1; }
