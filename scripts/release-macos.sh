#!/usr/bin/env bash
set -euo pipefail

# Build a universal (Apple Silicon + Intel) SnapTick.app without launching it
# and zip it into SnapTick-macOS-universal.zip for distribution. Upload the
# resulting zip as a GitHub release asset so users can run SnapTick without
# cloning or building.

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_NAME="SnapTick"
BUILD_DIR="$ROOT_DIR/build"
ZIP_PATH="$BUILD_DIR/$APP_NAME-macOS-universal.zip"

cd "$ROOT_DIR"

# Reuse the packaging script: universal binary, skipping the auto-launch.
LAUNCH=0 UNIVERSAL=1 ./scripts/package-macos.sh >/dev/null

# Never ship local folder paths.
if grep -rqF -- "$HOME" "$BUILD_DIR/$APP_NAME.app"; then
  echo "error: $APP_NAME.app contains the path $HOME" >&2
  exit 1
fi

rm -f "$ZIP_PATH"
# ditto preserves the .app bundle structure and metadata for distribution.
ditto -c -k --sequesterRsrc --keepParent "$BUILD_DIR/$APP_NAME.app" "$ZIP_PATH"

echo "$ZIP_PATH"
