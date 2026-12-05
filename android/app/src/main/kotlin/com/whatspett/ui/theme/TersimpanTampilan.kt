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
        Tampilan.mode = ModeTema.entries.getOrElse(p.getInt("mode", ModeTema.SISTEM.ordinal)) { ModeTema.SISTEM }
        Tampilan.aksen = p.getInt("aksen", 1).coerceIn(Aksen.indices)
        Tampilan.ukuranTeks = p.getInt("ukuran", 1).coerceIn(0, 2)
        Tampilan.polos = p.getBoolean("polos", false)
    }

    fun simpan(ctx: Context) {
        pref(ctx).edit()
            .putInt("mode", Tampilan.mode.ordinal)
            .putInt("aksen", Tampilan.aksen)
            .putInt("ukuran", Tampilan.ukuranTeks)
            .putBoolean("polos", Tampilan.polos)
            .apply()
    }
}
