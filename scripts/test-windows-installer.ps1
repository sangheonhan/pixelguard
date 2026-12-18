$ErrorActionPreference = 'Stop'
$setup = Get-Item "$PSScriptRoot\..\dist\PixelGuard-Setup-x64.exe"
$expectedHash = (Get-FileHash "$PSScriptRoot\..\dist\pixelguard.exe").Hash
$installDir = Join-Path $env:LOCALAPPDATA 'Programs\PixelGuard'
$app = Join-Path $installDir 'pixelguard.exe'
$uninstaller = Join-Path $installDir 'Uninstall.exe'
$shortcut = Join-Path ([Environment]::GetFolderPath('Programs')) 'PixelGuard.lnk'
$desktop = Join-Path ([Environment]::GetFolderPath('DesktopDirectory')) 'PixelGuard.lnk'
$key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\PixelGuard'
$userFile = Join-Path $installDir '사용자 파일.txt'

function Invoke-SilentSetup([string]$Path) {
    $process = Start-Process -FilePath $Path -ArgumentList '/S' -Wait -PassThru
    if ($process.ExitCode -ne 0) {
        throw "$Path 실행 실패 (종료 코드 $($process.ExitCode))"
    }
}

function Assert-Installed {
    $entry = Get-ItemProperty -LiteralPath $key
    if ($entry.DisplayName -ne 'PixelGuard' -or
        $entry.DisplayVersion -ne $setup.VersionInfo.ProductVersion -or
        $entry.InstallLocation -ne $installDir -or
        $entry.UninstallString -ne ('"{0}"' -f $uninstaller) -or
        $entry.QuietUninstallString -ne ('"{0}" /S' -f $uninstaller)) {
        throw '설치된 앱 등록 정보가 올바르지 않습니다.'
    }
    if ((Get-FileHash -LiteralPath $app).Hash -ne $expectedHash -or
        !(Test-Path -LiteralPath $uninstaller -PathType Leaf)) {
        throw '설치한 앱 또는 제거 프로그램을 확인할 수 없습니다.'
    }
    $shell = New-Object -ComObject WScript.Shell
    if ($shell.CreateShortcut($shortcut).TargetPath -ne $app -or (Test-Path -LiteralPath $desktop)) {
        throw '시작 메뉴 또는 바탕 화면 바로가기 설정이 올바르지 않습니다.'
    }
}

# 기존 설치나 사용자 바로가기가 있는 계정에서는 실행하지 않습니다.
foreach ($path in $installDir, $key, $shortcut, $desktop) {
    if (Test-Path -LiteralPath $path) {
        throw "테스트 전에 이미 존재하는 항목입니다. $path"
    }
}

Invoke-SilentSetup $setup.FullName
Assert-Installed

# 이전 실행 파일은 교체하고 사용자가 추가한 파일은 유지해야 합니다.
[IO.File]::WriteAllText($userFile, '보존')
[IO.File]::WriteAllText($app, '이전 버전')
Invoke-SilentSetup $setup.FullName
Assert-Installed

Invoke-SilentSetup $uninstaller
foreach ($path in $app, $uninstaller, $key, $shortcut, $desktop) {
    if (Test-Path -LiteralPath $path) {
        throw "제거 후에도 항목이 남아 있습니다. $path"
    }
}
if ([IO.File]::ReadAllText($userFile) -ne '보존') {
    throw '사용자 파일이 변경되었습니다.'
}
Remove-Item -LiteralPath $userFile
[IO.Directory]::Delete($installDir)
