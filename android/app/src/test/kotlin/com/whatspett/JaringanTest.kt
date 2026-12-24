package com.whatspett

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Uji pemicu sambung ulang saat jaringan internet pulih.
 *
 * Dulu [Jaringan] hanya memperbarui tanda Wi-Fi; tidak ada pemicu
 * apa pun saat internet kembali, sehingga aplikasi tampak mati
 * sesudah jaringan putus.
 */
class JaringanTest {

    @Test
    fun internet_pulih_memicu_sambung_ulang() {
        // Validasi internet kembali pada jaringan yang sama.
        assertTrue(
            Jaringan.perluSambungUlang(
                jaringanSama = true,
                siapSebelumnya = false,
                siapSekarang = true,
            ),
        )
    }

    @Test
    fun jaringan_baru_memicu_sambung_ulang() {
        // Pindah jaringan (mis. Wi-Fi ke seluler): soket lama ikut mati.
        assertTrue(
            Jaringan.perluSambungUlang(
                jaringanSama = false,
                siapSebelumnya = true,
                siapSekarang = true,
            ),
        )
        assertTrue(
            Jaringan.perluSambungUlang(
                jaringanSama = false,
                siapSebelumnya = false,
                siapSekarang = true,
            ),
        )
    }

    @Test
    fun keadaan_awal_dan_perubahan_biasa_tidak_memicu() {
        assertFalse(
            Jaringan.perluSambungUlang(
                jaringanSama = true,
                siapSebelumnya = true,
                siapSekarang = true,
            ),
        )
        assertFalse(
            Jaringan.perluSambungUlang(
                jaringanSama = false,
                siapSebelumnya = false,
                siapSekarang = false,
            ),
        )
        assertFalse(
            Jaringan.perluSambungUlang(
                jaringanSama = true,
                siapSebelumnya = true,
                siapSekarang = false,
            ),
        )
    }
}
