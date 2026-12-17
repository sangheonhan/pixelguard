# Repository Guidelines

## Project Structure

PixelGuard is a Go desktop app for masking sensitive areas in JPEG and PNG images. `main.go` starts Fyne and passes an optional image path to the UI.

- `internal/ui/` handles windows, selection geometry, mouse gestures, and shortcuts.
- `internal/editor/` applies masks and keeps undo history in memory.
- `internal/imageio/` loads images, handles JPEG orientation, and saves size-limited copies.

Tests live beside the code in `*_test.go` files and generate their own images. Keep generated binaries and app bundles in the ignored `dist/` directory.

## Build, Test, and Development Commands

Use Go 1.23 or newer with Xcode Command Line Tools on macOS or MinGW-w64 GCC on Windows. Run commands from the project root.

- `go mod download` fetches dependencies.
- `go run .` opens the file picker. Use `go run . "sample photo.png"` to open a file directly.
- `go test ./...` runs all tests. `go vet ./...` checks for common Go mistakes.
- `sh scripts/build-macos.sh` builds and signs `dist/PixelGuard.app` for local use.
- `go build -trimpath -ldflags="-H=windowsgui -s -w" -o dist/pixelguard.exe .` builds the Windows GUI executable.

## Coding Style and Naming

Format changed Go files with `gofmt -w` and use tabs for indentation. Follow Go naming conventions such as `Save` for exported methods and `newWindow` for private helpers. Group standard library, third-party, and local imports separately. Keep user-facing text in Korean.

## Testing Guidelines

Use Go’s `testing` package and Fyne’s `test.NewApp()` for UI workflows. Name tests after behavior, such as `TestUndoOverlapsAndClip`. Use `t.TempDir()` for file operations. CI runs vet, tests, and builds on macOS and Windows without a coverage threshold.

When changing masking or export, verify that masks are opaque and independent of source pixels. Saved copies must omit metadata and edit history, stay within the original byte size, and never overwrite existing files.

## Commits and Pull Requests

No Git history or PR template is available in this checkout. Suggested practice is to use short, imperative subjects such as `Preserve overlapping masks on undo`. Describe the behavior change, link related issues, and list platforms and tests run. Include screenshots with synthetic images for visible UI changes.
