#!/bin/sh
# Builds the Apple Silicon binary that install.sh downloads and writes the
# checksum list bin/SHA256SUMS. Commit bin/ afterwards, then tag that commit
# with the same version.
#
#   scripts/build.sh v0.3.0   version shown in the menu ("dev" without one)
set -eu
cd "$(dirname "$0")/.."

# -trimpath keeps local paths out of the binary, -s -w drops debug info.
CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags "-s -w -X main.version=${1:-dev}" \
	-o bin/mac-status-darwin-arm64 ./cmd/mac-status
# Apple Silicon only runs signed code; the Go linker signs ad hoc.
codesign --verify bin/mac-status-darwin-arm64

# One "<sha256>  <file>" line per binary, the format of shasum -c.
(cd bin && shasum -a 256 mac-status-* >SHA256SUMS)
echo "built bin/mac-status-darwin-arm64"
cat bin/SHA256SUMS
