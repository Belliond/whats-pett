package com.whatspett.ui.main

import com.whatspett.bridge.Pesan
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class KelompokBulanTest {

    private fun bulanLalu(offset: Int): Long =
        java.util.Calendar.getInstance()
            .apply { add(java.util.Calendar.MONTH, -offset) }
            .timeInMillis

    @Test
    fun memberiLabelBulanIniDanLalu_terbaruDulu() {
        val bulan = kelompokBulan(
            listOf(
                Pesan(id = "lama", waktu = bulanLalu(1)),
                Pesan(id = "kini", waktu = System.currentTimeMillis()),
            ),
        )
        assertEquals(2, bulan.size)
        assertEquals("Bulan ini", bulan[0].first)
        assertEquals("Bulan lalu", bulan[1].first)
        assertEquals("kini", bulan[0].second.single().id)
    }

    @Test
    fun kosongTetapKosong() {
        assertTrue(kelompokBulan(emptyList()).isEmpty())
    }
}
