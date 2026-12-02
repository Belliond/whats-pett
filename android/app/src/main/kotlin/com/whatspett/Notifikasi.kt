package com.whatspett

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.RemoteInput
import com.whatspett.bridge.Whatspett

/**
 * Notifikasi pesan masuk.
 *
 * Ditampilkan hanya untuk pesan BARU (bukan riwayat, bukan pesan kita
 * sendiri) — penandanya datang dari Whatspett.onPesanBaru. Chat yang
 * sedang dibuka dan chat yang dibisukan dikecualikan di sini.
 */
object Notifikasi {

    const val KANAL_PESAN = "pesan"
    const val KUNCI_BALAS = "balasan"
    const val EKSTRA_CHAT = "buka_chat"
    const val EKSTRA_NAMA = "buka_nama"

    fun aktif(ctx: Context): Boolean =
        pref(ctx).getBoolean("aktif", true)

    fun aturAktif(ctx: Context, on: Boolean) {
        pref(ctx).edit().putBoolean("aktif", on).apply()
    }

    fun perlihatkan(ctx: Context, chat: String, judul: String, isi: String, sekaliLihat: Boolean) {
        if (!aktif(ctx)) return
        val s = Whatspett.keadaan.value
        // Baris chat dan kejadian bisa memakai bentuk JID berbeda
        // (LID vs nomor) untuk orang yang sama; bandingkan lewat
        // identitas orang, bukan teks.
        if (s.terbuka != null && Whatspett.orangSama(s.terbuka, chat)) return
        if (s.chats.firstOrNull { Whatspett.orangSama(it.jid, chat) }?.dibisukan == true) return

        val nm = ctx.getSystemService(NotificationManager::class.java) ?: return
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            nm.createNotificationChannel(
                NotificationChannel(KANAL_PESAN, "Pesan baru", NotificationManager.IMPORTANCE_HIGH),
            )
        }

        val niatBuka = PendingIntent.getActivity(
            ctx, chat.hashCode(),
            Intent(ctx, MainActivity::class.java).apply {
                putExtra(EKSTRA_CHAT, chat)
                putExtra(EKSTRA_NAMA, judul)
                addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP)
            },
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val balas = RemoteInput.Builder(KUNCI_BALAS).setLabel("Balas").build()
        val niatBalas = PendingIntent.getBroadcast(
            ctx, chat.hashCode(),
            Intent(ctx, PenerimaBalas::class.java).putExtra(EKSTRA_CHAT, chat),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val aksi = NotificationCompat.Action.Builder(R.mipmap.ic_launcher, "Balas", niatBalas)
            .addRemoteInput(balas)
            .build()

        val teks = if (sekaliLihat) "[sekali lihat]" else isi
        val n = NotificationCompat.Builder(ctx, KANAL_PESAN)
            .setSmallIcon(R.mipmap.ic_launcher)
            .setContentTitle(judul)
            .setContentText(teks)
            .setStyle(NotificationCompat.BigTextStyle().bigText(teks))
            .setAutoCancel(true)
            .setContentIntent(niatBuka)
            .addAction(aksi)
            .build()
        runCatching { nm.notify(chat.hashCode(), n) }
    }

    private fun pref(ctx: Context) = ctx.getSharedPreferences("notifikasi", Context.MODE_PRIVATE)
}

/** Menerima isi kotak balas dari notifikasi lalu mengirimnya. */
class PenerimaBalas : BroadcastReceiver() {
    override fun onReceive(ctx: Context, intent: Intent) {
        val chat = intent.getStringExtra(Notifikasi.EKSTRA_CHAT) ?: return
        val teks = RemoteInput.getResultsFromIntent(intent)
            ?.getCharSequence(Notifikasi.KUNCI_BALAS)?.toString()?.trim().orEmpty()
        if (teks.isEmpty()) return
        Whatspett.balasCepat(chat, teks)
        ctx.getSystemService(NotificationManager::class.java)?.cancel(chat.hashCode())
    }
}
