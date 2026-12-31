#!/bin/sh
set -eu
cd "$(dirname "$0")"
export CGO_ENABLED=0
mkdir -p dist
go test ./...
name=WaxHeads-zh-installer
GOOS=darwin GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o "dist/$name" .
GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o "dist/$name.exe" .
cd dist
chmod +x "$name"
zip -q -X -j "$name-macos-arm64.zip" "$name"
shasum -a 256 "$name-macos-arm64.zip" "$name.exe" > SHA256SUMS.txt
