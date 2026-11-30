package com.whatspett.ui.theme

import androidx.compose.ui.graphics.Color

// =========================================================
//  WhatsPett — token warna (SATU sumber kebenaran).
//
//  Arah desain (dari konsep "Lanskap Tenang"): panel kaca
//  di atas lanskap senja, biru-lavender, aksen langit.
//  Ubah nilai di berkas ini untuk mengganti tema seluruh app.
// =========================================================

// ---------------- Dasar ----------------
val W_Malam = Color(0xFF0A101C)      // dasar di balik wallpaper
val W_Padat = Color(0xFF141C2C)      // permukaan solid (menu, sheet)
val W_PadatNaik = Color(0xFF1C2638)

// ---------------- Kaca ----------------
val W_Kaca = Color(0x14FFFFFF)       // panel 8%
val W_KacaNaik = Color(0x1FFFFFFF)   // panel 12%
val W_KacaTepi = Color(0x2EFFFFFF)   // garis tepi panel 18%
val W_Garis = Color(0x1AFFFFFF)

// ---------------- Teks ----------------
val W_Teks = Color(0xFFF3F7FD)
val W_TeksKedua = Color(0xFFB7C3D6)
val W_TeksRedup = Color(0xFF93A1B7)

// ---------------- Aksen ----------------
val W_Langit = Color(0xFF9CC6F2)     // biru langit lembut
val W_LangitTua = Color(0xFF152238)  // teks di atas pil terang
val W_Pil = Color(0xFFE7EFFA)        // pil terpilih
val W_Badge = Color(0xFF5C8FD6)
val W_Bahaya = Color(0xFFF27C8A)
val W_OnLine = Color(0xFF5FD39B)

// ---------------- Gelembung ----------------
val W_Masuk = Color(0xE02B3648)      // masuk: kaca gelap
val W_Keluar = Color(0xF2E9F0FA)     // keluar: kaca terang
val W_OnMasuk = Color(0xFFF2F6FC)
val W_OnKeluar = Color(0xFF152238)
val W_MetaMasuk = Color(0xFFA9B7CC)
val W_MetaKeluar = Color(0xFF6E7F97)
val W_Centang = Color(0xFF4E86D8)

/** Hijau "sedang online". */
val OnLine = W_OnLine