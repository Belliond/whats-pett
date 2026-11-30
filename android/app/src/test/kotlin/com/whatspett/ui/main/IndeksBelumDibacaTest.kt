package com.whatspett.ui.main

import com.whatspett.bridge.Pesan
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class IndeksBelumDibacaTest {

    private fun masuk(id: String) = Baris.Isi(Pesan(id = id, dariSaya = false), nama = true)
    private fun keluar(id: String) = Baris.Isi(Pesan(id = id, dariSaya = true), nama = false)

    @Test
    fun tanpaBelumDibaca_mengembalikanNull() {
        val baris = listOf<Baris>(Baris.Hari("Hari ini"), masuk("a"), keluar("b"))
        assertNull(indeksBelumDibaca(baris, 0))
        assertNull(indeksBelumDibaca(baris, -1))
    }

    @Test
    fun pembatasDiAtasPesanMasukPertamaYangBelumDibaca() {
        // a,b,c masuk; d keluar; e,f masuk. Dua terakhir = e,f.
        val baris = listOf<Baris>(
            masuk("a"), masuk("b"), masuk("c"), keluar("d"), masuk("e"), masuk("f"),
        )
        assertEquals(4, indeksBelumDibaca(baris, 2))
    }

    @Test
    fun hariTidakDihitungDanPesanKeluarDilewati() {
        val baris = listOf<Baris>(
            Baris.Hari("Kemarin"), masuk("a"), Baris.Hari("Hari ini"), keluar("b"), masuk("c"),
        )
        assertEquals(4, indeksBelumDibaca(baris, 1))
        assertEquals(1, indeksBelumDibaca(baris, 2))
    }

    @Test
    fun jumlahMelebihiPesanMasuk_mengembalikanNull() {
        val baris = listOf<Baris>(masuk("a"), keluar("b"))
        assertNull(indeksBelumDibaca(baris, 5))
    }
}