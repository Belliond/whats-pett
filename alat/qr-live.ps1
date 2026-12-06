# =========================================================
#  Tampilkan QR WhatsPett di LAPTOP (HP tetap yang memindai)
#
#  Aplikasi menyalakan server kecil di HP (127.0.0.1:8770).
#  Skrip ini menyambungkannya ke laptop lewat `adb forward`,
#  lalu membuka halamannya di peramban.
#
#  Pakai:  .\alat\qr-live.ps1
#          .\alat\qr-live.ps1 -Token <token>
#
#  Tanpa -Token, halaman meminta token sekali; ambil dari
#  aplikasi: menu ⋮ → "Token server lokal" → Salin.
# =========================================================
param([string]$Token = "")
$ErrorActionPreference = "Stop"
. (Join-Path $PSScriptRoot "env.ps1")

$adb = Join-Path $env:ANDROID_HOME "platform-tools\adb.exe"
if (-not (Test-Path $adb)) { $adb = "adb" }

# 1. Pastikan aplikasi jalan.
& $adb shell am start -n com.whatspett.app/com.whatspett.MainActivity | Out-Null
Start-Sleep -Seconds 2

# 2. Sambungkan port 8770 laptop -> 8770 HP.
#    (adb forward: laptop yang menyambung ke server di HP)
& $adb forward tcp:8770 tcp:8770

$url = "http://localhost:8770"
if ($Token) { $url += "/?t=" + [uri]::EscapeDataString($Token) }
Write-Host "QR live: $url" -ForegroundColor Green
if (-not $Token) {
    Write-Host "Tempel token dari aplikasi: menu (titik tiga) -> Token server lokal" -ForegroundColor Yellow
}
Start-Process $url
