package com.whatspett

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.Person
import androidx.core.app.RemoteInput
import com.whatspett.bridge.Whatspett
import java.util.Collections
import java.util.concurrent.ConcurrentHashMap

/**
 * Notifikasi pesan masuk.
 *
 * Ditampilkan hanya untuk pesan BARU (bukan riwayat, bukan pesan kita
 * sendiri) — penandanya datang dari Whatspett.onPesanBaru. Chat yang
 * sedang dibuka dan chat yang dibisukan dikecualikan di sini.
 *
 * Gaya [NotificationCompat.MessagingStyle] dipakai supaya beberapa pesan
 * beruntun dalam satu chat tampil sebagai percakapan (bukan hanya pesan
 * terakhir), seperti WhatsApp. Riwayatnya disimpan di memori proses;
 * kalau aplikasi dimatikan, notifikasi lama ikut hilang — sama seperti
 * notifikasi Android pada umumnya.
 */
object Notifikasi {

    const val KANAL_PESAN = "pesan"
    const val KUNCI_BALAS = "balasan"
    const val EKSTRA_CHAT = "buka_chat"
    const val EKSTRA_NAMA = "buka_nama"
    const val EKSTRA_TANDAI = "tandai_dibaca"

    // Bukan 1: LayananTetap memakai startForeground(1, ...); kalau
    // ringkasan memakai id yang sama, ia menimpa notifikasi layanan
    // dan cancel() bisa menghapusnya dari layanan latar.
    private const val RINGKASAN_ID = 40_001
    private const val MAKS_PESAN = 8

    /** Satu baris percakapan di notifikasi, lengkap dengan waktunya. */
    private data class BarisRiwayat(
        val nama: String,
        val isi: String,
        val waktu: Long,
    )

    /** Riwayat pesan per chat untuk MessagingStyle (maks [MAKS_PESAN]). */
    private data class Riwayat(
        val judul: String,
        val pesan: MutableList<BarisRiwayat> = mutableListOf(),
    )

    private val riwayat = ConcurrentHashMap<String, Riwayat>()

    // Chat yang notifikasinya pernah dipasang. Dipakai untuk
    // membersihkan notifikasi anak yang tidak lagi punya entri
    // riwayat, supaya tidak ada baris yang tertinggal tanpa
    // ringkasan grupnya.
    private val terkirim: MutableSet<String> = Collections.synchronizedSet(mutableSetOf())

    fun aktif(ctx: Context): Boolean =
        pref(ctx).getBoolean("aktif", true)

    fun aturAktif(ctx: Context, on: Boolean) {
        pref(ctx).edit().putBoolean("aktif", on).apply()
    }

    /**
     * Hapus riwayat sebuah chat DAN notifikasinya.
     *
     * Dipanggil saat chat dibuka atau dibaca dari notifikasi. Tanpa
     * pembatalan di sini, notifikasi tetap menggantung di panel setelah
     * pesannya sudah dibaca.
     */
    fun lupakan(ctx: Context, chat: String) {
        riwayat.remove(chat)
        terkirim.remove(chat)
        val nm = ctx.getSystemService(NotificationManager::class.java) ?: return
        runCatching { nm.cancel(chat.hashCode()) }
        tampilkanRingkasan(ctx, nm)
    }

    fun perlihatkan(
        ctx: Context,
        chat: String,
        judul: String,
        isi: String,
        sekaliLihat: Boolean,
        pengirim: String = "",
        grup: Boolean = false,
    ) {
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

        val teks = if (sekaliLihat) "Pesan sekali lihat" else isi
        val namaPengirim = when {
            pengirim.isNotBlank() && grup -> pengirim
            pengirim.isNotBlank() -> pengirim
            else -> judul
        }

        val r = riwayat.getOrPut(chat) { Riwayat(judul) }
        synchronized(r) {
            r.pesan.add(BarisRiwayat(namaPengirim, teks, System.currentTimeMillis()))
            while (r.pesan.size > MAKS_PESAN) r.pesan.removeAt(0)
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
        val aksiBalas = NotificationCompat.Action.Builder(R.drawable.ic_notifikasi, "Balas", niatBalas)
            .addRemoteInput(balas)
            .build()

        // "Tandai dibaca" menandai pesan di WhatsApp DAN membersihkan
        // notifikasi, tanpa perlu membuka aplikasi.
        val niatTandai = PendingIntent.getBroadcast(
            ctx, chat.hashCode() + 7,
            Intent(ctx, PenerimaTandai::class.java).putExtra(EKSTRA_CHAT, chat),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val aksiTandai = NotificationCompat.Action.Builder(
            R.drawable.ic_notifikasi, "Tandai dibaca", niatTandai,
        ).build()

        val gaya = NotificationCompat.MessagingStyle(Person.Builder().setName("Kamu").build())
        synchronized(r) {
            r.pesan.forEach { b ->
                gaya.addMessage(b.isi, b.waktu, Person.Builder().setName(b.nama).build())
            }
        }

        val n = NotificationCompat.Builder(ctx, KANAL_PESAN)
            .setSmallIcon(R.drawable.ic_notifikasi)
            .setContentTitle(judul)
            .setContentText(teks)
            .setStyle(gaya)
            .setAutoCancel(true)
            .setContentIntent(niatBuka)
            .setOnlyAlertOnce(false)
            .setGroup("pesan")
            .setGroupAlertBehavior(NotificationCompat.GROUP_ALERT_CHILDREN)
            .addAction(aksiBalas)
            .addAction(aksiTandai)
            .build()
        runCatching { nm.notify(chat.hashCode(), n) }
        terkirim.add(chat)
        tampilkanRingkasan(ctx, nm)
    }

    /** Ringkasan grup notifikasi: jumlah chat dengan pesan belum dibaca. */
    private fun tampilkanRingkasan(ctx: Context, nm: NotificationManager) {
        val isi = riwayat.entries.toList()
        if (isi.isEmpty()) {
            runCatching { nm.cancel(RINGKASAN_ID) }
            // Notifikasi anak yang tidak lagi punya entri riwayat
            // (mis. dihapus lewat jalur lain) ikut dibersihkan.
            // Tanpa ini launcher bisa menyisakan satu baris tanpa
            // ringkasan sampai pesan berikutnya datang.
            terkirim.toList().forEach { chat ->
                runCatching { nm.cancel(chat.hashCode()) }
                terkirim.remove(chat)
            }
            return
        }
        val gaya = NotificationCompat.InboxStyle()
        var jumlah = 0
        isi.forEach { (_, r) ->
            synchronized(r) {
                jumlah += r.pesan.size
            }
        }
        // Maksimal 6 baris agar ringkasan tidak terpotong, tapi jumlah
        // di judul tetap menghitung SEMUA chat, bukan hanya yang tampil.
        isi.take(6).forEach { (_, r) ->
            synchronized(r) {
                val terakhir = r.pesan.lastOrNull()?.isi.orEmpty()
                gaya.addLine("${r.judul}: $terakhir")
            }
        }
        gaya.setBigContentTitle("$jumlah pesan baru")
        // Ringkasan harus bisa diketuk; tanpa ini mengetuknya tidak
        // melakukan apa pun.
        val niatBuka = PendingIntent.getActivity(
            ctx, RINGKASAN_ID,
            Intent(ctx, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE,
        )
        val n = NotificationCompat.Builder(ctx, KANAL_PESAN)
            .setSmallIcon(R.drawable.ic_notifikasi)
            .setContentTitle("$jumlah pesan baru")
            .setStyle(gaya)
            .setGroup("pesan")
            .setGroupSummary(true)
            .setGroupAlertBehavior(NotificationCompat.GROUP_ALERT_CHILDREN)
            .setAutoCancel(true)
            .setOnlyAlertOnce(true)
            .setContentIntent(niatBuka)
            .build()
        runCatching { nm.notify(RINGKASAN_ID, n) }
    }

    private fun pref(cntx: Context) =
        cntx.getSharedPreferences("notifikasi", Context.MODE_PRIVATE)
}

/** Menerima isi kotak balas dari notifikasi lalu mengirimnya. */
class PenerimaBalas : BroadcastReceiver() {
    override fun onReceive(ctx: Context, intent: Intent) {
        val chat = intent.getStringExtra(Notifikasi.EKSTRA_CHAT) ?: return
        val teks = RemoteInput.getResultsFromIntent(intent)
            ?.getCharSequence(Notifikasi.KUNCI_BALAS)?.toString()?.trim().orEmpty()
        if (teks.isEmpty()) return
        Whatspett.balasCepat(chat, teks)
        Notifikasi.lupakan(ctx, chat)
    }
}

/** "Tandai dibaca" dari notifikasi: tandai di WhatsApp dan bersihkan. */
class PenerimaTandai : BroadcastReceiver() {
    override fun onReceive(ctx: Context, intent: Intent) {
        val chat = intent.getStringExtra(Notifikasi.EKSTRA_CHAT) ?: return
        Whatspett.tandaiDibacaChat(chat)
        Notifikasi.lupakan(ctx, chat)
    }
}
