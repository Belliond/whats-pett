package com.whatspett.ui.main

import com.whatspett.bridge.Pesan
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class SaringCariTest {

    @Test
    fun semua_meloloskanApaSaja() {
        assertTrue(cocokSaring(Pesan(jenis = "teks", teks = "halo"), 0))
        assertTrue(cocokSaring(Pesan(jenis = "dokumen"), 0))
    }

    @Test
    fun media_hanyaGambarVideoStiker() {
        assertTrue(cocokSaring(Pesan(jenis = "gambar"), 1))
        assertTrue(cocokSaring(Pesan(jenis = "video"), 1))
        assertTrue(cocokSaring(Pesan(jenis = "stiker"), 1))
        assertFalse(cocokSaring(Pesan(jenis = "teks", teks = "halo"), 1))
        assertFalse(cocokSaring(Pesan(jenis = "dokumen"), 1))
    }

    @Test
    fun tautan_mendeteksiUrlDiTeks() {
        assertTrue(cocokSaring(Pesan(jenis = "teks", teks = "lihat https://contoh.test"), 2))
        assertTrue(cocokSaring(Pesan(jenis = "teks", teks = "www.contoh.test"), 2))
        assertFalse(cocokSaring(Pesan(jenis = "teks", teks = "tanpa tautan"), 2))
    }

    @Test
    fun dokumen_hanyaJenisDokumen() {
        assertTrue(cocokSaring(Pesan(jenis = "dokumen"), 3))
        assertFalse(cocokSaring(Pesan(jenis = "gambar"), 3))
    }
}