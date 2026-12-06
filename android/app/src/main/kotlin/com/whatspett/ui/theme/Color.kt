package com.whatspett.ui.theme

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.Color

// =========================================================
//  WhatsPett — token warna (SATU sumber kebenaran).
//
//  Rancangan (design/whatspett_screen_*.png) memakai TEMA
//  TERANG: kaca putih tembus pandang di atas lanskap Fuji
//  yang tetap terlihat (hanya dikabutkan biru navy tipis),
//  teks putih untuk judul/pil di atas lanskap, teks navy di
//  dalam kartu kaca, aksen biru periwinkle. Tema "Gelap"
//  adalah versi gelap dari tampilan yang sama.
//
//  Token `W_*` adalah GETTER yang membaca state Tampilan, jadi
//  setiap pemakaian ikut berubah tanpa menyentuh ratusan titik
//  pemanggilnya.
// =========================================================

/** Mode tema yang dipilih pengguna di layar Tampilan. */
enum class ModeTema(val label: String) { TERANG("Terang"), GELAP("Gelap"), SISTEM("Sistem") }

/** Pilihan tampilan yang berlaku untuk seluruh aplikasi. */
object Tampilan {
    // Bawaan "Terang": itu yang tampak di seluruh gambar rancangan.
    var mode by mutableStateOf(ModeTema.TERANG)

    /** Indeks ke [Aksen]. 0 = "Biru Lembut" (bawaan rancangan). */
    var aksen by mutableIntStateOf(0)

    /** Ukuran teks: 0 kecil, 1 sedang, 2 besar. */
    var ukuranTeks by mutableIntStateOf(1)

    /** Latar polos (tanpa wallpaper lanskap). */
    var polos by mutableStateOf(false)

    /** Palet gelap efektif; dihitung `WhatsPettTheme` dari mode + sistem. */
    internal var gelap by mutableStateOf(false)
}

/** Satu warna aksen: nama + warna (dan warna teks di atasnya) per tema. */
class AksenPilihan(
    val nama: String,
    val terang: Color,
    val onTerang: Color,
    val gelap: Color,
    val onGelap: Color,
)

val Aksen = listOf(
    AksenPilihan("Biru Lembut", Color(0xFF4C6FD0), Color(0xFFFFFFFF), Color(0xFF9CC6F2), Color(0xFF152238)),
    AksenPilihan("Hijau Lembut", Color(0xFF4FA97A), Color(0xFFFFFFFF), Color(0xFF9BD8B0), Color(0xFF12301E)),
    AksenPilihan("Ungu Lembut", Color(0xFF8A6BD1), Color(0xFFFFFFFF), Color(0xFFC3AAF2), Color(0xFF231543)),
    AksenPilihan("Mawar", Color(0xFFD2698E), Color(0xFFFFFFFF), Color(0xFFF0B4C8), Color(0xFF3A1524)),
)

// ---------------- Terang (rancangan: kaca putih di atas lanskap) --------
private val T_Malam = Color(0xFFDCE5F4)      // dasar di balik wallpaper
private val T_Padat = Color(0xFFF1F5FC)      // permukaan solid (halaman penuh)
private val T_PadatNaik = Color(0xFFFFFFFF)
private val T_Kaca = Color(0xCCFFFFFF)       // kartu kaca 80%
private val T_KacaNaik = Color(0xE6FFFFFF)   // kartu kaca 90%
// Kaca tipis untuk baris & kartu daftar (chat, berbintang, setelan).
// Rancangan terukur putih ≈0,44 di atas lanskap (kartu tampak
// periwinkle #BBC5DF, bukan putih susu #E5E8F0); 80% membuat seluruh
// daftar terlihat abu-abu pucat, bukan kaca.
private val T_KacaTipis = Color(0x78FFFFFF)
// Pil aktif (tab & penyaring) di rancangan berwarna biru pucat
// #D3E5F9, bukan putih murni.
private val T_PilAktif = Color(0xF0DCEAFC)
private val T_KacaTepi = Color(0x99FFFFFF)   // garis tepi kaca
private val T_Garis = Color(0x18354A78)
private val T_Teks = Color(0xFF1B2440)
private val T_TeksKedua = Color(0xFF5C6884)
private val T_TeksRedup = Color(0xFF8B95AC)
private val T_Pil = Color(0xE8FFFFFF)
private val T_Masuk = Color(0xD9FFFFFF)      // gelembung masuk: kaca terang
private val T_Keluar = Color(0xE8E4EDFE)     // gelembung keluar: biru pucat
private val T_OnMasuk = Color(0xFF2B3350)
private val T_OnKeluar = Color(0xFF2B3350)
private val T_MetaMasuk = Color(0xFF7B86A0)
private val T_MetaKeluar = Color(0xFF6E7994)

// ---------------- Gelap (versi malam dari rancangan) ----------------
private val G_Malam = Color(0xFF0A101C)
private val G_Padat = Color(0xFF141C2C)
private val G_PadatNaik = Color(0xFF1C2638)
private val G_Kaca = Color(0x2EFFFFFF)
private val G_KacaNaik = Color(0x3DFFFFFF)
private val G_KacaTipis = Color(0x2EFFFFFF)
private val G_PilAktif = Color(0x33FFFFFF)
private val G_KacaTepi = Color(0x33FFFFFF)
private val G_Garis = Color(0x1AFFFFFF)
private val G_Teks = Color(0xFFF3F7FD)
private val G_TeksKedua = Color(0xFFB7C3D6)
private val G_TeksRedup = Color(0xFF93A1B7)
private val G_Pil = Color(0x33FFFFFF)
private val G_Masuk = Color(0xE02B3648)
private val G_Keluar = Color(0xF2E9F0FA)
private val G_OnMasuk = Color(0xFFF2F6FC)
private val G_OnKeluar = Color(0xFF152238)
private val G_MetaMasuk = Color(0xFFA9B7CC)
private val G_MetaKeluar = Color(0xFF6E7F97)

// ---------------- Token publik ----------------

// Dasar
val W_Malam: Color get() = if (Tampilan.gelap) G_Malam else T_Malam
val W_Padat: Color get() = if (Tampilan.gelap) G_Padat else T_Padat
val W_PadatNaik: Color get() = if (Tampilan.gelap) G_PadatNaik else T_PadatNaik

// Kaca
val W_Kaca: Color get() = if (Tampilan.gelap) G_Kaca else T_Kaca
val W_KacaNaik: Color get() = if (Tampilan.gelap) G_KacaNaik else T_KacaNaik
val W_KacaTipis: Color get() = if (Tampilan.gelap) G_KacaTipis else T_KacaTipis
val W_PilAktif: Color get() = if (Tampilan.gelap) G_PilAktif else T_PilAktif
val W_KacaTepi: Color get() = if (Tampilan.gelap) G_KacaTepi else T_KacaTepi
val W_Garis: Color get() = if (Tampilan.gelap) G_Garis else T_Garis

// Teks
val W_Teks: Color get() = if (Tampilan.gelap) G_Teks else T_Teks
val W_TeksKedua: Color get() = if (Tampilan.gelap) G_TeksKedua else T_TeksKedua
val W_TeksRedup: Color get() = if (Tampilan.gelap) G_TeksRedup else T_TeksRedup

/**
 * Teks/ikon yang digambar LANGSUNG di atas wallpaper (judul beranda,
 * pil tab, baris penyaring) — bukan di dalam kartu kaca. Rancangan
 * memakai PUTIH di sini; memakai [W_Teks] (navy) membuatnya tenggelam
 * di lanskap yang kini tidak lagi diputihkan.
 */
val W_OnLatar: Color get() = if (Tampilan.gelap) G_Teks else Color(0xFFFFFFFF)
val W_OnLatarRedup: Color get() = if (Tampilan.gelap) G_TeksKedua else Color(0xE0FFFFFF)

// Aksen
val W_Langit: Color get() = Aksen[Tampilan.aksen].let { if (Tampilan.gelap) it.gelap else it.terang }
val W_LangitTua: Color get() = Aksen[Tampilan.aksen].let { if (Tampilan.gelap) it.onGelap else it.onTerang }
val W_Pil: Color get() = if (Tampilan.gelap) G_Pil else T_Pil
val W_Badge: Color get() = W_Langit
val W_Bahaya: Color get() = if (Tampilan.gelap) Color(0xFFF27C8A) else Color(0xFFC8394E)
val W_OnLine: Color get() = if (Tampilan.gelap) Color(0xFF5FD39B) else Color(0xFF1E8449)
/** Cincin status belum dilihat: hijau WhatsApp, sama di kedua tema. */
val W_StatusBaru: Color get() = Color(0xFF25D366)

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
