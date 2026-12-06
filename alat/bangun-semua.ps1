# =========================================================
#  Bangun semuanya: Go -> .aar -> APK
#  Pakai:  .\alat\bangun-semua.ps1
# =========================================================
$ErrorActionPreference = "Stop"

& (Join-Path $PSScriptRoot "bind-go.ps1")
if ($LASTEXITCODE -ne 0 -and $null -ne $LASTEXITCODE) {
    Write-Host "bind-go gagal, berhenti." -ForegroundColor Red
    exit 1
}

& (Join-Path $PSScriptRoot "build-apk.ps1")
if ($LASTEXITCODE -ne 0 -and $null -ne $LASTEXITCODE) {
    Write-Host "build-apk gagal." -ForegroundColor Red
    exit 1
}
