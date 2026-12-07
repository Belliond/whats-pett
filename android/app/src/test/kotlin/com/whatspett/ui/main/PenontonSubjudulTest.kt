package com.whatspett.ui.main

import com.whatspett.bridge.TandaTerima
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Subjudul penonton HARUS selalu menyebut berapa kali orang itu melihat
 * status (permintaan pengguna: "berapa kali dilihat oleh orang yang
 * sama"). Dulu angkanya disembunyikan bila cuma sekali, jadi pengguna
 * tidak menemukannya di mana pun.
 */
class PenontonSubjudulTest {

    @Test
    fun baruSekaliTetapDitampilkan() {
        assertEquals("dilihat 1×", penontonSubjudul(TandaTerima(kali = 0, waktu = 0)))
        assertEquals("dilihat 1×", penontonSubjudul(TandaTerima(kali = 1, waktu = 0)))
    }

    @Test
    fun berulangDitampilkan() {
        assertEquals("dilihat 4×", penontonSubjudul(TandaTerima(kali = 4, waktu = 0)))
    }

    @Test
    fun waktuDisebutBilaAda() {
        val s = penontonSubjudul(TandaTerima(kali = 2, waktu = System.currentTimeMillis()))
        assertTrue(s, s.startsWith("Hari ini, "))
        assertTrue(s, s.endsWith(" · dilihat 2×"))
    }
}
