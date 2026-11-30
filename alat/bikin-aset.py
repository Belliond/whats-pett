"""Bikin aset WhatsPett dari logo: versi transparan + ikon launcher.

Jalankan dari akar proyek:
    python alat/bikin-aset.py
"""
from pathlib import Path

from PIL import Image, ImageChops, ImageDraw

AKAR = Path(__file__).resolve().parent.parent
LOGO = AKAR / "logo whatspett.png"
RES = AKAR / "android/app/src/main/res"
NODPI = RES / "drawable-nodpi"

# ---------------------------------------------------------------- logo transparan
sumber = Image.open(LOGO).convert("RGB")

# Latar logo hampir hitam: jadikan transparan. Pakai kanal paling terang
# (bukan rerata) supaya biru-lavender sayap tetap pekat, sementara
# gelapnya hilang. Kilau redup jadi setengah transparan.
r, g, b = sumber.split()
alpha = ImageChops.lighter(ImageChops.lighter(r, g), b).point(
    # Latar sumber bukan hitam murni (~#0A0E16); buang ambang itu dulu
    # supaya tidak tersisa kotak samar di sekitar sayap.
    lambda v: 0 if v <= 26 else min(255, int((v - 26) * 1.55))
)
logo = sumber.convert("RGBA")
logo.putalpha(alpha)

kotak = alpha.point(lambda v: 255 if v > 12 else 0).getbbox()
logo = logo.crop(kotak)
logo.thumbnail((400, 400), Image.LANCZOS)
for lama in NODPI.glob("logo.*"):
    lama.unlink()
logo.save(NODPI / "logo.webp", "WEBP", quality=92, method=6)
print("logo.webp", logo.size)

# ---------------------------------------------------------------- ikon launcher
def bujur(img: Image.Image, sisi: int) -> Image.Image:
    return img.resize((sisi, sisi), Image.LANCZOS)


# Ikon biasa: logo utuh di atas hitam, dipotong persegi di tengah.
latar_ikon = Image.new("RGB", (sumber.height, sumber.height), (8, 12, 20))
ktx, kty = (sumber.width - sumber.height) // 2, 0
latar_ikon.paste(sumber.crop((ktx, kty, ktx + sumber.height, sumber.height)), (0, 0))

# Foreground adaptive: logo transparan, muat di 62% area 108dp (safe zone).
def foreground(sisi: int) -> Image.Image:
    kanvas = Image.new("RGBA", (sisi, sisi), (0, 0, 0, 0))
    isi = int(sisi * 0.62)
    kecil = logo.copy()
    kecil.thumbnail((isi, isi), Image.LANCZOS)
    kanvas.paste(kecil, ((sisi - kecil.width) // 2, (sisi - kecil.height) // 2), kecil)
    return kanvas


# Nama folder -> (ikon biasa, ikon bulat, foreground adaptive)
UKURAN = {
    "mdpi": (48, 108),
    "hdpi": (72, 162),
    "xhdpi": (96, 216),
    "xxhdpi": (144, 324),
    "xxxhdpi": (192, 432),
}

for folder, (biasa, fg) in UKURAN.items():
    tujuan = RES / f"mipmap-{folder}"
    tujuan.mkdir(parents=True, exist_ok=True)
    for lama in tujuan.glob("ic_launcher*"):
        lama.unlink()
    ikon = bujur(latar_ikon, biasa)
    ikon.save(tujuan / "ic_launcher.png")
    # Ikon bulat: topeng lingkaran.
    bulat = Image.new("RGBA", (biasa, biasa), (0, 0, 0, 0))
    topeng = Image.new("L", (biasa * 4, biasa * 4), 0)
    ImageDraw.Draw(topeng).ellipse((0, 0, biasa * 4 - 1, biasa * 4 - 1), fill=255)
    topeng = topeng.resize((biasa, biasa), Image.LANCZOS)
    bulat.paste(ikon, (0, 0), topeng)
    bulat.save(tujuan / "ic_launcher_round.png")

    dpi = RES / f"drawable-{folder}"
    dpi.mkdir(parents=True, exist_ok=True)
    foreground(fg).save(dpi / "ic_launcher_foreground.png")

print("ikon launcher selesai")