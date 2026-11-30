package com.whatspett.ui.main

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