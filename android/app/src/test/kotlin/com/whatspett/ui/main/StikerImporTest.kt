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

    @Test
    fun hanyaWebpYangDiimpor() {
        val dir = File.createTempFile("stiker", "").apply { delete(); mkdirs() }
        try {
            val data = zip(
                "manifest.json" to "{}".toByteArray(),
                "a.webp" to byteArrayOf(1, 2, 3),
                "folder/b.webp" to byteArrayOf(4, 5),
                "c.txt" to "x".toByteArray(),
            )
            val n = imporWastickers(ByteArrayInputStream(data), dir)
            assertEquals(2, n)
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
        val induk = File.createTempFile("stiker", "").apply { delete(); mkdirs() }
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
}