#!/usr/bin/env sh
set -eu

ASSET_VERSION=$(git rev-parse --short=12 HEAD)
export ASSET_VERSION
templ generate
exec go run ./cmd/launchpad
