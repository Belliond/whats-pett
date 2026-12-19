package com.whatspett.bridge

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.KeyStore
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

/**
 * Rahasia lokal (kunci API asisten) dienkripsi AES-GCM dengan kunci
 * yang tinggal di Android Keystore. Kuncinya tidak pernah ikut
 * tersalin ke basis data, cadangan, atau berkas mana pun, sehingga
 * kunci API tidak lagi terbaca dari salinan data aplikasi.
 *
 * Kalau Keystore tidak bisa dipakai (perangkat rusak/aneh), penyimpanan
 * gagal dan pemanggil diberi tahu lewat nilai balik false - rahasianya
 * tidak pernah jatuh kembali ke bentuk polos.
 */
internal object Rahasia {

    private const val ALIAS = "whatspett.rahasia"
    private const val PREF = "rahasia"
    const val KUNCI_AI = "kunci_ai"
    const val KUNCI_GEMINI = "kunci_gemini"
    const val KUNCI_OPENROUTER = "kunci_openrouter"
    const val KUNCI_GROQ = "kunci_groq"

    private fun kunci(): SecretKey {
        val ks = KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        (ks.getKey(ALIAS, null) as? SecretKey)?.let { return it }
        val gen = KeyGenerator.getInstance(KeyProperties.KEY_ALGORITHM_AES, "AndroidKeyStore")
        gen.init(
            KeyGenParameterSpec.Builder(
                ALIAS,
                KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT,
            )
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setKeySize(256)
                .build(),
        )
        return gen.generateKey()
    }

    /** Menyimpan [nilai]; false berarti tidak tersimpan (jangan diklaim aman). */
    fun simpan(ctx: Context, nama: String, nilai: String): Boolean {
        val pref = ctx.getSharedPreferences(PREF, Context.MODE_PRIVATE)
        if (nilai.isEmpty()) {
            pref.edit().remove(nama).apply()
            return true
        }
        return runCatching {
            val c = Cipher.getInstance("AES/GCM/NoPadding")
            c.init(Cipher.ENCRYPT_MODE, kunci())
            val isi = c.doFinal(nilai.toByteArray(Charsets.UTF_8))
            val gabung = c.iv + isi
            pref.edit()
                .putString(nama, Base64.encodeToString(gabung, Base64.NO_WRAP))
                .commit()
        }.getOrElse {
            pref.edit().remove(nama).apply()
            false
        }
    }

    /** Membaca rahasia; string kosong kalau belum ada atau tidak bisa dibuka. */
    fun baca(ctx: Context, nama: String): String {
        val b64 = ctx.getSharedPreferences(PREF, Context.MODE_PRIVATE)
            .getString(nama, null) ?: return ""
        return runCatching {
            val gabung = Base64.decode(b64, Base64.NO_WRAP)
            if (gabung.size <= 12) return@runCatching ""
            val c = Cipher.getInstance("AES/GCM/NoPadding")
            c.init(Cipher.DECRYPT_MODE, kunci(), GCMParameterSpec(128, gabung, 0, 12))
            String(c.doFinal(gabung, 12, gabung.size - 12), Charsets.UTF_8)
        }.getOrElse {
            // Kunci Keystore berubah/hilang: buang salinan yang tidak
            // bisa dibuka supaya tidak dicoba berulang tiap start.
            ctx.getSharedPreferences(PREF, Context.MODE_PRIVATE).edit().remove(nama).apply()
            ""
        }
    }
}
