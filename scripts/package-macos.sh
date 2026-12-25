#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
APP_NAME="SnapTick"
BUNDLE_ID="app.snaptick.desktop"
BUILD_DIR="$ROOT_DIR/build"
APP_DIR="$BUILD_DIR/$APP_NAME.app"
CONTENTS_DIR="$APP_DIR/Contents"
MACOS_DIR="$CONTENTS_DIR/MacOS"
RESOURCES_DIR="$CONTENTS_DIR/Resources"
BINARY="$MACOS_DIR/$APP_NAME"

cd "$ROOT_DIR"

npm run build

rm -rf "$APP_DIR"
mkdir -p "$MACOS_DIR" "$RESOURCES_DIR"

# Same minimum macOS as Wails' own builds; without it the native code targets the builder's macOS.
export MACOSX_DEPLOYMENT_TARGET=12.0
export CGO_CFLAGS="-O2 -mmacosx-version-min=12.0" CGO_LDFLAGS="-mmacosx-version-min=12.0"

# Build a universal (arm64 + x86_64) binary for release (UNIVERSAL=1), or the
# host architecture for a quick local build. -trimpath keeps the builder's
# home folder path out of the binary.
if [[ "${UNIVERSAL:-0}" == "1" ]]; then
  CGO_ENABLED=1 GOARCH=arm64 go build -trimpath -o "$BINARY.arm64" .
  CGO_ENABLED=1 GOARCH=amd64 go build -trimpath -o "$BINARY.amd64" .
  lipo -create -output "$BINARY" "$BINARY.arm64" "$BINARY.amd64"
  rm -f "$BINARY.arm64" "$BINARY.amd64"
else
  go build -trimpath -o "$BINARY" .
fi
chmod +x "$BINARY"

/usr/libexec/PlistBuddy -c "Clear dict" "$CONTENTS_DIR/Info.plist" >/dev/null 2>&1 || true
/usr/libexec/PlistBuddy -c "Add :CFBundlePackageType string APPL" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :CFBundleName string $APP_NAME" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :CFBundleDisplayName string $APP_NAME" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :CFBundleExecutable string $APP_NAME" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :CFBundleIdentifier string $BUNDLE_ID" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :CFBundleVersion string 0.2.0" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :CFBundleShortVersionString string 0.2.0" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :LSUIElement bool true" "$CONTENTS_DIR/Info.plist"
/usr/libexec/PlistBuddy -c "Add :NSHighResolutionCapable bool true" "$CONTENTS_DIR/Info.plist"

# macOS refuses notifications ("Time is up.") unless the whole bundle is signed; ad-hoc is enough.
codesign --force --sign - "$APP_DIR"

# Launch the app unless building for distribution (set LAUNCH=0 to skip, e.g. release builds).
if [[ "${LAUNCH:-1}" == "1" ]]; then
  # Replace any running instance so the menu bar icon does not stack up on each run.
  if pkill -f "$BINARY" 2>/dev/null; then
    # Give the old process a moment to release the menu bar item before relaunching.
    sleep 0.3
  fi
  open "$APP_DIR"
fi

echo "$APP_DIR"
