package com.whatspett

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import com.whatspett.bridge.Whatspett

/**
 * Menyalakan [LayananTetap] setelah HP dinyalakan ulang.
 *
 * Tanpa ini, pesan baru tidak masuk sama sekali sampai pengguna
 * membuka aplikasi: `START_STICKY` hanya menghidupkan ulang layanan
 * yang sudah pernah berjalan di sesi itu, bukan setelah reboot.
 */
class PenerimaBoot : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        val aksi = intent.action
        if (aksi != Intent.ACTION_BOOT_COMPLETED &&
            aksi != Intent.ACTION_MY_PACKAGE_REPLACED
        ) {
            return
        }
        // Sebelum pengguna pernah menautkan akun, tidak ada yang perlu
        // dijaga: jangan menyalakan layanan berjalan + notifikasinya.
        if (!tertaut(context)) return
        runCatching { LayananTetap.mulai(context) }
    }

    private fun tertaut(context: Context): Boolean = runCatching {
        java.io.File(Whatspett.dataDirAktif(context), "whatsmeow.db").exists()
    }.getOrDefault(false)
}
