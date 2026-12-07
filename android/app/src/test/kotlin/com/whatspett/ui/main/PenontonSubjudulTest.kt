package com.whatspett.ui.main

import com.whatspett.bridge.TandaTerima
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Subjudul penonton setara WhatsApp asli: satu baris waktu per penonton.
 *
 * Angka "dilihat N×" disimpan hanya untuk kasus benarnya lebih dari
 * sekali (penonton memakai WhatsPett). Server WhatsApp sendiri tidak
 * pernah mengirim laporan baca kedua untuk orang yang sama — dibuktikan
 * dari stanza mentah di /status — jadi "dilihat 1×" cuma angka tetap.
 */
class PenontonSubjudulTest {

    @Test
    fun sekaliTanpaWaktuTidakMenampilkanAngka() {
        assertEquals("", penontonSubjudul(TandaTerima(kali = 0, waktu = 0)))
        assertEquals("", penontonSubjudul(TandaTerima(kali = 1, waktu = 0)))
    }

    @Test
    fun berulangTetapDitampilkan() {
        assertEquals("dilihat 4×", penontonSubjudul(TandaTerima(kali = 4, waktu = 0)))
    }

    @Test
    fun waktuDisebutBilaAda() {
        val s = penontonSubjudul(TandaTerima(kali = 2, waktu = System.currentTimeMillis()))
        assertTrue(s, s.startsWith("Hari ini, "))
        assertTrue(s, s.endsWith(" · dilihat 2×"))
    }

    @Test
    fun sekaliDenganWaktuHanyaWaktu() {
        val s = penontonSubjudul(TandaTerima(kali = 1, waktu = System.currentTimeMillis()))
        assertTrue(s, s.startsWith("Hari ini, "))
        assertFalse(s, s.contains("×"))
    }
}
