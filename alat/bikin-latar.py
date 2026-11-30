"""Latar WhatsPett: lanskap senja yang tenang + bunga sakura.

Digambar sendiri (bukan aset pihak ketiga) supaya ukuran APK kecil
dan warnanya bisa disetel. Semua digambar 2x lalu diturunkan, jadi
tidak ada garis bergerigi.

Jalankan dari akar proyek:
    python alat/bikin-latar.py
"""
from pathlib import Path
import math
import random

from PIL import Image, ImageDraw, ImageFilter, ImageEnhance

AKAR = Path(__file__).resolve().parent.parent
TUJUAN = AKAR / "android/app/src/main/res/drawable-nodpi/latar.webp"

W0, H0 = 1080, 2340          # ukuran akhir (potret panjang)
S = 2                        # pengganda gambar (anti-gerigi)
W, H = W0 * S, H0 * S
CAKRAWALA = int(H * 0.600)   # garis air


# ---------------------------------------------------------------- pembantu

def gradien(lebar: int, tinggi: int, berhenti) -> Image.Image:
    """Gradien tegak dari daftar (posisi 0..1, warna RGB)."""
    kolom = Image.new("RGB", (1, tinggi))
    px = kolom.load()
    for y in range(tinggi):
        t = y / max(1, tinggi - 1)
        warna = berhenti[-1][1]
        for i in range(len(berhenti) - 1):
            p0, c0 = berhenti[i]
            p1, c1 = berhenti[i + 1]
            if p0 <= t <= p1:
                u = 0.0 if p1 == p0 else (t - p0) / (p1 - p0)
                warna = tuple(int(c0[k] + (c1[k] - c0[k]) * u) for k in range(3))
                break
        px[0, y] = warna
    return kolom.resize((lebar, tinggi), Image.BILINEAR)


def campur(a, b, t: float):
    return tuple(int(a[k] + (b[k] - a[k]) * t) for k in range(3))


def ridge(dasar: float, amp: float, seed: int):
    """Garis punggung bukit: jumlah beberapa gelombang sinus."""
    rnd = random.Random(seed)
    ombak = [
        (rnd.uniform(0.55, 1.0) * amp, rnd.uniform(0.6, 1.2), rnd.uniform(0, math.tau)),
        (rnd.uniform(0.25, 0.45) * amp, rnd.uniform(1.3, 2.2), rnd.uniform(0, math.tau)),
        (rnd.uniform(0.08, 0.18) * amp, rnd.uniform(2.8, 4.5), rnd.uniform(0, math.tau)),
    ]
    titik = []
    for x in range(-8, W + 9, 4):
        u = x / W
        y = dasar
        for a, f, p in ombak:
            y -= a * math.sin(u * f * math.tau + p)
        titik.append((x, y))
    return titik


# ---------------------------------------------------------------- langit

print("langit ...")
img = Image.new("RGB", (W, H), (22, 28, 44))
img.paste(gradien(W, CAKRAWALA, [
    (0.00, (58, 69, 94)),
    (0.30, (98, 109, 138)),
    (0.58, (151, 153, 176)),
    (0.80, (198, 187, 201)),
    (1.00, (233, 214, 217)),
]), (0, 0))

# Cahaya matahari rendah di dekat garis air.
cahaya = Image.new("L", (W // 8, CAKRAWALA // 8), 0)
gd = ImageDraw.Draw(cahaya)
cx, cy = W // 16 * 0.50, CAKRAWALA // 8 * 0.94
r = W // 8 * 0.62
for i in range(90, 0, -1):
    rr = r * i / 90
    gd.ellipse((cx - rr, cy - rr * 0.7, cx + rr, cy + rr * 0.7),
               fill=int(115 * (1 - i / 90) ** 2))
cahaya = cahaya.resize((W, CAKRAWALA), Image.BILINEAR).filter(ImageFilter.GaussianBlur(18))
img.paste(Image.composite(Image.new("RGB", (W, CAKRAWALA), (255, 238, 226)),
                          img.crop((0, 0, W, CAKRAWALA)), cahaya), (0, 0))

# ---------------------------------------------------------------- gunung

print("gunung ...")
langit_air = (233, 214, 217)

# Puncak bersalju di tengah (Fuji kecil), samar karena kabut.
puncak_x = W * 0.47
puncak_y = CAKRAWALA * 0.33
dasar_y = CAKRAWALA * 0.72
setengah = W * 0.40
gd = ImageDraw.Draw(img)

# Kerucut digambar per potongan supaya kakinya larut ke kabut.
for i in range(48):
    t0, t1 = i / 48, (i + 1) / 48
    y0 = puncak_y + t0 * (dasar_y - puncak_y)
    y1 = puncak_y + t1 * (dasar_y - puncak_y)
    k0 = (t0 ** 1.18) * setengah
    k1 = (t1 ** 1.18) * setengah
    gd.polygon([(puncak_x - k0, y0), (puncak_x + k0, y0),
                (puncak_x + k1, y1), (puncak_x - k1, y1)],
               fill=campur((178, 182, 203), langit_air, 0.22 + 0.55 * t0))

# Tutup salju: ujung di puncak, tepi bawah bergerigi.
def tepi_salju(u: float, t: float):
    k = (t ** 1.18) * setengah
    return (puncak_x + u * k, puncak_y + t * (dasar_y - puncak_y))


T_SALJU = 0.27
pol = [tepi_salju(-1, T_SALJU)]
for i in range(1, 13):
    pol.append(tepi_salju(-1 + 2 * i / 12,
                          T_SALJU + (0.05 if i % 2 else 0.015)))
pol.append(tepi_salju(1, T_SALJU))
pol.append((puncak_x, puncak_y - 1 * S))
gd.polygon(pol, fill=campur((241, 243, 250), langit_air, 0.26))

# Bukit berlapis, makin dekat makin gelap.
for dasar, amp, seed, warna, kabut in [
    (0.585, 0.055, 11, (128, 136, 160), 0.62),
    (0.605, 0.075, 23, (104, 113, 140), 0.46),
    (0.640, 0.060, 37, (78, 88, 116), 0.30),
    (0.672, 0.045, 51, (55, 65, 92), 0.16),
]:
    titik = ridge(CAKRAWALA * dasar, CAKRAWALA * amp, seed)
    gd.polygon(titik + [(W, CAKRAWALA), (0, CAKRAWALA)],
               fill=campur(warna, langit_air, kabut))

# ---------------------------------------------------------------- air

print("air ...")
danau = gradien(W, H - CAKRAWALA, [
    (0.00, (98, 106, 130)),
    (0.10, (134, 139, 160)),
    (0.34, (178, 178, 196)),
    (0.68, (148, 152, 174)),
    (1.00, (88, 98, 122)),
])
# Tepi air mengikuti garis pantai bergelombang, bukan garis lurus.
pantai = Image.new("L", (W, H - CAKRAWALA), 0)
pd = ImageDraw.Draw(pantai)
pd.polygon(
    [(x, y - CAKRAWALA) for x, y in ridge(12 * S, 15 * S, 77)]
    + [(W, H - CAKRAWALA), (0, H - CAKRAWALA)],
    fill=255,
)
img.paste(danau, (0, CAKRAWALA), pantai.filter(ImageFilter.GaussianBlur(9 * S)))

# Pantulan: potongan langit di atas garis air, dibalik, dikaburkan.
tinggi_pantul = H - CAKRAWALA
band = img.crop((0, CAKRAWALA - tinggi_pantul, W, CAKRAWALA)).transpose(Image.FLIP_TOP_BOTTOM)
band = band.filter(ImageFilter.GaussianBlur(9 * S))
permukaan = img.crop((0, CAKRAWALA, W, H))
img.paste(Image.blend(permukaan, band.resize(permukaan.size, Image.BILINEAR), 0.38),
          (0, CAKRAWALA))

# Kabut tipis di garis air supaya peralihan langit-danau tidak keras.
kabut = Image.new("L", (W, H), 0)
ImageDraw.Draw(kabut).rectangle((0, CAKRAWALA - 18 * S, W, CAKRAWALA + 22 * S), fill=255)
kabut = kabut.filter(ImageFilter.GaussianBlur(34 * S)).point(lambda v: v // 3)
img = Image.composite(Image.new("RGB", (W, H), (238, 229, 230)), img, kabut)

# Kilau horizontal + jalur cahaya matahari.
kilau = Image.new("RGBA", (W, H), (0, 0, 0, 0))
kd = ImageDraw.Draw(kilau)
rnd = random.Random(99)
for _ in range(220):
    y = rnd.uniform(CAKRAWALA + 6, H * 0.97)
    tebal = max(1, int((y - CAKRAWALA) / (H - CAKRAWALA) * 5 * S))
    x = rnd.uniform(-0.1 * W, 1.1 * W)
    lebar = rnd.uniform(0.02, 0.13) * W
    kd.line((x, y, x + lebar, y), fill=(255, 250, 246, rnd.randint(6, 20)), width=tebal)
jalur = Image.new("L", (W // 8, H // 8), 0)
jd = ImageDraw.Draw(jalur)
for i in range(10):
    jd.rectangle((W // 16 * 0.40 + i * 2, CAKRAWALA // 8,
                  W // 16 * 0.62 + i * 2, H // 8), fill=16)
jalur = jalur.resize((W, H), Image.BILINEAR).filter(ImageFilter.GaussianBlur(26))
kilau = Image.composite(Image.new("RGBA", (W, H), (255, 240, 228, 70)), kilau, jalur)
img.paste(kilau, (0, 0), kilau)

# ---------------------------------------------------------------- pohon sakura

print("sakura ...")
sakura = Image.new("RGBA", (W, H), (0, 0, 0, 0))
sd = ImageDraw.Draw(sakura)
RND = random.Random(5)


def bunga(x, y, r):
    warna = RND.choice([(249, 205, 220), (244, 176, 197), (237, 155, 181), (252, 224, 232)])
    for k in range(5):
        a = k * math.tau / 5 + RND.uniform(-0.22, 0.22)
        ex = x + math.cos(a) * r * 0.62
        ey = y + math.sin(a) * r * 0.62
        sd.ellipse((ex - r * 0.55, ey - r * 0.46, ex + r * 0.55, ey + r * 0.46),
                   fill=warna + (255,))
    sd.ellipse((x - r * 0.16, y - r * 0.16, x + r * 0.16, y + r * 0.16),
               fill=(196, 108, 132, 255))


def lengkung(p0, p1, tekuk, tebal):
    """Satu ruas dahan yang melengkung halus, bukan garis patah."""
    mx = (p0[0] + p1[0]) / 2 - (p1[1] - p0[1]) * tekuk
    my = (p0[1] + p1[1]) / 2 + (p1[0] - p0[0]) * tekuk
    titik = []
    for i in range(9):
        t = i / 8
        titik.append((
            (1 - t) ** 2 * p0[0] + 2 * (1 - t) * t * mx + t * t * p1[0],
            (1 - t) ** 2 * p0[1] + 2 * (1 - t) * t * my + t * t * p1[1],
        ))
    sd.line(titik, fill=(64, 52, 59, 240), width=max(1, int(tebal)), joint="curve")


def dahan(x, y, sudut, panjang, tebal, dalam):
    x2 = x + math.cos(sudut) * panjang
    y2 = y + math.sin(sudut) * panjang
    lengkung((x, y), (x2, y2), RND.uniform(-0.14, 0.14), tebal)
    if dalam == 0:
        bunga(x2, y2, RND.uniform(7, 11) * S)
        return
    if dalam <= 2 and RND.random() < 0.75:
        bunga(x2, y2, RND.uniform(6, 10) * S)
    for _ in range(2 if dalam > 2 else RND.choice([2, 3])):
        dahan(x2, y2,
              sudut + RND.uniform(-0.42, 0.42),
              panjang * RND.uniform(0.62, 0.80),
              tebal * 0.66,
              dalam - 1)


# Cabang kanan atas menjuntai ke dalam layar.
dahan(W * 1.03, -0.03 * H, math.pi * 0.60, 0.075 * H, 13 * S, 5)
dahan(W * 0.97, 0.015 * H, math.pi * 0.82, 0.055 * H, 8 * S, 4)
# Cabang kiri bawah, memeluk sudut.
dahan(-0.03 * W, 1.02 * H, -0.50, 0.060 * H, 11 * S, 4)

# Kelopak yang jatuh.
for _ in range(26):
    x = RND.uniform(0, W)
    y = RND.uniform(0.08 * H, 0.95 * H)
    r = RND.uniform(4.5, 8.5) * S
    a = RND.uniform(0, math.pi)
    dx, dy = abs(math.cos(a) * r) + r * 0.2, abs(math.sin(a) * r * 0.55) + r * 0.2
    sd.ellipse((x - dx, y - dy, x + dx, y + dy),
               fill=(246, 197, 213, RND.randint(150, 215)))
sakura = sakura.filter(ImageFilter.GaussianBlur(0.6 * S))
img = Image.alpha_composite(img.convert("RGBA"), sakura).convert("RGB")

# ---------------------------------------------------------------- rumput

print("rumput ...")
rumput = Image.new("RGBA", (W, H), (0, 0, 0, 0))
rd = ImageDraw.Draw(rumput)
RND = random.Random(31)
for _ in range(90):
    x = RND.uniform(-0.02 * W, 0.40 * W)
    tinggi = RND.uniform(0.035, 0.085) * H
    bengkok = RND.uniform(-0.10, 0.10) * W
    tebal = RND.uniform(1.5, 3.2) * S
    rd.polygon([(x - tebal, H), (x + tebal, H),
                (x + bengkok * 0.5 + tebal * 0.4, H - tinggi * 0.55),
                (x + bengkok, H - tinggi),
                (x + bengkok * 0.5 - tebal * 0.4, H - tinggi * 0.55)],
               fill=(42, 52, 66, 235))
for _ in range(10):  # bunga liar putih kecil
    x = RND.uniform(0.02 * W, 0.34 * W)
    y = H - RND.uniform(0.02, 0.075) * H
    r = RND.uniform(6, 11) * S
    for k in range(6):
        a = k * math.tau / 6
        ex, ey = x + math.cos(a) * r, y + math.sin(a) * r
        rd.ellipse((ex - r * 0.55, ey - r * 0.55, ex + r * 0.55, ey + r * 0.55),
                   fill=(246, 247, 250, 240))
    rd.ellipse((x - r * 0.35, y - r * 0.35, x + r * 0.35, y + r * 0.35),
               fill=(240, 214, 140, 255))
img = Image.alpha_composite(img.convert("RGBA"), rumput).convert("RGB")

# ---------------------------------------------------------------- akhir

print("selesai ...")
img = img.resize((W0, H0), Image.LANCZOS)
img = img.filter(ImageFilter.GaussianBlur(0.7))
img = ImageEnhance.Color(img).enhance(0.94)

# Vignette lembut supaya teks di atasnya tetap terbaca.
vig = Image.new("L", (W0 // 4, H0 // 4), 0)
vd = ImageDraw.Draw(vig)
vd.ellipse((-W0 // 12, -H0 // 10, W0 // 4 + W0 // 12, H0 // 4 + H0 // 10), fill=255)
vig = vig.resize((W0, H0), Image.BILINEAR).filter(ImageFilter.GaussianBlur(60))
img = Image.composite(img, Image.new("RGB", img.size, (12, 16, 26)),
                      vig.point(lambda v: 255 - int((255 - v) * 0.30)))
img = ImageEnhance.Brightness(img).enhance(1.04)

TUJUAN.parent.mkdir(parents=True, exist_ok=True)
img.save(TUJUAN, "WEBP", quality=84, method=6)
print(f"{TUJUAN.name}: {TUJUAN.stat().st_size // 1024} KB")