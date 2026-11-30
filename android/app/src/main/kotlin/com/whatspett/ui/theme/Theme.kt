package com.whatspett.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

/**
 * Warna khusus gelembung chat. Material3 tidak punya peran
 * untuk ini, jadi disediakan lewat CompositionLocal.
 */
@Immutable
data class WarnaGelembung(
    val masuk: Color,
    val keluar: Color,
    val onMasuk: Color,
    val onKeluar: Color,
    val metaMasuk: Color,
    val metaKeluar: Color,
    val centang: Color,
)

private val Gelembung = WarnaGelembung(
    masuk = W_Masuk,
    keluar = W_Keluar,
    onMasuk = W_OnMasuk,
    onKeluar = W_OnKeluar,
    metaMasuk = W_MetaMasuk,
    metaKeluar = W_MetaKeluar,
    centang = W_Centang,
)

val LocalGelembung = staticCompositionLocalOf { Gelembung }

// Satu tampilan saja (kaca gelap di atas lanskap). Permukaan
// "container" sengaja solid supaya menu dan sheet tetap terbaca,
// sementara `surface` dipakai untuk panel kaca.
private val Skema = darkColorScheme(
    primary = W_Langit,
    onPrimary = W_LangitTua,
    primaryContainer = W_KacaNaik,
    onPrimaryContainer = W_Teks,
    secondary = W_Langit,
    background = W_Malam,
    onBackground = W_Teks,
    surface = W_Kaca,
    onSurface = W_Teks,
    surfaceVariant = W_KacaNaik,
    onSurfaceVariant = W_TeksKedua,
    surfaceContainerLowest = W_Malam,
    surfaceContainerLow = W_Padat,
    surfaceContainer = W_Padat,
    surfaceContainerHigh = W_PadatNaik,
    surfaceContainerHighest = W_PadatNaik,
    outline = W_KacaTepi,
    outlineVariant = W_Garis,
    error = W_Bahaya,
    onError = W_Malam,
    scrim = Color(0xD9060B14),
)

@Composable
fun WhatsPettTheme(content: @Composable () -> Unit) {
    CompositionLocalProvider(LocalGelembung provides Gelembung) {
        MaterialTheme(colorScheme = Skema, typography = Typography, content = content)
    }
}