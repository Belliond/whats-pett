package com.whatspett.ui.main

import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.io.File
import java.util.zip.ZipEntry
import java.util.zip.ZipOutputStream
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class StikerImporTest {

    private fun zip(vararg isi: Pair<String, ByteArray>): ByteArray {
        val bos = ByteArrayOutputStream()
        ZipOutputStream(bos).use { z ->
            isi.forEach { (nama, data) ->
                z.putNextEntry(ZipEntry(nama))
                z.write(data)
                z.closeEntry()
            }
        }
        return bos.toByteArray()
    }

    private fun dirUji(): File = File.createTempFile("stiker", "").apply { delete(); mkdirs() }

    @Test
    fun hanyaWebpYangDiimpor() {
        val dir = dirUji()
        try {
            val data = zip(
                "manifest.json" to "{}".toByteArray(),
                "a.webp" to byteArrayOf(1, 2, 3),
                "folder/b.webp" to byteArrayOf(4, 5),
                "c.txt" to "x".toByteArray(),
            )
            val hasil = imporWastickers(ByteArrayInputStream(data), dir)
            assertEquals(2, hasil.jumlah)
            assertTrue(File(dir, "a.webp").exists())
            assertTrue(File(dir, "b.webp").exists())
            assertTrue(!File(dir, "c.txt").exists())
            assertTrue(!File(dir, "manifest.json").exists())
        } finally {
            dir.deleteRecursively()
        }
    }

    @Test
    fun zipSlipTidakMenulisDiLuarTujuan() {
        val induk = dirUji()
        val dir = File(induk, "tujuan").apply { mkdirs() }
        try {
            val data = zip("../keluar.webp" to byteArrayOf(9))
            imporWastickers(ByteArrayInputStream(data), dir)
            assertTrue(!File(induk, "keluar.webp").exists())
            assertTrue(File(dir, "keluar.webp").exists())
        } finally {
            induk.deleteRecursively()
        }
    }

    @Test
    fun manifestDibacaNamaDanPenulis() {
        val dir = dirUji()
        try {
            val data = zip(
                "manifest.json" to
                    """{"name":"Paket Uji","publisher":"Budi","stickers":[]}""".toByteArray(),
                "a.webp" to byteArrayOf(1),
            )
            val hasil = imporWastickers(ByteArrayInputStream(data), dir)
            assertEquals("Paket Uji", hasil.nama)
            assertEquals("Budi", hasil.penulis)
            assertEquals(1, hasil.jumlah)
        } finally {
            dir.deleteRecursively()
        }
    }

    @Test
    fun manifestTanpaPenulis() {
        assertEquals("X" to "", uraiManifest("""{"name":"X"}"""))
    }

    @Test
    fun manifestBukanJsonTidakGagal() {
        assertEquals("" to "", uraiManifest("{bukan json sama sekali"))
        assertEquals("" to "", uraiManifest(""))
    }

    /** Nilai tidak boleh berhenti di tanda kutip yang di-escape. */
    @Test
    fun tandaKutipDiDalamNama() {
        assertEquals("A \"B\" C" to "", uraiManifest("""{"name":"A \"B\" C"}"""))
    }

    /** Kunci lain yang berakhiran sama tidak boleh tertukar. */
    @Test
    fun kunciMiripTidakTertukar() {
        assertEquals("" to "Pen", uraiManifest("""{"stickerPackName":"Pak","publisher":"Pen"}"""))
    }
}
