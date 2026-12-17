#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
bundle=dist/PixelGuard.app
mkdir -p "$bundle/Contents/MacOS"
go build -trimpath -ldflags="-s -w" -o "$bundle/Contents/MacOS/PixelGuard" .
cat > "$bundle/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleIdentifier</key><string>local.pixelguard.editor</string>
  <key>CFBundleName</key><string>PixelGuard</string>
  <key>CFBundleExecutable</key><string>PixelGuard</string>
  <key>CFBundleVersion</key><string>1</string>
  <key>CFBundleShortVersionString</key><string>1.0</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
codesign --force --sign - "$bundle"
codesign --verify --strict "$bundle"
