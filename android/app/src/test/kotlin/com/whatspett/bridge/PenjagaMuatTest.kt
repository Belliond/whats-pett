package com.whatspett.bridge

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * Uji penjaga urutan pemuatan pesan.
 *
 * Semua uji di sini meniru bug yang benar-benar terjadi di perangkat:
 * "kadang chat kosong saat dibuka, harus keluar dulu baru ada isinya".
 *
 * Penyebabnya bukan satu hal, melainkan tiga kemungkinan yang
 * semuanya bermuara pada hasil pemuatan yang salah menimpa yang benar:
 *
 * 1. Penyegaran daftar chat yang lama menulis `pesan = []` dari
 *    cuplikan keadaan sebelum percakapan dibuka.
 * 2. Dua pemuatan berjalan bersamaan dan yang lebih lama selesai
 *    belakangan, lalu menimpa hasil yang lebih baru.
 * 3. Satu pemuatan gagal (basis data sibuk) lalu diperlakukan
 *    sebagai "percakapan kosong".
 */
class PenjagaMuatTest {

    /**
     * Skenario bug utama: permintaan lama selesai BELAKANGAN.
     *
     * Urutannya persis seperti di perangkat:
     *
     * ```
     * permintaan A dibuat (segarkan saat pesan baru masuk)
     * permintaan B dibuat (pengguna membuka percakapan)
     * B selesai -> isi percakapan tampil
     * A selesai -> harus DITOLAK, jangan kosongkan layar
     * ```
     */
    @Test
    fun hasilLamaTidakMenimpaHasilBaru() {
        val p = PenjagaMuat()

        val a = p.mulai()
        val b = p.mulai()

        // B selesai lebih dulu, isinya dipakai.
        assertTrue("hasil terbaru harus dipakai", p.bolehPakai(b))

        // A selesai belakangan: harus ditolak.
        assertFalse("hasil lama tidak boleh menimpa hasil baru", p.bolehPakai(a))
    }

    /**
     * Kalau permintaan yang lebih baru GAGAL, hasil permintaan lama
     * yang berhasil tetap boleh dipakai. Tanpa ini, satu kegagalan
     * sesaat membuat percakapan kosong selamanya.
     */
    @Test
    fun kegagalanBaruTidakMembuangHasilLama() {
        val p = PenjagaMuat()

        val a = p.mulai()
        val b = p.mulai()

        // B gagal: tidak ada hasil yang dipakai.
        // A berhasil dan belum ada hasil lain yang dipakai -> pakai.
        assertTrue("hasil yang berhasil tetap dipakai walau ada yang gagal", p.bolehPakai(a))
    }

    /** Pemuatan berurutan yang normal harus selalu diterima. */
    @Test
    fun pemuatanBerurutanSelaluDiterima() {
        val p = PenjagaMuat()

        val a = p.mulai()
        assertTrue(p.bolehPakai(a))

        val b = p.mulai()
        assertTrue("permintaan berikutnya harus diterima", p.bolehPakai(b))

        val c = p.mulai()
        assertTrue("permintaan berikutnya harus diterima", p.bolehPakai(c))
    }

    /**
     * Galat hanya dilaporkan oleh permintaan terakhir.
     *
     * Kalau galat dari permintaan yang sudah tergantikan ikut
     * ditampilkan, pengguna melihat pesan galat yang membingungkan
     * padahal isi percakapan sudah tampil normal.
     */
    @Test
    fun galatHanyaDariPermintaanTerakhir() {
        val p = PenjagaMuat()

        val a = p.mulai()
        val b = p.mulai()

        assertFalse("galat permintaan lama tidak relevan", p.galatMasihRelevan(a))
        assertTrue("galat permintaan terakhir relevan", p.galatMasihRelevan(b))
    }

    /** Dua permintaan bersamaan: yang nomornya lebih besar menang. */
    @Test
    fun nomorMenaikSetiapPermintaan() {
        val p = PenjagaMuat()

        val a = p.mulai()
        val b = p.mulai()
        val c = p.mulai()

        assertEquals(1L, a)
        assertEquals(2L, b)
        assertEquals(3L, c)
        assertEquals(3L, p.nomorTerakhir())
    }

    /**
     * Setelah hasil terbaru dipakai, hasil yang nomornya sama boleh
     * dipakai lagi (mis. pemuatan ulang yang memakai nomor baru).
     * Yang ditolak hanyalah nomor yang lebih kecil.
     */
    @Test
    fun nomorSamaMasihBolehDipakai() {
        val p = PenjagaMuat()

        val a = p.mulai()
        assertTrue(p.bolehPakai(a))
        assertTrue("nomor yang sama bukan hasil kedaluwarsa", p.bolehPakai(a))
    }

    /**
     * Skenario lengkap yang meniru bug di perangkat, dari awal
     * sampai akhir.
     */
    @Test
    fun skenarioLengkapChatKosong() {
        val p = PenjagaMuat()

        // 1. Pesan baru masuk -> segarkan() memulai pemuatan.
        val segarkanLama = p.mulai()

        // 2. Pengguna membuka chat -> pemuatan baru.
        val bukaChat = p.mulai()

        // 3. Pemuatan buka chat selesai -> isi tampil.
        assertTrue(p.bolehPakai(bukaChat))

        // 4. Penyegaran lama selesai -> TIDAK boleh mengosongkan.
        assertFalse("penyegaran lama tidak boleh mengosongkan chat", p.bolehPakai(segarkanLama))
    }
}
