package com.whatspett.ui.main

import java.util.Calendar
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * `nomorHari` harus naik tepat satu setiap pergantian tanggal,
 * termasuk saat bulan berganti (bulan 28/29/30/31 hari) dan saat
 * tahun berganti. Sebelumnya rumus tahun*372 + bulan*31 + tanggal
 * membuat "Kemarin" tampil sebagai tanggal di awal bulan.
 */
class NomorHariTest {

    private fun hari(y: Int, m: Int, d: Int, jam: Int = 12): Long =
        nomorHari(Calendar.getInstance().apply {
            clear()
            set(y, m - 1, d, jam, 0, 0)
        })

    @Test
    fun naikSatuDiDalamBulan() {
        assertEquals(1L, hari(2026, 3, 2) - hari(2026, 3, 1))
        assertEquals(1L, hari(2026, 1, 31) - hari(2026, 1, 30))
    }

    @Test
    fun naikSatuMelewatiBulanPendek() {
        assertEquals(1L, hari(2026, 3, 1) - hari(2026, 2, 28))
        assertEquals(1L, hari(2024, 3, 1) - hari(2024, 2, 29)) // kabisat
        assertEquals(1L, hari(2026, 5, 1) - hari(2026, 4, 30))
        assertEquals(1L, hari(2026, 7, 1) - hari(2026, 6, 30))
    }

    @Test
    fun naikSatuMelewatiTahun() {
        assertEquals(1L, hari(2027, 1, 1) - hari(2026, 12, 31))
        assertEquals(366L, hari(2025, 1, 1) - hari(2024, 1, 1)) // 2024 kabisat
    }

    @Test
    fun tanggalSamaTidakBergantungPadaJam() {
        assertEquals(0L, hari(2026, 2, 1, jam = 0) - hari(2026, 2, 1, jam = 23))
    }
}