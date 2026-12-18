# PixelGuard

macOS와 Windows에서 JPEG, PNG 사진의 민감한 부분을 가리는 Go 데스크톱 앱입니다. 이미지 처리와 저장은 로컬에서 이루어집니다.

## Windows 설치와 제거

1. Windows x64에서 `PixelGuard-Setup-x64.exe`를 실행합니다. 현재 사용자 계정의 `%LOCALAPPDATA%\Programs\PixelGuard`에 설치되며 관리자 권한은 필요하지 않습니다.
2. 설치 완료 화면에서 앱을 바로 실행하거나 바탕 화면에 바로가기를 만들 수 있습니다. 이후에는 시작 메뉴에서 **PixelGuard**를 실행합니다.
3. 업데이트할 때는 편집한 사진을 저장하고 앱을 닫은 뒤 새 설치 파일을 실행합니다.

제거하려면 앱을 닫고 **설정 → 앱 → 설치된 앱 → PixelGuard → 제거**를 선택합니다. 설치한 프로그램과 바로가기만 제거하며 원본 사진과 저장한 사본은 유지합니다.

설치 없이 사용하려면 `pixelguard.exe`만 실행하세요. 현재 Windows 배포 파일에는 코드 서명이 없습니다.

## 실행

macOS에서는 `dist/PixelGuard.app`을 더블 클릭합니다. 두 운영체제 모두 앱을 실행한 뒤 파일 선택창에서 사진을 열거나 열린 창에 이미지 파일 하나를 끌어 놓을 수 있습니다.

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

- 선택 영역 바깥의 색을 거리와 투명도에 따라 섞어 불투명한 모자이크를 만듭니다. 단색 배경에서도 블록마다 밝기가 조금씩 달라집니다. 사진 전체를 선택하는 등 주변에서 색을 얻을 수 없으면 중간 밝기의 회색을 사용합니다.
- 가린 영역 안의 원본 색은 사용하지 않습니다. 이웃한 부분을 추가로 가리거나 실행 취소하면 기존 모자이크의 색도 다시 맞춥니다. 사본에는 편집 기록, EXIF, GPS, 원본 미리보기를 넣지 않습니다. 주변 내용으로 가린 부분을 추측할 수 있으므로 공유 전 사본을 확인하세요.
- 원본과 기존 사본을 덮어쓰지 않습니다. 예를 들어 `photo.jpg`에서 `photo_pixelated.jpg`, `photo_pixelated_2.jpg` 순으로 생성합니다.
- 파일을 열었을 때의 **원본 바이트 수 이하**로만 저장합니다. PNG는 무손실 압축을 먼저 시도하고, 투명도가 없는 경우에만 필요에 따라 JPEG로 변환합니다. JPEG는 용량에 맞게 품질을 조절하므로 선택 영역 밖의 화질도 달라질 수 있습니다.
- 해상도와 투명도를 유지한 채 용량 제한을 충족할 수 없으면 오류를 표시하고 사본을 만들지 않습니다. 편집 내용은 창에 남습니다.
- 최대 1억 픽셀의 정지 이미지를 지원합니다. 편집은 채널당 8비트로 이루어지며 JPEG의 EXIF 방향을 반영합니다. 원본의 색상 프로필은 사본에 포함되지 않습니다.

## 소스에서 빌드

Go 1.23 이상과 C 컴파일러가 필요합니다. macOS는 Xcode Command Line Tools, Windows는 PATH에 등록된 MinGW-w64의 `gcc`와 `windres`를 사용합니다. 첫 빌드에는 Go 모듈 다운로드를 위한 네트워크 연결이 필요합니다.

### Makefile 사용

GNU Make와 POSIX 셸이 있으면 다음 명령을 사용할 수 있습니다. Windows에서는 Git Bash 또는 MSYS2에서 실행하세요.

```sh
make                         # 전체 명령 보기
make deps                    # 모듈 다운로드 및 검증
make check                   # 서식 검사, 정적 분석, 테스트
make run IMAGE="사진 1.png"  # IMAGE를 생략하면 파일 선택창 열기
make build                   # 현재 운영체제용 앱 빌드
make package                 # macOS용 ZIP 또는 Windows용 설치 파일과 무설치 EXE 생성
make windows                 # dist/pixelguard.exe 생성
make windows-installer       # dist/pixelguard.exe와 dist/PixelGuard-Setup-x64.exe 생성
```

macOS에서 `make build`는 임시 서명한 앱과 터미널용 실행 파일을 함께 만듭니다. macOS에서 Windows x64용 실행 파일을 만들려면 MinGW-w64의 `x86_64-w64-mingw32-gcc`와 `x86_64-w64-mingw32-windres`를 PATH에 등록하고 `make windows`를 실행하세요.

### Windows 설치 프로그램 빌드

설치 파일을 만들 때는 NSIS 3의 `makensis`가 추가로 필요합니다. Windows에서는 [NSIS](https://nsis.sourceforge.io/Download)를 설치하고 `makensis.exe`가 있는 폴더(일반적으로 `C:\Program Files (x86)\NSIS`)를 PATH에 추가하세요. macOS에서는 `brew install makensis`로 설치합니다.

두 운영체제 모두 `make windows-installer`를 실행하면 Windows x64 앱을 빌드한 뒤 설치 파일로 묶습니다. Windows에서는 `make package`도 같은 작업을 수행합니다. 기본 버전은 `1.0.0`입니다. 예를 들어 `make windows-installer VERSION=1.2.3`으로 설치 파일과 Windows 설치 앱 목록에 표시할 버전을 지정합니다.

앱 실행 시 표시할 아이콘은 `assets/PixelGuard.png`에 있습니다. macOS 빌드는 이 PNG로 여러 해상도의 ICNS를 만들어 앱 번들에 넣습니다. Windows 빌드는 `assets/PixelGuard.ico`를 앱과 설치·제거 프로그램에 포함하므로 아이콘을 교체할 때는 두 파일을 함께 갱신하세요.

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

Windows의 Git Bash에서는 `sh scripts/build-windows.sh`를 실행합니다. PowerShell에서는 다음 명령으로 아이콘을 포함한 GUI 실행 파일을 빌드합니다.

```powershell
New-Item -ItemType Directory -Force dist | Out-Null
windres -i assets/PixelGuard.rc -O coff -o dist/PixelGuard.o
go build -trimpath -ldflags="-H=windowsgui -s -w -linkmode=external -extldflags=dist/PixelGuard.o" -o dist/pixelguard.exe .
```

GitHub Actions는 macOS와 Windows에서 테스트와 빌드를 수행합니다. Windows에서는 자동 설치, 재설치, 제거와 사용자 파일 보존을 검증한 뒤 설치 파일과 무설치 실행 파일을 함께 아티팩트로 보관합니다.
