# Memuat lingkungan perkakas (JDK, Android SDK, NDK, Go) untuk skrip lain
# di folder ini.
#
# Dipakai:  . (Join-Path $PSScriptRoot "env.ps1")
#
# Lokasi folder perkakas bisa dipindah lewat variabel lingkungan
# WHATSPETT_PERKAKAS; bawaannya mengikuti mesin pengembang.
$akar = $env:WHATSPETT_PERKAKAS
if (-not $akar) { $akar = 'D:\Project\perkakas' }

$envPerkakas = Join-Path $akar 'env.ps1'
if (Test-Path $envPerkakas) {
    . $envPerkakas
} else {
    Write-Host "env.ps1 perkakas tidak ada di $akar -- memakai JDK/SDK/Go dari PATH." -ForegroundColor Yellow
}
$env:WHATSPETT_GRADLE_HOME = Join-Path $akar 'gradle-home'