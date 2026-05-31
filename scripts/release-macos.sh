#!/usr/bin/env bash
set -euo pipefail

# Build SnapTick.app without launching it and zip it into a distributable
# archive named after the current architecture (e.g. SnapTick-macOS-arm64.zip).
# Upload the resulting zip as a GitHub release asset so users can run SnapTick
# without cloning or building.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_NAME="SnapTick"
BUILD_DIR="$ROOT_DIR/build"
ARCH="$(uname -m)"
ZIP_PATH="$BUILD_DIR/$APP_NAME-macOS-$ARCH.zip"

cd "$ROOT_DIR"

# Reuse the packaging script, skipping the auto-launch.
LAUNCH=0 ./scripts/package-macos.sh >/dev/null

rm -f "$ZIP_PATH"
# ditto preserves the .app bundle structure and metadata for distribution.
ditto -c -k --sequesterRsrc --keepParent "$BUILD_DIR/$APP_NAME.app" "$ZIP_PATH"

echo "$ZIP_PATH"
