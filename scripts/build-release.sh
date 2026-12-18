#!/bin/bash
set -euo pipefail

# Use the version compiled into pgm for both source installs and release archives.
version=$(go run ./cmd/pgm --version)
version=${version#pgm }
if [[ ! "$version" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ || "${1-$version}" != "$version" ]]; then
  echo "Release tag ${1-} does not match pgm version $version" >&2
  exit 1
fi

mkdir -p dist
archives=()
for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64; do
  os=${platform%/*}
  arch=${platform#*/}
  base="pgm_${version}_${os}_${arch}"
  binary=$base
  if [[ "$os" == windows ]]; then
    binary+=.exe
  fi

  echo "Building $binary"
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "dist/$binary" ./cmd/pgm
  if [[ "$os" == windows ]]; then
    zip -qj "dist/$base.zip" "dist/$binary"
    archives+=("$base.zip")
  else
    # Keep macOS AppleDouble metadata out of the release archive.
    COPYFILE_DISABLE=1 tar -czf "dist/$base.tar.gz" -C dist "$binary"
    archives+=("$base.tar.gz")
  fi
  rm "dist/$binary"
done

cd dist
if command -v sha256sum >/dev/null; then
  sha256sum "${archives[@]}" > ../SHA256SUMS
else
  shasum -a 256 "${archives[@]}" > ../SHA256SUMS
fi
