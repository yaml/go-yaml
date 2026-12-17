# Copyright 2025 The go-yaml Project Contributors
# SPDX-License-Identifier: Apache-2.0

# Auto-install https://github.com/makeplus/makes at specific commit:
MAKES := .cache/makes
MAKES-LOCAL := .cache/local
MAKES-COMMIT ?= c9def152d852b73854f98c58829061167e3f9d1b
$(shell [ -d $(MAKES) ] || ( \
  git clone -q https://github.com/makeplus/makes $(MAKES) && \
  git -C $(MAKES) reset -q --hard $(MAKES-COMMIT)))
ifneq ($(shell git -C $(MAKES) rev-parse HEAD), \
       $(shell git -C $(MAKES) rev-parse $(MAKES-COMMIT)))
$(error $(MAKES) is not at the correct commit: $(MAKES-COMMIT). \
	Remove $(MAKES) and try again.)
endif

include $(MAKES)/init.mk
include $(MAKES)/shellcheck.mk
include $(MAKES)/perl.mk
include $(MAKES)/uv.mk
include $(MAKES)/gh.mk

YAMLLINT-VERSION ?= 1.38.0
export UV_CACHE_DIR := $(LOCAL-CACHE)/uv
export UV_PYTHON_INSTALL_DIR := $(LOCAL-ROOT)/uv-python
export UV_TOOL_DIR := $(LOCAL-ROOT)/uv-tools
export UV_TOOL_BIN_DIR := $(LOCAL-BIN)

# Auto-install go unless GO_YAML_PATH is set:
ifdef GO_YAML_PATH
override export PATH := $(GO_YAML_PATH):$(PATH)
else
GO-VERSION ?= 1.27.2
endif
GO-VERSION-NEEDED := $(GO-VERSION)

# yaml-test-suite info:
YTS-URL ?= https://github.com/yaml/yaml-test-suite
YTS-TAG ?= data-2022-01-17
YTS-DIR := yts/testdata/$(YTS-TAG)

CLI-BINARY := go-yaml
export SHARE_BASE_URL
cli-dev ?= $(GO_YAML_CLI_DEV)
cli-ref ?= $(GO_YAML_CLI_REF)
export CLI_BUILD_DEV := $(cli-dev)
export CLI_UPDATE_REF := $(cli-ref)
ifeq ($(GO_YAML_CHECK),1)
CLI-WORK := .cache/cli-check-work/go.work
export CLI_LOCAL_REPO :=
else
CLI-WORK := .cache/cli-work/go.work
CLI-LOCAL-CLIMIT := $(wildcard repos/climit/go.mod)
export CLI_LOCAL_REPO := $(abspath repos/go-yaml-cli)
endif

# README recording tools are installed only when explicitly requested.
YAMLCAST-COMMIT := 0dfec58fc184e97b21239d0b54dc222bd8311cf1
YAMLCAST-YS-VERSION := 0.2.32
YAMLCAST-URL := https://codeload.github.com/ingydotnet/yamlcast

# Pager for viewing documentation:
PAGER ?= less -FRX

# Setup and include go.mk and shell.mk:

ifndef GO-VERSION-NEEDED
GO-NO-DEP-GO := true
endif

include $(MAKES)/go.mk

YAMLCAST-ROOT := $(LOCAL-ROOT)/yamlcast-$(YAMLCAST-COMMIT)
YAMLCAST := $(YAMLCAST-ROOT)/bin/yamlcast
YAMLCAST-ARCHIVE := $(LOCAL-CACHE)/yamlcast-$(YAMLCAST-COMMIT).tar.gz
YAMLCAST-READY := $(YAMLCAST-ROOT)/.cache/ready-$(YAMLCAST-YS-VERSION)

# Set this from the `make` command to override:
GOLANGCI-LINT-VERSION ?= v2.14.0
GOLANGCI-LINT-INSTALLER := \
  https://github.com/golangci/golangci-lint/raw/main/install.sh
GOLANGCI-LINT := $(LOCAL-BIN)/golangci-lint
GOLANGCI-LINT-VERSIONED := $(GOLANGCI-LINT)-$(GOLANGCI-LINT-VERSION)

SHELL-DEPS += $(GOLANGCI-LINT-VERSIONED)

ifdef GO-VERSION-NEEDED
GO-DEPS += $(GO)
else
SHELL-DEPS := $(filter-out $(GO),$(SHELL-DEPS))
endif

SHELL-NAME := makes go-yaml

distclean::
	bash util/cli-source distclean
	$(RM) .go-yaml.yaml

include $(MAKES)/clean.mk
ifneq ($(filter web cli-serve cli-publish test-web web-deps,$(MAKECMDGOALS)),)
include $(MAKES)/node.mk
endif

include $(MAKES)/shell.mk

MAKES-CLEAN := $(CLI-BINARY) $(GOLANGCI-LINT) *.so
MAKES-REALCLEAN := $(dir $(YTS-DIR))

SHELL-SCRIPTS = \
  util/common.bash \
  cmd/go-yaml/demo/demo-plugins.sh \
  $(shell grep -rl '^.!/usr/bin/env bash' util | \
          grep -v '\.sw')

COVER-TESTS := \
 . \
 ./cmd/go-yaml/... \
 ./internal/... \

# v=1 for verbose tests; release uses v as its version.
MAKE := $(MAKE) --no-print-directory

v ?=
cover ?=
fuzz ?=
time ?= 60s
opts ?=

TEST-OPTS := \
$(if $v, -v)\
$(if $(cover), --cover)\
$(if $(fuzz), --fuzz=FuzzEncodeFromJSON --fuzztime=$(time))\
$(if $(opts), $(opts))\

# Test rules:
test: test-main test-internal test-cmd test-cli-build test-v3-hooks \
  test-yts-all test-shell test-release
	@echo 'ALL TESTS PASS'

check: export GO_YAML_CHECK := 1
check:
	$(MAKE) fmt
	$(MAKE) tidy
	$(MAKE) lint
	$(MAKE) lint-yaml
	$(MAKE) test

test-main: $(GO-DEPS)
	GOWORK=off go test .$(TEST-OPTS)
	@echo 'ALL MAIN FILES PASS'

test-cmd: $(GO-DEPS) $(CLI-WORK) $(PERL)
	GOWORK="$(CURDIR)/$(CLI-WORK)" $(PERL) util/check-paths packages ./cmd/go-yaml/... -- go test $(TEST-OPTS)
	@echo 'ALL CMD FILES PASS'

test-internal: $(GO-DEPS) $(PERL)
	GOWORK=off $(PERL) util/check-paths packages ./internal/... -- go test $(TEST-OPTS)
	@echo 'ALL INTERNAL FILES PASS'

test-cover: $(GO-DEPS) $(CLI-WORK) $(PERL)
	GOWORK="$(CURDIR)/$(CLI-WORK)" $(PERL) util/check-paths packages $(COVER-TESTS) -- go test -vet=off --cover$(TEST-OPTS)

test-yts: $(GO-DEPS) $(YTS-DIR)
	GOWORK=off go test ./yts$(TEST-OPTS)

test-yts-all: $(GO-DEPS) $(YTS-DIR)
	@echo 'Testing yaml-test-suite'
	util/yaml-test-suite all

test-yts-fail: $(GO-DEPS) $(YTS-DIR)
	@echo 'Testing yaml-test-suite failures'
	util/yaml-test-suite fail

test-shell: $(SHELLCHECK) | cli-source
	shellcheck $(SHELL-SCRIPTS)
	@echo 'ALL SHELL FILES PASS'

test-count: $(GO-DEPS)
	util/test-count

yts-dir: $(YTS-DIR)

get-test-data: $(YTS-DIR)

# Install golangci-lint for GitHub Actions:
golangci-lint-install: $(GOLANGCI-LINT)

# Keep related checkouts and their fixtures outside core checks.
GO-PACKAGES := . ./cmd/go-yaml/... ./internal/... ./plugin/... ./yts/... ./example/... \
  ./util/build-cli/...
export GOLANGCI_LINT_CACHE := $(CURDIR)/.cache/golangci-lint

fmt: $(GOLANGCI-LINT-VERSIONED) $(PERL)
ifdef GO-FILES
	$< fmt $(GO-FILES)
else
	$(PERL) util/check-paths fmt $< fmt
endif
ifeq ($(cli-dev),1)
fmt: | cli-source
endif

lint: $(GOLANGCI-LINT-VERSIONED) $(CLI-WORK) $(PERL)
	GOWORK="$(CURDIR)/$(CLI-WORK)" $(PERL) util/check-paths packages $(GO-PACKAGES) -- $< run

lint-yaml: $(UV) $(PERL)
	$(PERL) util/check-paths yaml $(UV) tool run --from yamllint==$(YAMLLINT-VERSION) yamllint

tidy: $(GO-DEPS) $(CLI-WORK) $(PERL)
	PATH="$(dir $(PERL)):$$PATH" bash util/library-tidy
	cd cmd/go-yaml && if [ -f util/cli-tidy ]; then \
	  GOWORK="$(CURDIR)/$(CLI-WORK)" bash util/cli-tidy $(if $(filter 1,$(cli-dev)),,-diff); \
	else GOWORK=off go mod tidy $(if $(filter 1,$(cli-dev)),,-diff); fi

# Pass configuration paths as environment values, not shell source.
export GO_YAML_BUILD_CONFIG = $(CONFIG)
export GO_YAML_BUILD_PLUGIN = $(PLUGIN)
export GO_YAML_BUILD_PLUGIN_PACKAGE = $(PLUGIN-PACKAGE)
export GO_YAML_BUILD_GO = $(GO)
export GO_YAML_BUILD_PERL = $(PERL)
REFERENCE-PARSER-LOCAL ?= 0
export GO_YAML_REFERENCE_PARSER_LOCAL = $(REFERENCE-PARSER-LOCAL)

cli: export CLI_BUILD_REF := $(cli-ref)

cli-main:
	$(MAKE) cli cli-dev=0 cli-ref=refs/heads/main

cli: $(GO) $(PERL) $(CLI-WORK)
ifneq ($(strip $(CONFIG)$(PLUGIN)$(PLUGIN-PACKAGE)),)
cli: $(PERL)
	go run ./util/build-cli
else
	ldflags=$$($(PERL) util/build-version) && \
	  GOWORK="$(CURDIR)/$(CLI-WORK)" go build -ldflags="$$ldflags" \
	    -o $(CLI-BINARY) ./cmd/go-yaml
endif

$(CLI-BINARY): $(GO) $(PERL) $(CLI-WORK)
	ldflags=$$($(PERL) util/build-version) && \
	  GOWORK="$(CURDIR)/$(CLI-WORK)" go build -ldflags="$$ldflags" \
	    -o $@ ./cmd/$@

# Create release notes as a draft after the annotated tag is published.
export GO_YAML_RELEASE_VERSION = $(v)

release: $(GH)
	@version=$$GO_YAML_RELEASE_VERSION; \
	part='(0|[1-9][0-9]*)'; \
	[[ $$version =~ ^$$part\.$$part\.$$part$$ ]] || \
	  { echo 'Usage: make release v=4.0.0' >&2; exit 1; }; \
	notes=docs/releases/v$$version.md; \
	test -s "$$notes" || \
	  { echo "Missing or empty release notes: $$notes" >&2; exit 1; }; \
	$(GH) release create "v$$version" \
	  --repo yaml/go-yaml --verify-tag --draft \
	  --title "go-yaml v$$version" --notes-file "$$notes"

test-release: $(PERL)
	$(PERL) util/release.t
	$(PERL) util/build-version.t

# Render the README image with the current CLI and demo sources.
# Chrome's Unix socket path is too long under the project-local TMPDIR.
update: cli yamlcast
	@TMPDIR=/tmp YAMLCAST_ROOT=$(YAMLCAST-ROOT) \
	PATH=$(YAMLCAST-ROOT)/.cache/local/bin:$(PATH) \
	  $(YAMLCAST) docs/demo/cli.yaml

yamlcast: $(YAMLCAST-READY)

$(YAMLCAST-READY): $(YAMLCAST)
	$(MAKE) -C $(YAMLCAST-ROOT) \
	  YAMLSCRIPT-VERSION=$(YAMLCAST-YS-VERSION) shell CMD=true
	touch $@

$(YAMLCAST): $(YAMLCAST-ARCHIVE)
	mkdir -p $(YAMLCAST-ROOT)/.cache
	tar -xzf $< -C $(YAMLCAST-ROOT) --strip-components=1
	ln -sfn $(MAKES) $(YAMLCAST-ROOT)/.cache/makes
	touch $@

$(YAMLCAST-ARCHIVE):
	curl+ $(YAMLCAST-URL)/tar.gz/$(YAMLCAST-COMMIT) > $@.tmp
	mv $@.tmp $@

run-examples: $(GO)
	@for dir in example/*/; do \
	  if test -f "$${dir}go.mod"; then \
	    (set -x; go -C "$$dir" run .) || \
	    { echo "$$dir failed"; break; }; \
	  else \
	    (set -x; go run "$${dir}main.go") || \
	    { echo "$$dir failed"; break; }; \
	  fi; \
	done

# CLI documentation (go doc) - view in terminal:
doc: $(GO-DEPS)
	@go doc -all . | $(PAGER)

# HTTP documentation server - opens browser:
doc-http: $(GO-DEPS)
	go doc -http -all

# Setup rules:
$(YTS-DIR):
	git clone -q $(YTS-URL) $@
	git -C $@ checkout -q $(YTS-TAG)

# Downloads golangci-lint binary and moves to versioned path
# (.cache/local/bin/golangci-lint-<version>).
$(GOLANGCI-LINT-VERSIONED): $(GO-DEPS)
	curl -sSfL $(GOLANGCI-LINT-INSTALLER) | \
	  bash -s -- -b $(LOCAL-BIN) $(GOLANGCI-LINT-VERSION)
	mv $(GOLANGCI-LINT) $@

# Moves golangci-lint-<version> to golangci-lint for CI requirement
$(GOLANGCI-LINT): $(GOLANGCI-LINT-VERSIONED)
	cp $< $@

# Optional plugin dependencies stay outside the core module.
PLUGIN-WORK = $(CURDIR)/.cache/plugin-work/go.work

prepare-reference-parser: $(PERL) $(GO-DEPS) | cli-source
	GO_YAML_BUILD_REFERENCE_PARSER=true \
	GO_YAML_REFERENCE_PARSER_LOCAL=1 \
	GO_YAML_REFERENCE_PARSER_VERSION=v0.2.6 \
	$(PERL) util/prepare-plugins

test-reference-parser: prepare-reference-parser
	GOWORK=$(PLUGIN-WORK) CGO_ENABLED=0 \
	  go test ./plugin/yamlparser/reference/... \
	  ./.cache/cli-plugins/...$(TEST-OPTS)
	GO_YAML_TEST_REFERENCE_PARSER=1 \
	GO_YAML_REFERENCE_PARSER_LOCAL=1 \
	GOWORK=off go test ./util/build-cli \
	  -run TestConfiguredReferenceCLI$(TEST-OPTS)

test-cli-build: $(GO-DEPS) | cli-source
	GOWORK=off go test ./util/build-cli$(TEST-OPTS)

# Real v3 types are confined to a test-only module under testdata.
test-v3-hooks: $(GO-DEPS) $(PERL)
	cd internal/libyaml/testdata/v3hooks && \
	  GOWORK=off $(PERL) "$(CURDIR)/util/check-paths" packages ./... -- go test $(TEST-OPTS)


cli-workspace: $(CLI-WORK)

cli-source:
	bash util/cli-source

cli-update:
	bash util/cli-source update "$(firstword $(MAKE))"

cmd/go-yaml/go.mod: | cli-source
	test -f $@

# Recheck the optional checkout even when its go.mod disappears.
$(CLI-WORK): cli-source cmd/go-yaml/go.mod
	mkdir -p "$(@D)"
	set -e; \
	tmp=$$(mktemp "$@.XXXXXX"); \
	trap '$(RM) "$$tmp"' EXIT; \
	{ printf 'go 1.26.0\n\nuse (\n  ../..\n  ../../cmd/go-yaml\n'; \
	  $(if $(CLI-LOCAL-CLIMIT),printf '  ../../repos/climit\n';) \
	  printf ')\n'; } > "$$tmp"; \
	if ! cmp -s "$$tmp" "$@"; then mv "$$tmp" "$@"; fi

# Static browser workbench. Browser dependencies are installed only on demand.

WEB-SOURCE := cmd/go-yaml/web
WEB-TUI = "$$(GOWORK="$(CURDIR)/$(CLI-WORK)" go list -m -f '{{.Dir}}' github.com/climit-cc/climit)/web"
WEB-CACHE := .cache/web
HOST ?= 127.0.0.1
PORT ?= 8000
PAGES_REMOTE ?= origin
WEB_TEST_ARGS ?=

web-deps: $(NODE) $(WEB-CACHE)/node_modules/.package-lock.json

$(WEB-CACHE)/node_modules/.package-lock.json: cmd/go-yaml/go.mod $(CLI-WORK) | $(NODE) $(GO-DEPS)
	mkdir -p $(WEB-CACHE)
	export GOWORK="$(CURDIR)/$(CLI-WORK)"; \
	tui_dir=$$(go list -m -f '{{.Dir}}' github.com/climit-cc/climit); \
	if [ -z "$$tui_dir" ]; then \
	  go mod download github.com/climit-cc/climit && \
	  tui_dir=$$(go list -m -f '{{.Dir}}' github.com/climit-cc/climit); \
	fi; \
	cp "$$tui_dir"/web/package*.json $(WEB-CACHE)/
	cd $(WEB-CACHE) && npm ci --ignore-scripts --cache $(CURDIR)/.cache/npm

web: $(GO-DEPS) $(CLI-WORK) web-deps
	GOWORK="$(CURDIR)/$(CLI-WORK)" node $(WEB-TUI)/build-cli.mjs \
	  $(WEB-SOURCE) cmd/go-yaml/internal/tui/climit.yaml
	node $(WEB-SOURCE)/stage-tui.mjs $(WEB-CACHE)/site

cli-serve: web
	HOST=$(HOST) PORT=$(PORT) node $(WEB-TUI)/serve.mjs

cli-publish: web
	PAGES_REMOTE=$(PAGES_REMOTE) PAGES_SUBPATH=tui node $(WEB-TUI)/publish.mjs

$(WEB-CACHE)/browsers/.installed: $(WEB-CACHE)/node_modules/.package-lock.json | web-deps
	PLAYWRIGHT_BROWSERS_PATH=$(CURDIR)/$(WEB-CACHE)/browsers \
	  $(WEB-CACHE)/node_modules/.bin/playwright install chromium firefox webkit
	touch $@

test-web: web $(WEB-CACHE)/browsers/.installed
	CLI_TUI_TESTS=$(WEB-SOURCE) TEST_SUBPATH=/go-yaml \
	  PLAYWRIGHT_BROWSERS_PATH=$(CURDIR)/$(WEB-CACHE)/browsers \
	  $(WEB-CACHE)/node_modules/.bin/playwright test \
	  --config=$(WEB-TUI)/playwright.config.mjs $(WEB_TEST_ARGS)
	node --test $(WEB-TUI)/publish.test.mjs
