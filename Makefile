SHELL := /bin/bash
MAKEFLAGS += --no-print-directory

.PHONY: version-sync
version-sync:
	node hack/version-sync.mjs

# checks hierarchy
# GROUP            TARGET              CACHE PATHS                    CHECKS
# check-php        check-php-syntax    every PHP file here            php -l
#                  check-extension     ZetaExtension                  lint
#                  check-skin          ZetaSkin                       lint
# check-svelte     check-main-svelte   main svelte                    deps, install, peers, lint, svelte-check, vitest
#                  check-skin-svelte   skin svelte, shared svelte     install, peers, lint, type-check, vitest
# check-goapp      check-goapp         goapp                          golangci-lint, test
# (svelte group)   check-release       hack/release*.mjs              node --test
# checks runs configuration validation plus PHP, Svelte, and Go checks with caching, in parallel (CHECKS_JOBS,
# default the CPU count); CI runs each group (php, svelte, goapp) in its own job. Builds are left to the
# docker-build job, which builds both apps and the binaries.
# GROUP=php|svelte|goapp runs one group, as each CI checks job does.
.PHONY: checks
checks:
	node hack/checks.mjs checks $(if $(GROUP),--group $(GROUP))

.PHONY: checks-no-cache
checks-no-cache:
	node hack/checks.mjs checks --no-cache

.PHONY: clear
clear:
	node hack/checks.mjs clear

# MediaWiki extensions from mwz/extensions.yaml (single source; see its header).
.PHONY: extensions
extensions:
	pnpm -C hack install --frozen-lockfile
	node hack/extensions.mjs install

# Resolve each tag/branch in mwz/extensions.yaml to a commit and write mwz/extensions.lock.
# Run after editing extensions.yaml, or to pick up new commits (e.g. REL1_43 backports); then run
# composer-lock if an extension's composer.json changed, and commit both.
.PHONY: extensions-lock
extensions-lock:
	pnpm -C hack install --frozen-lockfile
	node hack/extensions.mjs lock

.PHONY: check-php
check-php:
	node hack/checks.mjs check-php

.PHONY: check-php-syntax
check-php-syntax:
	node hack/checks.mjs check-php-syntax

.PHONY: check-extension
check-extension:
	node hack/checks.mjs check-extension

.PHONY: check-skin
check-skin:
	node hack/checks.mjs check-skin

# Checks the skin and main user menus against the committed MediaWiki fixture (hack/check-menu/fixture.json).
.PHONY: check-menu
check-menu:
	node hack/checks.mjs check-menu

.PHONY: check-svelte
check-svelte:
	node hack/checks.mjs check-svelte

.PHONY: svfmt
svfmt:
	pnpm -C svelte format:fix
	pnpm -C mwz/skins/ZetaSkin/svelte format:fix

.PHONY: svelte-common-deps
svelte-common-deps:
	node hack/svelte-common-deps.mjs

.PHONY: install-main-svelte
install-main-svelte:
	pnpm -C svelte install --frozen-lockfile

.PHONY: install-skin-svelte
install-skin-svelte:
	pnpm -C mwz/skins/ZetaSkin/svelte install --frozen-lockfile

.PHONY: check-main-svelte
check-main-svelte:
	node hack/checks.mjs check-main-svelte

.PHONY: check-skin-svelte
check-skin-svelte:
	node hack/checks.mjs check-skin-svelte

.PHONY: install-goapp-tools
install-goapp-tools:
	$(MAKE) -C goapp install-tools

.PHONY: check-goapp
check-goapp:
	node hack/checks.mjs check-goapp

# Regenerate hack/mediawiki-composer.lock (PHP deps of MediaWiki + extensions in the image).
# Run after changing mwz/extensions.yaml or the mediawiki base image, then commit the lock.
.PHONY: composer-lock
composer-lock:
	docker build --target base --build-arg COMPOSER_MODE=update -t zengine-base:composer-lock .
	docker run --rm --entrypoint cat zengine-base:composer-lock /var/www/html/composer.lock > hack/mediawiki-composer.lock

# Regenerate hack/check-menu/fixture.json from the base image.
# Run after changing the mediawiki base image, mwz/patches, mwz/settings/BaseSettings.php, or ZetaSkin PHP.
.PHONY: menu-fixture
menu-fixture:
	docker build --target base -t zengine-base:menu-fixture .
	node hack/check-menu.mjs --update zengine-base:menu-fixture

# Start the production image with an empty database and test it (docs/runtime-test.md). KEEP=1 leaves the containers.
.PHONY: runtime-test
runtime-test:
	pnpm -C hack/runtime-test install --frozen-lockfile
	docker build --target prod -t zengine:runtime-test .
	@set -e; trap 'test -n "$(KEEP)" || node hack/runtime-test.mjs down' EXIT; \
		node hack/runtime-test.mjs up; \
		node hack/runtime-test.mjs test zengine:runtime-test
