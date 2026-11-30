package com.whatspett.ui.main

import android.graphics.Bitmap
import android.graphics.BitmapFactory
import java.io.File
import java.io.InputStream
import java.util.zip.ZipInputStream

/**
 * Impor paket stiker `.wastickers` (ZIP berisi `manifest.json` dan
 * berkas `*.webp`) ke folder stiker.
 *
 * Hanya `*.webp` yang diambil. Nama diambil dari bagian akhir entri
 * ZIP saja, sehingga entri seperti `../../x.webp` tidak bisa menulis
 * di luar [tujuan] (zip slip).
 *
 * @return jumlah stiker yang benar-benar ditulis.
 */
internal fun imporWastickers(zip: InputStream, tujuan: File): Int {
    tujuan.mkdirs()
    var jumlah = 0
    ZipInputStream(zip).use { z ->
        while (true) {
            val e = z.nextEntry ?: break
            if (e.isDirectory) continue
            val nama = e.name.substringAfterLast('/').substringAfterLast('\\')
            if (!nama.endsWith(".webp", ignoreCase = true)) continue
            if (nama.contains("..") || nama.isEmpty()) continue
            val f = File(tujuan, nama)
            f.outputStream().use { out -> z.copyTo(out) }
            if (f.length() > 0) jumlah++ else f.delete()
        }
    }
    return jumlah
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