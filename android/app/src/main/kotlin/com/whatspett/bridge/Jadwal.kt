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
    data class Pesan(
        val chat: String = "",
        val teks: String = "",
        val waktu: Long = 0,
        // Berapa kali sudah dicoba. Pesan yang gagal (mis. jaringan
        // putus) tetap disimpan dan diulang pada pemeriksaan berikut,
        // lalu dilepas setelah tiga percobaan supaya tidak berputar
        // selamanya.
        val percobaan: Int = 0,
        // Penanda unik. Dua pesan yang isinya persis sama (teks sama ke
        // chat sama di detik yang sama) harus tetap bisa dibedakan,
        // kalau tidak menghapus yang satu menghapus keduanya.
        val id: String = java.util.UUID.randomUUID().toString(),
    )

    private val json = Json { ignoreUnknownKeys = true }

    fun muat(ctx: Context): List<Pesan> {
        val s = pref(ctx).getString("daftar", "").orEmpty()
        if (s.isEmpty()) return emptyList()
        return runCatching { json.decodeFromString<List<Pesan>>(s) }.getOrDefault(emptyList())
    }

    fun simpan(ctx: Context, daftar: List<Pesan>) {
        pref(ctx).edit().putString("daftar", json.encodeToString(daftar)).apply()
    }

    fun tambah(ctx: Context, p: Pesan) = ubah(ctx) { it + p }

    /**
     * Mengubah daftar berdasarkan isi TERBARU di SharedPreferences,
     * bukan salinan lama. Pengiriman terjadwal berjalan beberapa
     * detik; jadwal yang ditambahkan atau dibatalkan selama itu tidak
     * boleh tertimpa daftar yang dibaca sebelum pengiriman dimulai.
     */
    fun ubah(ctx: Context, ubah: (List<Pesan>) -> List<Pesan>) {
        simpan(ctx, ubah(muat(ctx)))
    }

    fun hapus(ctx: Context, id: String) =
        ubah(ctx) { daftar -> daftar.filterNot { it.id == id } }

    private fun pref(ctx: Context) = ctx.getSharedPreferences("jadwal", Context.MODE_PRIVATE)
}
