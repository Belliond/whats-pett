# Pasang APK ke HP lewat USB (opsional -- ketuk berkas juga bisa).
# Pakai:  .\alat\pasang-apk.ps1
. D:\Project\perkakas\env.ps1

$apk = Join-Path $PSScriptRoot "..\WhatsPett.apk"
if (-not (Test-Path $apk)) {
    Write-Host "APK belum ada. Jalankan .\alat\build-apk.ps1 dulu." -ForegroundColor Red
    exit 1
}

Write-Host "Perangkat terhubung:" -ForegroundColor Cyan
adb devices
Write-Host "Memasang $apk ..." -ForegroundColor Cyan
adb install -r $apk