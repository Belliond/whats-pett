package com.whatspett.ui.main

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/**
 * Tab: CHAT(0), KONTAK(1), SALURAN(2), STATUS(3), PANGGL(4).
 * `sasaranBack` murni: menentukan apa yang harus ditutup/dituju Back.
 */
class SasaranBackTest {

    @Test
    fun dariKontak_kembaliKeDaftarChat() {
        assertEquals(Back.CHAT, sasaranBack(1, modeCari = false, modeBintang = false, layarSetelan = false))
        assertEquals(Back.CHAT, sasaranBack(2, modeCari = false, modeBintang = false, layarSetelan = false))
        assertEquals(Back.CHAT, sasaranBack(3, modeCari = false, modeBintang = false, layarSetelan = false))
    }

    @Test
    fun diDaftarChat_tidakMenahanBack() {
        assertNull(sasaranBack(0, modeCari = false, modeBintang = false, layarSetelan = false))
    }

    @Test
    fun lapisanAtasDitutupDulu() {
        assertEquals(Back.CARI, sasaranBack(1, modeCari = true, modeBintang = false, layarSetelan = false))
        assertEquals(Back.BINTANG, sasaranBack(0, modeCari = false, modeBintang = true, layarSetelan = false))
        assertEquals(Back.SETELAN, sasaranBack(0, modeCari = false, modeBintang = false, layarSetelan = true))
    }

    @Test
    fun bintangMenangAtasCari() {
        assertEquals(Back.BINTANG, sasaranBack(0, modeCari = true, modeBintang = true, layarSetelan = false))
    }

    @Test
    fun pencarianDiTabLain_tutupPencarianDulu() {
        assertEquals(Back.CARI, sasaranBack(3, modeCari = true, modeBintang = false, layarSetelan = false))
    }

    @Test
    fun modePilihDitutupSebelumKeluar() {
        assertEquals(
            Back.PILIH,
            sasaranBack(0, modeCari = false, modeBintang = false, layarSetelan = false, modePilih = true),
        )
    }

    @Test
    fun setelanMenangAtasModePilih() {
        assertEquals(
            Back.SETELAN,
            sasaranBack(0, modeCari = false, modeBintang = false, layarSetelan = true, modePilih = true),
        )
    }
}