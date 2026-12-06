package com.whatspett.ui.main

import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * Judul chat untuk percakapan yang tersimpan sebagai LID: JID-nya tidak
 * memuat nomor telepon, jadi nomornya harus datang dari Go (pasangan
 * LID ke nomor). Tanpa itu judulnya deretan digit LID.
 */
class JudulChatTest {

    @Test
    fun lidTanpaNamaMemakaiNomor() {
        assertEquals(
            "+62 812-0000-0009",
            judulChat("100000000000001@lid", "", "6281200000009"),
        )
    }

    @Test
    fun namaKontakMenangAtasNomor() {
        assertEquals("Budi", judulChat("100000000000001@lid", "Budi", "6281200000009"))
    }

    @Test
    fun tanpaNomorTetapJatuhKeJid() {
        assertEquals("100000000000001", judulChat("100000000000001@lid", ""))
    }
}