package com.whatspett.bridge

import android.content.Context
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

/**
 * Pesan terjadwal, disimpan lokal sebagai JSON di SharedPreferences.
 *
 * Batas jujur: pengirimannya dijalankan di dalam proses aplikasi
 * (lihat Whatspett.mulaiJadwal). Kalau prosesnya mati, jadwal yang
 * jatuh tempo baru dikirim saat proses hidup lagi.
 */
object Jadwal {

    @Serializable
    data class Pesan(val chat: String = "", val teks: String = "", val waktu: Long = 0)

    private val json = Json { ignoreUnknownKeys = true }

    fun muat(ctx: Context): List<Pesan> {
        val s = pref(ctx).getString("daftar", "").orEmpty()
        if (s.isEmpty()) return emptyList()
        return runCatching { json.decodeFromString<List<Pesan>>(s) }.getOrDefault(emptyList())
    }

    fun simpan(ctx: Context, daftar: List<Pesan>) {
        pref(ctx).edit().putString("daftar", json.encodeToString(daftar)).apply()
    }

    fun tambah(ctx: Context, p: Pesan) = simpan(ctx, muat(ctx) + p)

    fun hapus(ctx: Context, chat: String, waktu: Long) =
        simpan(ctx, muat(ctx).filterNot { it.chat == chat && it.waktu == waktu })

    private fun pref(ctx: Context) = ctx.getSharedPreferences("jadwal", Context.MODE_PRIVATE)
}
