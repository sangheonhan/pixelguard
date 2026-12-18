# -*- coding: utf-8 -*-
Unicode true
RequestExecutionLevel user
ManifestDPIAware true
SetCompressor /SOLID lzma
AllowSkipFiles off

!include "MUI2.nsh"
!include "x64.nsh"

!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\PixelGuard"
Name "PixelGuard"
OutFile "../dist/PixelGuard-Setup-x64.exe"
InstallDir "$LOCALAPPDATA\Programs\PixelGuard"
VIProductVersion "${VERSION}.0"
VIAddVersionKey "ProductName" "PixelGuard"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileDescription" "PixelGuard 설치 프로그램"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "© PixelGuard contributors"

!define MUI_ICON "../assets/PixelGuard.ico"
!define MUI_UNICON "../assets/PixelGuard.ico"
!define MUI_WELCOMEPAGE_TEXT "현재 사용자 계정에 PixelGuard(${VERSION})를 설치합니다.$\r$\n$\r$\n설치 위치$\r$\n$INSTDIR$\r$\n$\r$\n이미 PixelGuard를 사용 중이라면 편집한 사진을 저장하고 앱을 닫아 주세요."
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!define MUI_FINISHPAGE_TEXT "시작 메뉴에서 PixelGuard를 실행할 수 있습니다."
!define MUI_FINISHPAGE_RUN "$INSTDIR\pixelguard.exe"
!define MUI_FINISHPAGE_SHOWREADME
!define MUI_FINISHPAGE_SHOWREADME_TEXT "바탕 화면에 바로가기 만들기"
!define MUI_FINISHPAGE_SHOWREADME_NOTCHECKED
!define MUI_FINISHPAGE_SHOWREADME_FUNCTION CreateDesktopShortcut
!insertmacro MUI_PAGE_FINISH

!define MUI_UNCONFIRMPAGE_TEXT_TOP "PixelGuard와 설치 시 만든 바로가기를 제거합니다. 원본 사진과 저장한 사본은 그대로 남습니다."
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_UNPAGE_FINISH
!insertmacro MUI_LANGUAGE "Korean"

Function .onInit
    ${IfNot} ${RunningX64}
        MessageBox MB_OK|MB_ICONSTOP "PixelGuard를 설치하려면 64비트 Windows가 필요합니다." /SD IDOK
        Abort
    ${EndIf}
FunctionEnd

Section "PixelGuard"
    SetShellVarContext current
    SetRegView 64
    ClearErrors
    SetOutPath "$INSTDIR"
    IfErrors installFailed
    File "../dist/pixelguard.exe"
    WriteUninstaller "$INSTDIR\Uninstall.exe"
    IfErrors installFailed
    CreateShortcut "$SMPROGRAMS\PixelGuard.lnk" "$INSTDIR\pixelguard.exe"

    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "PixelGuard"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\pixelguard.exe"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
    WriteRegStr HKCU "${UNINSTALL_KEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
    SectionGetSize 0 $0
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "EstimatedSize" $0
    IfErrors installFailed
    Return

installFailed:
    MessageBox MB_OK|MB_ICONSTOP "PixelGuard 설치를 완료하지 못했습니다. 앱을 닫고 다시 시도해 주세요." /SD IDOK
    Abort
SectionEnd

Function CreateDesktopShortcut
    ${IfNot} ${FileExists} "$DESKTOP\PixelGuard.lnk"
        ClearErrors
        CreateShortcut "$DESKTOP\PixelGuard.lnk" "$INSTDIR\pixelguard.exe"
        ${If} ${Errors}
            MessageBox MB_OK|MB_ICONEXCLAMATION "바탕 화면 바로가기를 만들지 못했습니다. 시작 메뉴에서 PixelGuard를 실행해 주세요."
        ${Else}
            WriteRegDWORD HKCU "${UNINSTALL_KEY}" "DesktopShortcut" 1
        ${EndIf}
    ${EndIf}
FunctionEnd

Section "Uninstall"
    SetShellVarContext current
    SetRegView 64
    ReadRegStr $0 HKCU "${UNINSTALL_KEY}" "InstallLocation"
    ${If} $0 != $INSTDIR
        MessageBox MB_OK|MB_ICONSTOP "설치 위치를 확인하지 못했습니다. PixelGuard를 다시 설치한 뒤 제거해 주세요." /SD IDOK
        Abort
    ${EndIf}

    ReadRegDWORD $1 HKCU "${UNINSTALL_KEY}" "DesktopShortcut"
    ClearErrors
    Delete "$INSTDIR\pixelguard.exe"
    IfErrors uninstallFailed
    ${If} $1 == 1
        Delete "$DESKTOP\PixelGuard.lnk"
    ${EndIf}
    Delete "$SMPROGRAMS\PixelGuard.lnk"
    IfErrors uninstallFailed
    Delete "$INSTDIR\Uninstall.exe"
    IfErrors uninstallFailed
    DeleteRegKey HKCU "${UNINSTALL_KEY}"
    IfErrors uninstallFailed
    ; 사용자가 추가한 파일이 남아 있으면 폴더를 유지합니다.
    RMDir "$INSTDIR"
    Return

uninstallFailed:
    MessageBox MB_OK|MB_ICONSTOP "PixelGuard를 제거하지 못했습니다. 앱을 닫고 다시 시도해 주세요." /SD IDOK
    Abort
SectionEnd
