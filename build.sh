#!/bin/bash
set -e

DIST_DIR="dist"
rm -rf "$DIST_DIR"
mkdir -p "$DIST_DIR"

TARGETS=(
  "darwin/amd64"
  "darwin/arm64"
  "linux/amd64"
  "windows/amd64"
)

for target in "${TARGETS[@]}"; do
  os="${target%%/*}"
  arch="${target##*/}"
  ext=""
  if [ "$os" = "windows" ]; then
    ext=".exe"
  fi
  output="$DIST_DIR/command-fanyi-$os-$arch$ext"
  echo "Building $output ..."
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -o "$output" .
done

echo "Build complete. Output in $DIST_DIR/"
ls -la "$DIST_DIR"