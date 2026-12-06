package com.whatspett.ui.main

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import java.io.File
import java.io.InputStream
import java.util.zip.ZipInputStream

/** Isi `manifest.json` `.wastickers` yang dipakai: nama paket, penulis, jumlah stiker. */
internal data class HasilImpor(
    val nama: String = "",
    val penulis: String = "",
    val jumlah: Int = 0,
)

/**
 * Membaca `name` dan `publisher` dari `manifest.json`.
 *
 * Hanya dua kolom teks yang dibutuhkan, jadi tidak ada parser JSON
 * penuh — `org.json` juga tidak tersedia di tes unit JVM. Pola
 * mengharuskan tanda kutip tepat sebelum nama kunci, sehingga
 * `"stickerPackName"` tidak tertukar dengan `"name"`.
 */
internal fun uraiManifest(teks: String): Pair<String, String> {
    fun nilai(kunci: String): String {
        val m = Regex("\"$kunci\"\\s*:\\s*\"((?:[^\"\\\\]|\\\\.)*)\"").find(teks)
            ?: return ""
        return m.groupValues[1].replace("\\\"", "\"").replace("\\\\", "\\").trim()
    }
    return nilai("name") to nilai("publisher")
}

/**
 * Impor paket stiker `.wastickers` (ZIP berisi `manifest.json` dan
 * berkas `*.webp`) ke folder [tujuan].
 *
 * Hanya `*.webp` yang ditulis. Nama diambil dari bagian akhir entri
 * ZIP saja, sehingga entri seperti `../../x.webp` tidak bisa menulis
 * di luar [tujuan] (zip slip).
 */
internal fun imporWastickers(zip: InputStream, tujuan: File): HasilImpor {
    tujuan.mkdirs()
    var jumlah = 0
    var namaPaket = ""
    var penulisPaket = ""
    ZipInputStream(zip).use { z ->
        while (true) {
            val e = z.nextEntry ?: break
            if (e.isDirectory) continue
            val nama = e.name.substringAfterLast('/').substringAfterLast('\\')
            if (nama.contains("..") || nama.isEmpty()) continue
            if (nama.equals("manifest.json", ignoreCase = true)) {
                val (n, p) = uraiManifest(z.readBytes().toString(Charsets.UTF_8))
                namaPaket = n
                penulisPaket = p
                continue
            }
            if (!nama.endsWith(".webp", ignoreCase = true)) continue
            val f = File(tujuan, nama)
            f.outputStream().use { out -> z.copyTo(out) }
            if (f.length() > 0) jumlah++ else f.delete()
        }
    }
    return HasilImpor(namaPaket, penulisPaket, jumlah)
}

/**
 * Membuat satu stiker dari gambar biasa: potong persegi di tengah,
 * skala ke [ukuran]×[ukuran], lalu simpan sebagai WebP.
 *
 * @return `true` bila berkas berhasil ditulis dan tidak kosong.
 */
internal fun buatStikerWebp(src: InputStream, berkas: File, ukuran: Int = 512): Boolean {
    val asli = BitmapFactory.decodeStream(src) ?: return false
    val sisi = minOf(asli.width, asli.height)
    val x = (asli.width - sisi) / 2
    val y = (asli.height - sisi) / 2
    val potong = Bitmap.createBitmap(asli, x, y, sisi, sisi)
    val kecil = if (sisi == ukuran) potong else Bitmap.createScaledBitmap(potong, ukuran, ukuran, true)
    berkas.outputStream().use { out ->
        // WEBP (bukan WEBP_LOSSY) supaya tetap jalan di minSdk 24.
        kecil.compress(Bitmap.CompressFormat.WEBP, 90, out)
    }
    return berkas.length() > 0
}
