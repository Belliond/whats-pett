package com.whatspett.ui.main

import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextDecoration
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FormatTeksTest {

    @Test
    fun teks_biasa_tidak_berubah() {
        val a = formatWhatsApp("halo dunia")
        assertEquals("halo dunia", a.text)
        assertTrue(a.spanStyles.isEmpty())
    }

    @Test
    fun tebal_dan_miring() {
        val tebal = formatWhatsApp("*tebal*")
        assertEquals("tebal", tebal.text)
        assertEquals(FontWeight.Bold, tebal.spanStyles.single().item.fontWeight)

        val miring = formatWhatsApp("_miring_")
        assertEquals("miring", miring.text)
        assertEquals(FontStyle.Italic, miring.spanStyles.single().item.fontStyle)
    }

    @Test
    fun coret_dan_kode() {
        val coret = formatWhatsApp("~coret~")
        assertEquals("coret", coret.text)
        assertEquals(TextDecoration.LineThrough, coret.spanStyles.single().item.textDecoration)

        val kode = formatWhatsApp("`kode`")
        assertEquals("kode", kode.text)
        assertEquals(FontFamily.Monospace, kode.spanStyles.single().item.fontFamily)
    }

    @Test
    fun blok_kode() {
        val a = formatWhatsApp("```baris satu\nbaris dua```")
        assertEquals("baris satu\nbaris dua", a.text)
        assertEquals(FontFamily.Monospace, a.spanStyles.single().item.fontFamily)
    }

    @Test
    fun penanda_tanpa_pasangan_dibiarkan() {
        val a = formatWhatsApp("*tebal tapi tak ditutup")
        assertEquals("*tebal tapi tak ditutup", a.text)
        assertTrue(a.spanStyles.isEmpty())
    }

    @Test
    fun spasi_membatalkan_gaya() {
        // Perkalian, bukan penebalan: isi ditutup spasi.
        val a = formatWhatsApp("2 * 3 * 4")
        assertEquals("2 * 3 * 4", a.text)
        assertTrue(a.spanStyles.isEmpty())
    }

    @Test
    fun gaya_bertingkat() {
        val a = formatWhatsApp("*tebal _miring_*")
        assertEquals("tebal miring", a.text)
        val gaya = a.spanStyles.map { it.item }
        assertTrue(gaya.any { it.fontWeight == FontWeight.Bold })
        assertTrue(gaya.any { it.fontStyle == FontStyle.Italic })
        // Rentang miring harus di dalam rentang tebal.
        val tebal = a.spanStyles.first { it.item.fontWeight == FontWeight.Bold }
        val miring = a.spanStyles.first { it.item.fontStyle == FontStyle.Italic }
        assertTrue(miring.start >= tebal.start && miring.end <= tebal.end)
    }

    @Test
    fun teks_bercampur() {
        val a = formatWhatsApp("halo *kamu* apa kabar")
        assertEquals("halo kamu apa kabar", a.text)
        assertFalse(a.spanStyles.isEmpty())
        val t = a.spanStyles.single()
        assertEquals("kamu", a.text.substring(t.start, t.end))
    }
}
