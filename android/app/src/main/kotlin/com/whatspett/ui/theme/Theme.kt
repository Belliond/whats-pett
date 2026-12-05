package com.whatspett.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.Density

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

// Nilai cadangan kalau ada composable di luar WhatsPettTheme.
val LocalGelembung = staticCompositionLocalOf {
    WarnaGelembung(
        masuk = W_Masuk,
        keluar = W_Keluar,
        onMasuk = W_OnMasuk,
        onKeluar = W_OnKeluar,
        metaMasuk = W_MetaMasuk,
        metaKeluar = W_MetaKeluar,
        centang = W_Centang,
    )
}

/**
 * Skema Material3 di atas token W_*: bentuknya sama untuk gelap dan
 * terang, yang membedakan hanya palet yang sedang aktif. Permukaan
 * "container" sengaja solid supaya menu dan sheet tetap terbaca.
 */
private fun skemaTerpilih(): ColorScheme {
    val dasar = if (Tampilan.gelap) darkColorScheme() else lightColorScheme()
    return dasar.copy(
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
        scrim = if (Tampilan.gelap) Color(0xD9060B14) else Color(0x99060B14),
    )
}

@Composable
fun WhatsPettTheme(content: @Composable () -> Unit) {
    // Palet efektif: mode pilihan pengguna, "Sistem" mengikuti HP.
    Tampilan.gelap = when (Tampilan.mode) {
        ModeTema.TERANG -> false
        ModeTema.GELAP -> true
        ModeTema.SISTEM -> isSystemInDarkTheme()
    }

    val gelembung = WarnaGelembung(
        masuk = W_Masuk,
        keluar = W_Keluar,
        onMasuk = W_OnMasuk,
        onKeluar = W_OnKeluar,
        metaMasuk = W_MetaMasuk,
        metaKeluar = W_MetaKeluar,
        centang = W_Centang,
    )

    // Ukuran teks: 0 kecil, 1 sedang, 2 besar. Hanya fontScale yang
    // diubah supaya tata letak (dp) tidak ikut bergeser.
    val skala = when (Tampilan.ukuranTeks) {
        0 -> 0.88f
        2 -> 1.16f
        else -> 1f
    }
    val kerapatan = LocalDensity.current

    CompositionLocalProvider(
        LocalGelembung provides gelembung,
        LocalDensity provides Density(kerapatan.density, kerapatan.fontScale * skala),
    ) {
        MaterialTheme(colorScheme = skemaTerpilih(), typography = Typography, content = content)
    }
}
