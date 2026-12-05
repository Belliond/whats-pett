package com.whatspett.ui.theme

import androidx.compose.material3.Typography
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp

// =========================================================
//  Skala huruf WhatsPett.
//  Aplikasi chat butuh teks kecil yang tetap terbaca:
//  ukuran badan 14,5sp dan meta 11,5sp.
// =========================================================

private val Sans = FontFamily.Default

private fun baris(bobot: FontWeight, ukuran: Double, tinggi: Double) =
    TextStyle(fontFamily = Sans, fontWeight = bobot, fontSize = ukuran.sp, lineHeight = tinggi.sp)

val Typography = Typography(
    headlineSmall = baris(FontWeight.SemiBold, 24.0, 30.0),
    titleLarge = baris(FontWeight.SemiBold, 20.0, 26.0),
    titleMedium = baris(FontWeight.SemiBold, 16.0, 22.0),
    bodyLarge = baris(FontWeight.Normal, 15.5, 21.0),
    bodyMedium = baris(FontWeight.Normal, 14.5, 20.0),
    bodySmall = baris(FontWeight.Normal, 13.0, 18.0),
    labelLarge = baris(FontWeight.Medium, 14.5, 20.0),
    labelMedium = baris(FontWeight.Medium, 12.0, 16.0),
    labelSmall = baris(FontWeight.Normal, 11.5, 15.0),
)
