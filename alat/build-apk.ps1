# Bangun APK rilis (arm64, bertanda tangan) lalu salin ke ..\WhatsPett.apk
# Pakai:  .\alat\build-apk.ps1
. (Join-Path $PSScriptRoot "env.ps1")

$android = Join-Path $PSScriptRoot "..\android"
Push-Location $android
try {
    Write-Host "gradlew assembleRelease ..." -ForegroundColor Cyan
    & .\gradlew.bat -g $env:WHATSPETT_GRADLE_HOME assembleRelease
    if ($LASTEXITCODE -ne 0) {
        Write-Host "GAGAL (exit $LASTEXITCODE)" -ForegroundColor Red
        exit 1
    }
    $apk = Join-Path $android "app\build\outputs\apk\release\app-release.apk"
    $tujuan = Join-Path $PSScriptRoot "..\WhatsPett.apk"
    Copy-Item $apk $tujuan -Force -ErrorAction SilentlyContinue
    if (-not (Test-Path $tujuan) -or (Get-Item $tujuan).Length -eq 0) {
        Write-Host "GAGAL menyalin APK ke $tujuan" -ForegroundColor Red
        exit 1
    }
    Write-Host "OK: $tujuan ($([math]::Round((Get-Item $tujuan).Length/1MB,1)) MB)" -ForegroundColor Green
} finally {
    Pop-Location
}