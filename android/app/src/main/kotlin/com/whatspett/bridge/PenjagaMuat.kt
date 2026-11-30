package com.whatspett.bridge

import java.util.concurrent.atomic.AtomicLong

/**
 * Penjaga urutan hasil pemuatan pesan.
 *
 * Latar belakang — bug "chat kosong lalu muncul setelah keluar-masuk":
 *
 * ```
 * 1. pesan baru masuk  -> onUpdate -> segarkan() mulai memuat
 * 2. pengguna membuka chat -> buka() mengosongkan daftar pesan
 * 3. muatPesan() selesai -> isi percakapan tampil
 * 4. segarkan() yang lama selesai -> menulis daftar pesan LAMA (kosong)
 * ```
 *
 * Langkah 4 menimpa hasil langkah 3, jadi percakapan tampak kosong
 * sampai dibuka ulang. Kelas ini memastikan hasil yang lebih lama
 * tidak pernah menimpa hasil yang lebih baru.
 *
 * Dua nomor urut dipakai, dan pemisahannya penting:
 *
 * - [diminta]  — nomor permintaan terakhir yang DIBUAT. Dipakai untuk
 *   memutuskan apakah pesan galat masih layak ditampilkan.
 * - [terpakai] — nomor hasil terakhir yang BERHASIL dipakai. Dipakai
 *   untuk memutuskan apakah hasil yang datang terlambat masih boleh
 *   ditulis.
 *
 * Kalau keduanya disatukan, satu permintaan yang gagal (mis. basis
 * data sedang sibuk) akan membuat permintaan lain yang sebenarnya
 * berhasil ikut dibuang — dan percakapan tetap kosong.
 *
 * Kelas ini sengaja tidak menyentuh UI maupun jembatan Go, supaya
 * perilakunya bisa diuji tanpa perangkat Android.
 */
internal class PenjagaMuat {

    private val diminta = AtomicLong(0)
    private val terpakai = AtomicLong(0)

    /** Daftarkan permintaan baru; hasilnya menjadi nomor urut untuknya. */
    fun mulai(): Long = diminta.incrementAndGet()

    /**
     * Apakah hasil bernomor [gen] boleh ditulis ke layar?
     *
     * Hasil yang nomornya lebih kecil dari hasil yang sudah dipakai
     * berarti kedaluwarsa (ada permintaan yang lebih baru sudah
     * selesai lebih dulu) — tolak.
     */
    fun bolehPakai(gen: Long): Boolean {
        if (gen < terpakai.get()) return false
        terpakai.set(gen)
        return true
    }

    /**
     * Apakah galat dari permintaan [gen] masih layak dilaporkan?
     *
     * Hanya permintaan terakhir yang boleh memunculkan galat; galat
     * dari permintaan yang sudah tergantikan akan menyesatkan.
     */
    fun galatMasihRelevan(gen: Long): Boolean = gen == diminta.get()

    /** Nomor permintaan terakhir (untuk diagnosa/uji). */
    fun nomorTerakhir(): Long = diminta.get()

    /** Nomor hasil terakhir yang dipakai (untuk diagnosa/uji). */
    fun nomorTerpakai(): Long = terpakai.get()
}
