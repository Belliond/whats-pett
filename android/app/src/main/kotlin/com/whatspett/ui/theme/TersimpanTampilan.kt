package com.whatspett.ui.theme

import android.content.Context

/**
 * Pilihan Tampilan disimpan di SharedPreferences supaya bertahan
 * setelah aplikasi ditutup. Dipanggil sekali saat mulai (muat) dan
 * setiap pengguna mengubah sesuatu di layar Tampilan (simpan).
 */
object TersimpanTampilan {
    private const val NAMA = "tampilan"

    private fun pref(ctx: Context) = ctx.getSharedPreferences(NAMA, Context.MODE_PRIVATE)

    fun muat(ctx: Context) {
        val p = pref(ctx)
        // v1: rancangan memakai tema TERANG. Pemasangan lama belum
        // pernah memilih tema (dulu bawaannya "Sistem"), jadi
        // diarahkan sekali ke Terang; sesudah ini pilihan pengguna
        // dihormati apa adanya.
        if (p.getInt("v", 0) < 1) {
            Tampilan.mode = ModeTema.TERANG
            Tampilan.aksen = 0
            Tampilan.ukuranTeks = p.getInt("ukuran", 1).coerceIn(0, 2)
            Tampilan.polos = p.getBoolean("polos", false)
            simpan(ctx)
            return
        }
        Tampilan.mode = ModeTema.entries.getOrElse(p.getInt("mode", ModeTema.TERANG.ordinal)) { ModeTema.TERANG }
        Tampilan.aksen = p.getInt("aksen", 0).coerceIn(Aksen.indices)
        Tampilan.ukuranTeks = p.getInt("ukuran", 1).coerceIn(0, 2)
        Tampilan.polos = p.getBoolean("polos", false)
    }

    fun simpan(ctx: Context) {
        pref(ctx).edit()
            .putInt("v", 1)
            .putInt("mode", Tampilan.mode.ordinal)
            .putInt("aksen", Tampilan.aksen)
            .putInt("ukuran", Tampilan.ukuranTeks)
            .putBoolean("polos", Tampilan.polos)
            .apply()
    }
}
