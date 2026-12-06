# Bangun ulang .aar dari kode Go (whatsmeow).
# Pakai:  .\alat\bind-go.ps1
. (Join-Path $PSScriptRoot "env.ps1")

$go   = Join-Path $PSScriptRoot "..\go"
$libs = Join-Path $PSScriptRoot "..\android\app\libs"
New-Item -ItemType Directory -Force -Path $libs | Out-Null

Push-Location $go
try {
    Write-Host "gomobile bind -> whatspett.aar ..." -ForegroundColor Cyan
    gomobile bind -target=android -androidapi 24 -o "$libs\whatspett.aar" ./mobile
    if ($LASTEXITCODE -eq 0) {
        Write-Host "OK: $libs\whatspett.aar" -ForegroundColor Green
    } else {
        # Tanpa exit, pemanggil (bangun-semua.ps1) lanjut dan melaporkan
        # sukses walau .aar lama yang terpakai.
        Write-Host "GAGAL (exit $LASTEXITCODE)" -ForegroundColor Red
        exit 1
    }
} finally {
    Pop-Location
}
