# PixelGuard

macOS와 Windows에서 JPEG, PNG 사진의 민감한 부분을 가리는 Go 데스크톱 앱입니다. 이미지 처리와 저장은 로컬에서 이루어집니다.

## 실행

macOS에서는 `dist/PixelGuard.app`, Windows에서는 `dist/pixelguard.exe`를 더블 클릭하고 파일 선택창에서 사진을 엽니다. 열린 창에 이미지 파일 하나를 끌어 놓아도 됩니다.

터미널에서 실행할 때는 이미지 경로를 첫 번째 인자로 전달합니다. 경로를 생략하면 파일 선택창이 열립니다.

```sh
# macOS
./dist/pixelguard "/Users/me/Pictures/사진 1.png"
```

```powershell
# Windows
.\dist\pixelguard.exe "C:\Users\me\Pictures\사진 1.png"
```

## 편집과 저장

1. 사진에서 가릴 범위를 여유 있게 드래그합니다. 테두리나 모서리로 크기를 조절하고 상자 안쪽을 드래그해 이동합니다.
2. **P**를 눌러 픽셀화를 적용합니다. 여러 곳을 가리려면 선택과 적용을 반복합니다.
3. **S**를 눌러 원본 폴더에 사본을 저장합니다. 하단에서 파일명과 저장 전후의 바이트 수를 확인합니다.

| 동작 | macOS | Windows |
|---|---|---|
| 사진 열기 | ⌘O | Ctrl+O |
| 선택 해제 | Esc | Esc |
| 픽셀화 | P | P |
| 마지막 픽셀화 취소 | ⌘Z | Ctrl+Z |
| 사본 저장 | S 또는 ⌘S | S 또는 Ctrl+S |

선택 상자가 남아 있으면 저장이 보류됩니다. **P**로 적용하거나 **Esc**로 선택을 해제하세요. 적용을 한 번 이상 해야 저장할 수 있습니다.

## 처리 방식과 제한

- 선택 범위의 색과 투명도를 원본과 무관한 불투명 회색 블록으로 덮습니다. 사본에는 편집 기록, EXIF, GPS, 원본 미리보기를 넣지 않습니다. 주변 내용으로 가린 부분을 추측할 수 있으므로 공유 전 사본을 확인하세요.
- 원본과 기존 사본을 덮어쓰지 않습니다. 예를 들어 `photo.jpg`에서 `photo_pixelated.jpg`, `photo_pixelated_2.jpg` 순으로 생성합니다.
- 파일을 열었을 때의 **원본 바이트 수 이하**로만 저장합니다. PNG는 무손실 압축을 먼저 시도하고, 투명도가 없는 경우에만 필요에 따라 JPEG로 변환합니다. JPEG는 용량에 맞게 품질을 조절하므로 선택 영역 밖의 화질도 달라질 수 있습니다.
- 해상도와 투명도를 유지한 채 용량 제한을 충족할 수 없으면 오류를 표시하고 사본을 만들지 않습니다. 편집 내용은 창에 남습니다.
- 최대 1억 픽셀의 정지 이미지를 지원합니다. 편집은 채널당 8비트로 이루어지며 JPEG의 EXIF 방향을 반영합니다. 원본의 색상 프로필은 사본에 포함되지 않습니다.

## 소스에서 빌드

Go 1.23 이상과 C 컴파일러가 필요합니다. macOS는 Xcode Command Line Tools, Windows는 PATH에 등록된 MinGW-w64 GCC를 사용합니다. 첫 빌드에는 Go 모듈 다운로드를 위한 네트워크 연결이 필요합니다.

### Makefile 사용

GNU Make와 POSIX 셸이 있으면 다음 명령을 사용할 수 있습니다. Windows에서는 Git Bash 또는 MSYS2에서 실행하세요.

```sh
make                         # 전체 명령 보기
make deps                    # 모듈 다운로드 및 검증
make check                   # 서식 검사, 정적 분석, 테스트
make run IMAGE="사진 1.png"  # IMAGE를 생략하면 파일 선택창 열기
make build                   # 현재 운영체제용 앱 빌드
make package                 # dist/PixelGuard-macOS.zip 또는 dist/pixelguard.exe 생성
```

macOS에서 `make build`는 임시 서명한 앱과 터미널용 실행 파일을 함께 만듭니다. macOS에서 Windows x64용 실행 파일을 만들려면 MinGW-w64의 `x86_64-w64-mingw32-gcc`를 PATH에 등록하고 `make windows`를 실행하세요.

### Go 명령으로 직접 빌드

```sh
go mod download
go test ./...
go vet ./...
go run .
```

macOS에서 현재 CPU용 앱과 명령행 실행 파일을 빌드합니다. 앱 번들은 로컬 실행용 임시 서명(ad hoc)을 사용합니다.

```sh
sh scripts/build-macos.sh
go build -trimpath -o dist/pixelguard .
```

Windows PowerShell에서 GUI 실행 파일을 빌드합니다.

```powershell
go build -trimpath -ldflags="-H=windowsgui -s -w" -o dist/pixelguard.exe .
```

GitHub Actions 워크플로는 이 디렉터리가 저장소 루트인 경우 macOS와 Windows에서 테스트와 빌드를 수행하고 결과물을 아티팩트로 보관합니다.
