#!/bin/sh
# Builds the website into a folder: the files of site/, and the playground as
# WebAssembly. Look at the result with any file server, such as
#
#     scripts/site.sh /tmp/termtext-site && python3 -m http.server -d /tmp/termtext-site
set -eu
out=${1:?usage: scripts/site.sh <folder>}
cd "$(dirname "$0")/.."
mkdir -p "$out"
cp -R site/. "$out/"
GOOS=js GOARCH=wasm go build -trimpath -ldflags '-s -w' -o "$out/termtext.wasm" ./internal/playground/wasm
goroot=$(go env GOROOT)
# Go 1.24 moved this file.
if [ -f "$goroot/lib/wasm/wasm_exec.js" ]; then
  cp "$goroot/lib/wasm/wasm_exec.js" "$out/"
else
  cp "$goroot/misc/wasm/wasm_exec.js" "$out/"
fi
