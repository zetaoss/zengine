# syntax=docker/dockerfile:1

FROM node:24-trixie-slim AS extensions

RUN apt-get update \
    && apt-get install -y --no-install-recommends git ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# Copy only what the installer reads, so application changes do not re-clone extensions.
# Add a COPY line here when a new override directory is added under mwz/extensions.
WORKDIR /src
COPY hack/package.json hack/pnpm-lock.yaml hack/
RUN corepack enable \
    && corepack prepare pnpm@11 --activate \
    && pnpm -C hack install --frozen-lockfile
COPY hack/extensions.mjs hack/
COPY mwz/extensions.yaml mwz/extensions.lock mwz/
RUN EXTENSIONS_DIR=/extensions node hack/extensions.mjs install

# Pin by digest so base image updates change the image input hash and require regenerating the menu fixture.
FROM mediawiki:1.47.2-fpm@sha256:9241287f873589995cd443e4d5d3003b6b0ace5f9378360f45dab7ae72e88cce AS base

# install-php-extensions comes from a pinned image and is mounted only for this step, so builds are
# reproducible and it does not stay in the image.
# PECL extensions are built from their GitHub tags because pecl.php.net often fails. The redis
# clone includes the bundled liblzf submodule, which GitHub source tarballs omit.
RUN --mount=type=bind,from=mlocati/php-extension-installer:2.12.1,source=/usr/bin/install-php-extensions,target=/usr/local/bin/install-php-extensions \
    set -eux; \
    git clone --quiet --depth 1 --branch 6.3.0 --recurse-submodules --shallow-submodules \
        https://github.com/phpredis/phpredis.git /tmp/redis; \
    install-php-extensions \
        pcntl \
        pdo_mysql \
        /tmp/redis \
        wikidiff2 \
        zip; \
    rm -rf /tmp/redis

RUN set -eux; \
    apt-get update; \
    apt-get install -y --no-install-recommends \
        ca-certificates \
        curl \
        gnupg; \
    curl -fsSL https://nginx.org/keys/nginx_signing.key | gpg --dearmor -o /usr/share/keyrings/nginx-archive-keyring.gpg; \
    echo 'deb [signed-by=/usr/share/keyrings/nginx-archive-keyring.gpg] https://nginx.org/packages/mainline/debian trixie nginx' > /etc/apt/sources.list.d/nginx.list; \
    apt-get update; \
    apt-get install -y --no-install-recommends nginx=1.31.11-1~trixie; \
    rm -rf /var/lib/apt/lists/*

COPY --from=extensions /extensions/ /var/www/html/extensions/

# PHP dependencies of MediaWiki and the extensions above (composer.local.json merges
# extensions/*/composer.json, e.g. AWS), installed from the committed lock so every build gets the
# same versions. Regenerate the lock with `make composer-lock` (COMPOSER_MODE=update).
# Composer is mounted only for the install and is not retained in the image.
ARG COMPOSER_MODE=install
COPY hack/mediawiki-composer.lock /var/www/html/composer.lock
RUN --mount=type=bind,from=composer:2.10,source=/usr/bin/composer,target=/usr/local/bin/composer \
    set -eux; \
    cd /var/www/html; \
    cp composer.local.json-sample composer.local.json; \
    if [ "$COMPOSER_MODE" = update ]; then rm -f composer.lock; fi; \
    composer "$COMPOSER_MODE" --no-dev --no-scripts --optimize-autoloader

# Patches to MediaWiki and its extensions (mwz/patches, docs/patches.md). A patch that no longer
# applies, e.g. after a MediaWiki or extension upgrade, fails the build.
RUN --mount=type=bind,source=mwz/patches,target=/tmp/patches \
    set -eux; \
    for p in /tmp/patches/*.patch; do \
        patch -d /var/www/html -p1 --forward --fuzz=0 --no-backup-if-mismatch < "$p"; \
    done

FROM node:24-trixie-slim AS nodebuild

RUN apt-get update \
    && apt-get install -y --no-install-recommends git ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && corepack enable \
    && corepack prepare pnpm@11 --activate

WORKDIR /app

FROM nodebuild AS mainbuild
COPY svelte/package.json svelte/pnpm-lock.yaml svelte/pnpm-workspace.yaml svelte/
RUN pnpm -C svelte install --frozen-lockfile
COPY svelte/ svelte/
RUN pnpm -C svelte run build

FROM nodebuild AS skinbuild
COPY mwz/skins/ZetaSkin/svelte/package.json mwz/skins/ZetaSkin/svelte/pnpm-lock.yaml mwz/skins/ZetaSkin/svelte/pnpm-workspace.yaml mwz/skins/ZetaSkin/svelte/
RUN pnpm -C mwz/skins/ZetaSkin/svelte install --frozen-lockfile
# Shared CSS resolves imports from /app/svelte, using only the skin dependencies.
RUN ln -s /app/mwz/skins/ZetaSkin/svelte/node_modules /app/node_modules
COPY svelte/src/shared/ svelte/src/shared/
COPY mwz/skins/ZetaSkin/templates/ mwz/skins/ZetaSkin/templates/
COPY mwz/skins/ZetaSkin/includes/ mwz/skins/ZetaSkin/includes/
COPY mwz/skins/ZetaSkin/svelte/ mwz/skins/ZetaSkin/svelte/
RUN pnpm -C mwz/skins/ZetaSkin/svelte run build-only

# Only the manifest needs the minified main tracking script. Keep both Vite builds parallel.
FROM skinbuild AS skinassets
COPY --from=mainbuild /app/svelte/dist/track.js /tmp/track.js
RUN set -eu; \
    hash=$(sha256sum /tmp/track.js | cut -c1-8); \
    manifest=mwz/skins/ZetaSkin/dist/assets.php; \
    sed -i "s/'track' => '[0-9a-f]*'/'track' => '$hash'/" "$manifest"; \
    grep -F "'track' => '$hash'" "$manifest"

FROM node:24-trixie-slim AS metadata
WORKDIR /app
COPY hack/version-sync.mjs hack/
COPY version.json version.json
COPY mwz/extensions/ZetaExtension/extension.json mwz/extensions/ZetaExtension/extension.json
COPY mwz/skins/ZetaSkin/skin.json mwz/skins/ZetaSkin/skin.json
RUN node hack/version-sync.mjs

FROM --platform=$BUILDPLATFORM golang:1.25-trixie AS gobuild

WORKDIR /src/goapp
COPY goapp/go.* ./
RUN go mod download
COPY goapp/ ./
RUN --mount=type=cache,target=/root/.cache/go-build mkdir -p /out/bin \
    && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
        go build -trimpath -ldflags="-s -w" -o /out/bin/ \
        ./cmd/server \
        ./cmd/worker \
        ./cmd/scheduler \
        ./cmd/tool

FROM base AS prod

ENV MW_INSTALL_PATH=/app/w

# Move and chown MediaWiki before copying the application so this layer stays cached until base
# changes. Done after the application COPY, it rewrote MediaWiki and the extensions into a new
# layer on every release.
RUN set -eux \
    && mkdir -p /app/mwz/extensions /app/mwz/skins \
    && mv /var/www/html /app/w \
    && ln -s ../../mwz/extensions/ZetaExtension /app/w/extensions/ZetaExtension \
    && ln -s ../../mwz/skins/ZetaSkin           /app/w/skins/ZetaSkin \
    && chown www-data:www-data -R /app/w

# SyntaxHighlight starts its bundled Pygments once per code block. The bundle is a zip file, which Python has to
# unpack and compile on every start. Unpacked and compiled here, it starts in less than half the time.
RUN <<'EOF'
set -eux
cd /app/w/extensions/SyntaxHighlight_GeSHi/pygments
python3 -c 'import zipfile; zipfile.ZipFile("pygmentize").extractall("lib")'
rm lib/__main__.py
python3 -m compileall -q --invalidation-mode unchecked-hash lib
cat > pygmentize <<'PY'
#!/usr/bin/python3 -IS
import os.path
import sys
sys.path.insert(0, os.path.join(os.path.dirname(os.path.realpath(__file__)), 'lib'))
from pygments.cmdline import main
sys.exit(main(sys.argv))
PY
./pygmentize -V | grep -F "Pygments version $(cat VERSION),"
EOF

# MediaWiki settings (docs/config.md). The deployment provides SiteSettings.php and SiteExtensionSettings.php.
# Copied after the move, so a settings change does not rebuild the MediaWiki layer.
COPY --link --chown=33:33 mwz/settings/LocalSettings.php mwz/settings/BaseSettings.php mwz/settings/BaseExtensionSettings.php /app/w/

# Go binaries before the application: goapp changes less often, so this layer is often reused too.
COPY --link --from=gobuild   --chown=33:33 /out/bin/                                      /app/bin/
COPY --link --from=mainbuild --chown=33:33 /app/svelte/dist/                              /app/svelte/dist/
COPY --link --chown=33:33 mwz/extensions/ZetaExtension/                                   /app/mwz/extensions/ZetaExtension/
COPY --link --from=metadata --chown=33:33 /app/mwz/extensions/ZetaExtension/extension.json /app/mwz/extensions/ZetaExtension/extension.json
COPY --link --chown=33:33 mwz/skins/ZetaSkin/includes/                                    /app/mwz/skins/ZetaSkin/includes/
COPY --link --chown=33:33 mwz/skins/ZetaSkin/templates/                                   /app/mwz/skins/ZetaSkin/templates/
COPY --link --from=skinassets --chown=33:33 /app/mwz/skins/ZetaSkin/dist/                  /app/mwz/skins/ZetaSkin/dist/
COPY --link --from=metadata --chown=33:33 /app/mwz/skins/ZetaSkin/skin.json              /app/mwz/skins/ZetaSkin/skin.json

COPY --link --from=metadata --chown=33:33 /app/version.json /app/svelte/dist/version.json
