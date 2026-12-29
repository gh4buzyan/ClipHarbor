#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
npm ci --ignore-scripts --no-audit --no-fund
mkdir -p dist
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o dist/plain.exe .
node add-icon.mjs dist/plain.exe
mv ClipHarbor-3.0.exe dist/
rm dist/plain.exe
cp LICENSE THIRD_PARTY_NOTICES.md START.txt dist/
(cd dist && sha256sum ClipHarbor-3.0.exe > SHA256SUMS.txt)
