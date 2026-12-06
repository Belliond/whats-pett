# Pasang APK ke HP lewat USB (opsional -- ketuk berkas juga bisa).
# Pakai:  .\alat\pasang-apk.ps1
. (Join-Path $PSScriptRoot "env.ps1")

$apk = Join-Path $PSScriptRoot "..\WhatsPett.apk"
if (-not (Test-Path $apk)) {
    Write-Host "APK belum ada. Jalankan .\alat\build-apk.ps1 dulu." -ForegroundColor Red
    exit 1
}

Write-Host "Perangkat terhubung:" -ForegroundColor Cyan
adb devices
Write-Host "Memasang $apk ..." -ForegroundColor Cyan
adb install -r $apk
if ($LASTEXITCODE -ne 0) {
    Write-Host "GAGAL memasang (exit $LASTEXITCODE) -- cek kabel, USB debugging, atau pasang manual dengan mengetuk WhatsPett.apk" -ForegroundColor Red
    exit 1
}
Write-Host "OK: terpasang" -ForegroundColor Green