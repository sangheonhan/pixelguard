SHELL := sh
.DEFAULT_GOAL := help

.PHONY: help deps run fmt fmt-check vet test check build macos windows package clean

help: ## 사용 가능한 명령을 표시합니다.
	@echo "PixelGuard  |  make <target>"
	@awk -F ':.*## ' '/^[a-z-]+:.*## / { printf "  %-12s %s\n", $$1, $$2 }' Makefile

deps: ## Go 모듈을 다운로드하고 무결성을 확인합니다.
	go mod download
	go mod verify

run: ## 앱을 실행합니다. 예) make run IMAGE="사진 1.png"
	go run . $${IMAGE:+"$$IMAGE"}

fmt: ## Go 소스에 표준 서식을 적용합니다.
	gofmt -w *.go internal

fmt-check: ## 소스를 수정하지 않고 서식을 검사합니다.
	@files="$$(gofmt -l *.go internal)" || exit 1; \
	if [ -n "$$files" ]; then \
		printf '%s\n' "$$files" "위 파일에 서식 적용이 필요합니다. make fmt를 실행하세요." >&2; \
		exit 1; \
	fi

vet: ## Go 정적 분석을 실행합니다.
	go vet ./...

test: ## 전체 패키지를 테스트합니다.
	go test ./...

check: fmt-check vet test ## 서식, 정적 분석, 테스트를 모두 실행합니다.

build: ## 현재 운영체제용 앱을 dist/에 빌드합니다.
package: ## macOS에서는 ZIP, Windows에서는 EXE를 만듭니다.

ifeq ($(OS),Windows_NT)
build package: windows
else ifeq ($(shell uname -s),Darwin)
build: macos
# unzip이 앱 번들 안에 서명에 없는 ._* 파일을 만들지 않도록 합니다.
package: macos
	ditto -c -k --norsrc --keepParent dist/PixelGuard.app dist/PixelGuard-macOS.zip
else
build package:
	@echo "PixelGuard는 macOS와 Windows 빌드를 지원합니다." >&2; exit 1
endif

macos: ## macOS 앱 번들에 임시 서명하고 터미널용 실행 파일을 빌드합니다.
	@test "$$(go env GOHOSTOS)" = darwin && test "$$(go env GOOS)" = darwin || \
		{ echo "macOS에서 GOOS=darwin으로 빌드하세요." >&2; exit 1; }
	sh scripts/build-macos.sh
	go build -trimpath -o dist/pixelguard .

# 다른 운영체제에서는 MinGW-w64로 Windows x64용 바이너리를 빌드합니다.
ifneq ($(OS),Windows_NT)
windows: export GOARCH := amd64
windows: export CC := x86_64-w64-mingw32-gcc
windows: export WINDRES := x86_64-w64-mingw32-windres
endif
windows: ## Windows GUI 실행 파일 dist/pixelguard.exe를 빌드합니다.
ifneq ($(OS),Windows_NT)
	@command -v "$(firstword $(CC))" >/dev/null || \
		{ echo "Windows 교차 빌드에는 MinGW-w64가 필요합니다. $(firstword $(CC))를 PATH에서 찾을 수 없습니다." >&2; exit 1; }
endif
	sh scripts/build-windows.sh

clean: ## dist/에서 PixelGuard 빌드 결과물만 삭제합니다.
	rm -f dist/pixelguard dist/pixelguard.exe dist/PixelGuard-macOS.zip dist/PixelGuard.o
	rm -rf dist/PixelGuard.app dist/PixelGuard.iconset
