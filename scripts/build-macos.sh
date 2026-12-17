#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
bundle=dist/PixelGuard.app
mkdir -p "$bundle/Contents/MacOS" "$bundle/Contents/Resources"
iconset=dist/PixelGuard.iconset
mkdir -p "$iconset"
for size in 16 32 128 256 512; do
    sips -z "$size" "$size" assets/PixelGuard.png --out "$iconset/icon_${size}x${size}.png" >/dev/null
    retina=$((size * 2))
    sips -z "$retina" "$retina" assets/PixelGuard.png --out "$iconset/icon_${size}x${size}@2x.png" >/dev/null
done
iconutil -c icns "$iconset" -o "$bundle/Contents/Resources/PixelGuard.icns"
go build -trimpath -ldflags="-s -w" -o "$bundle/Contents/MacOS/PixelGuard" .
cat > "$bundle/Contents/Info.plist" <<'PLIST'
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
  <key>CFBundleIdentifier</key><string>local.pixelguard.editor</string>
  <key>CFBundleName</key><string>PixelGuard</string>
  <key>CFBundleExecutable</key><string>PixelGuard</string>
  <key>CFBundleIconFile</key><string>PixelGuard.icns</string>
  <key>CFBundleVersion</key><string>1</string>
  <key>CFBundleShortVersionString</key><string>1.0</string>
  <key>CFBundlePackageType</key><string>APPL</string>
  <key>NSHighResolutionCapable</key><true/>
</dict>
</plist>
PLIST
codesign --force --sign - "$bundle"
codesign --verify --strict "$bundle"
