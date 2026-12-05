package com.whatspett.ui.theme

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.Color

// =========================================================
//  WhatsPett — token warna (SATU sumber kebenaran).
//
//  Dua palet (gelap & terang) yang bisa ditukar pengguna lewat
//  layar "Tampilan". Token `W_*` adalah GETTER yang membaca state
//  Tampilan, jadi setiap pemakaian ikut berubah tanpa perlu
//  menyentuh ratusan titik pemanggilnya.
// =========================================================

/** Mode tema yang dipilih pengguna di layar Tampilan. */
enum class ModeTema(val label: String) { TERANG("Terang"), GELAP("Gelap"), SISTEM("Sistem") }

/** Pilihan tampilan yang berlaku untuk seluruh aplikasi. */
object Tampilan {
    var mode by mutableStateOf(ModeTema.SISTEM)

    /** Indeks ke [Aksen]. 1 = "Biru Lembut" (bawaan). */
    var aksen by mutableIntStateOf(1)

    /** Ukuran teks: 0 kecil, 1 sedang, 2 besar. */
    var ukuranTeks by mutableIntStateOf(1)

    /** Latar polos (tanpa wallpaper lanskap). */
    var polos by mutableStateOf(false)

    /** Palet gelap efektif; dihitung `WhatsPettTheme` dari mode + sistem. */
    internal var gelap by mutableStateOf(true)
}

/** Pilihan warna aksen: nama, warna, dan warna teks di atasnya. */
val Aksen = listOf(
    "Biru Lembut" to (Color(0xFF9CC6F2) to Color(0xFF152238)),
    "Hijau Daun" to (Color(0xFF9BD8B0) to Color(0xFF12301E)),
    "Ungu Senja" to (Color(0xFFC3AAF2) to Color(0xFF231543)),
    "Merah Muda" to (Color(0xFFF0B4C8) to Color(0xFF3A1524)),
)

// ---------------- Gelap (rancangan "Lanskap Tenang") ----------------
private val G_Malam = Color(0xFF0A101C)
private val G_Padat = Color(0xFF141C2C)
private val G_PadatNaik = Color(0xFF1C2638)
private val G_Kaca = Color(0x14FFFFFF)
private val G_KacaNaik = Color(0x1FFFFFFF)
private val G_KacaTepi = Color(0x2EFFFFFF)
private val G_Garis = Color(0x1AFFFFFF)
private val G_Teks = Color(0xFFF3F7FD)
private val G_TeksKedua = Color(0xFFB7C3D6)
private val G_TeksRedup = Color(0xFF93A1B7)
private val G_Pil = Color(0xFFE7EFFA)
private val G_Masuk = Color(0xE02B3648)
private val G_Keluar = Color(0xF2E9F0FA)
private val G_OnMasuk = Color(0xFFF2F6FC)
private val G_OnKeluar = Color(0xFF152238)
private val G_MetaMasuk = Color(0xFFA9B7CC)
private val G_MetaKeluar = Color(0xFF6E7F97)

// ---------------- Terang (kaca putih di atas dasbor biru pucat) ----------------
private val T_Malam = Color(0xFFE4EAF4)
private val T_Padat = Color(0xFFF3F6FB)
private val T_PadatNaik = Color(0xFFFFFFFF)
private val T_Kaca = Color(0xB3FFFFFF)
private val T_KacaNaik = Color(0xE6FFFFFF)
private val T_KacaTepi = Color(0x1F0A1A33)
private val T_Garis = Color(0x140A1A33)
private val T_Teks = Color(0xFF101A2B)
private val T_TeksKedua = Color(0xFF46566E)
private val T_TeksRedup = Color(0xFF6C7C93)
private val T_Masuk = Color(0xF2FFFFFF)
private val T_Keluar = Color(0xF2D8E7FA)
private val T_OnMasuk = Color(0xFF101A2B)
private val T_OnKeluar = Color(0xFF101A2B)
private val T_MetaMasuk = Color(0xFF6C7C93)
private val T_MetaKeluar = Color(0xFF5A6B82)

// ---------------- Token publik ----------------

// Dasar
val W_Malam: Color get() = if (Tampilan.gelap) G_Malam else T_Malam
val W_Padat: Color get() = if (Tampilan.gelap) G_Padat else T_Padat
val W_PadatNaik: Color get() = if (Tampilan.gelap) G_PadatNaik else T_PadatNaik

// Kaca
val W_Kaca: Color get() = if (Tampilan.gelap) G_Kaca else T_Kaca
val W_KacaNaik: Color get() = if (Tampilan.gelap) G_KacaNaik else T_KacaNaik
val W_KacaTepi: Color get() = if (Tampilan.gelap) G_KacaTepi else T_KacaTepi
val W_Garis: Color get() = if (Tampilan.gelap) G_Garis else T_Garis

// Teks
val W_Teks: Color get() = if (Tampilan.gelap) G_Teks else T_Teks
val W_TeksKedua: Color get() = if (Tampilan.gelap) G_TeksKedua else T_TeksKedua
val W_TeksRedup: Color get() = if (Tampilan.gelap) G_TeksRedup else T_TeksRedup

// Aksen
val W_Langit: Color get() = Aksen[Tampilan.aksen].second.first
val W_LangitTua: Color get() = Aksen[Tampilan.aksen].second.second
val W_Pil: Color get() = if (Tampilan.gelap) G_Pil else W_Langit
val W_Badge: Color get() = W_Langit
val W_Bahaya = Color(0xFFF27C8A)
val W_OnLine = Color(0xFF5FD39B)

// Gelembung
val W_Masuk: Color get() = if (Tampilan.gelap) G_Masuk else T_Masuk
val W_Keluar: Color get() = if (Tampilan.gelap) G_Keluar else T_Keluar
val W_OnMasuk: Color get() = if (Tampilan.gelap) G_OnMasuk else T_OnMasuk
val W_OnKeluar: Color get() = if (Tampilan.gelap) G_OnKeluar else T_OnKeluar
val W_MetaMasuk: Color get() = if (Tampilan.gelap) G_MetaMasuk else T_MetaMasuk
val W_MetaKeluar: Color get() = if (Tampilan.gelap) G_MetaKeluar else T_MetaKeluar
val W_Centang: Color get() = W_Langit

/** Hijau "sedang online". */
val OnLine: Color get() = W_OnLine
