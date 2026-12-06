package com.whatspett.ui.main

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.whatspett.bridge.Pesan
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import kotlin.math.roundToInt

// ---------------- Avatar ----------------

/**
 * Avatar bawaan seperti WhatsApp: kalau foto profil tidak ada,
 * yang tampil adalah siluet orang di atas lingkaran abu-abu —
 * BUKAN huruf inisial nama.
 *
 * Inisial membuat daftar chat penuh teks ("KR", "MA", ...) dan
 * gampang tertukar dengan nama; WhatsApp sendiri memakai siluet
 * polos untuk semua kontak tanpa foto, dan ikon dua orang untuk
 * grup.
 */
@Composable
internal fun Avatar(
    nama: String,
    jid: String,
    ukuran: Dp,
    foto: String = "",
    onClick: (() -> Unit)? = null,
) {
    // Foto profil (kalau ada dan terbaca) menggantikan siluet.
    // Kalau berkasnya hilang atau rusak, siluet tetap tampil —
    // avatar tidak boleh jadi kotak kosong.
    val bmp by produceState<ImageBitmap?>(initialValue = null, foto) {
        value = if (foto.isEmpty()) null else withContext(Dispatchers.IO) {
            // Avatar besar (kartu profil) butuh piksel lebih banyak
            // daripada daftar chat; 200 px tetap jadi batas bawah.
            muatGambar(foto, maxOf(200, (ukuran.value * 3).toInt()))
        }
    }

    Box(
        modifier = Modifier
            .size(ukuran)
            .clip(CircleShape)
            .background(Brush.linearGradient(listOf(AVATAR_ABU_TERANG, AVATAR_ABU_GELAP)))
            .border(1.dp, Color(0x40FFFFFF), CircleShape)
            .then(if (onClick != null) Modifier.clickable { onClick() } else Modifier),
        contentAlignment = Alignment.Center,
    ) {
        val gambar = bmp
        if (gambar != null) {
            Image(
                bitmap = gambar,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize(),
            )
        } else {
            AvatarSiluet(grup = jid.endsWith("@g.us") || jid.endsWith("@newsletter"))
        }
    }
}

internal val AVATAR_ABU_TERANG = Color(0xFF9EAAB3)
internal val AVATAR_ABU_GELAP = Color(0xFF7C8892)
private val AVATAR_SILUET = Color(0xF2FFFFFF)

/**
 * Siluet bawaan WhatsApp: satu orang untuk kontak, dua orang untuk
 * grup. Digambar sendiri supaya tidak bergantung pada ikon pihak
 * ketiga dan tetap tajam di semua ukuran avatar.
 */
@Composable
internal fun AvatarSiluet(grup: Boolean) {
    Canvas(modifier = Modifier.fillMaxSize()) {
        val w = size.width
        val h = size.height
        if (!grup) {
            // Kepala + bahu, seperti siluet profil WhatsApp.
            drawCircle(
                color = AVATAR_SILUET,
                radius = w * 0.17f,
                center = Offset(w * 0.5f, h * 0.36f),
            )
            val bahu = Path().apply {
                moveTo(w * 0.22f, h * 0.92f)
                cubicTo(w * 0.24f, h * 0.66f, w * 0.36f, h * 0.58f, w * 0.5f, h * 0.58f)
                cubicTo(w * 0.64f, h * 0.58f, w * 0.76f, h * 0.66f, w * 0.78f, h * 0.92f)
                close()
            }
            drawPath(bahu, AVATAR_SILUET)
        } else {
            // Dua orang: satu di belakang kiri, satu di depan kanan.
            drawCircle(
                color = AVATAR_SILUET.copy(alpha = 0.72f),
                radius = w * 0.14f,
                center = Offset(w * 0.34f, h * 0.34f),
            )
            val bahuBelakang = Path().apply {
                moveTo(w * 0.10f, h * 0.86f)
                cubicTo(w * 0.12f, h * 0.62f, w * 0.22f, h * 0.54f, w * 0.34f, h * 0.54f)
                cubicTo(w * 0.40f, h * 0.54f, w * 0.45f, h * 0.56f, w * 0.49f, h * 0.60f)
                lineTo(w * 0.30f, h * 0.86f)
                close()
            }
            drawPath(bahuBelakang, AVATAR_SILUET.copy(alpha = 0.72f))
            drawCircle(
                color = AVATAR_SILUET,
                radius = w * 0.16f,
                center = Offset(w * 0.64f, h * 0.40f),
            )
            val bahuDepan = Path().apply {
                moveTo(w * 0.36f, h * 0.94f)
                cubicTo(w * 0.38f, h * 0.70f, w * 0.50f, h * 0.62f, w * 0.64f, h * 0.62f)
                cubicTo(w * 0.78f, h * 0.62f, w * 0.90f, h * 0.70f, w * 0.92f, h * 0.94f)
                close()
            }
            drawPath(bahuDepan, AVATAR_SILUET)
        }
    }
}

internal val PaletAvatar = listOf(
    Color(0xFF2A4A72) to Color(0xFF5C8FC2),
    Color(0xFF20455E) to Color(0xFF4C8AA0),
    Color(0xFF3B3462) to Color(0xFF7166A8),
    Color(0xFF1E4A4A) to Color(0xFF4A8F86),
    Color(0xFF4A3352) to Color(0xFF94688C),
    Color(0xFF2C3C60) to Color(0xFF6E88BE),
)

internal fun avatarWarna(kunci: String): Pair<Color, Color> {
    var h = 7
    for (c in kunci) h = (h * 31 + c.code) and 0x7FFFFFFF
    return PaletAvatar[h % PaletAvatar.size]
}

// Warna gelembung & nama per pengirim di grup. Rona dihitung dari
// JID supaya tiap orang dapat warna yang berbeda, sementara
// kecerahan tetap terjaga agar teks putih terbaca.
internal fun hueUntuk(kunci: String): Float {
    var h = 11
    for (c in kunci) h = (h * 31 + c.code) and 0x7FFFFFFF
    return (h % 360).toFloat()
}

internal fun warnaGelembung(kunci: String): Color =
    Color.hsv(hueUntuk(kunci), 0.30f, 0.28f).copy(alpha = 0.90f)

internal fun warnaNama(kunci: String): Color =
    // Nama pengirim grup. Di tema terang gelembungnya putih, jadi
    // warnanya digelapkan supaya tetap terbaca.
    Color.hsv(hueUntuk(kunci), 0.42f, if (com.whatspett.ui.theme.Tampilan.gelap) 1f else 0.62f)

internal fun inisial(nama: String): String {
    val teks = nama.trim()
    if (teks.isEmpty()) return "?"
    val kata = teks.split(" ").filter { it.isNotEmpty() }
    return if (kata.size >= 2) {
        "${kata[0].first().uppercaseChar()}${kata[1].first().uppercaseChar()}"
    } else {
        teks.take(2).uppercase()
    }
}

// ---------------- Pembantu ----------------

internal fun nomorRapi(jid: String): String = jid.substringBefore('@').substringBefore(':')

/**
 * Nomor yang enak dibaca untuk ditampilkan, mis. JID
 * "6281234567890:79@s.whatsapp.net" → "+62 812-3456-7890".
 * Nomor non-Indonesia / bukan angka dibiarkan apa adanya.
 */
internal fun nomorIndah(jid: String): String {
    val angka = nomorRapi(jid).removePrefix("+")
    if (!angka.all { it.isDigit() }) return nomorRapi(jid)
    val nasional = when {
        angka.startsWith("62") -> angka.drop(2)
        angka.startsWith("0") -> angka.drop(1)
        else -> return nomorRapi(jid)
    }
    if (nasional.length !in 9..12) return nomorRapi(jid)
    val sisa = nasional.drop(3)
    return "+62 ${nasional.take(3)}-${sisa.take(4)}-${sisa.drop(4)}"
}

/**
 * Buang akhiran perangkat (":97") dari sebuah JID, bagian @server tetap.
 *
 * Pesan grup membawa pengirim berperangkat ("1234567890:97@lid"),
 * sedangkan kutipan balasan menyimpan bentuk tanpa akhiran
 * ("1234567890@lid"). Untuk mencocokkan nama/foto keduanya harus
 * disamakan — cukup buang akhiran perangkatnya.
 */
internal fun tanpaPerangkat(jid: String): String {
    val at = jid.indexOf('@')
    if (at <= 0) return jid
    val titikDua = jid.lastIndexOf(':', at)
    return if (titikDua <= 0) jid else jid.removeRange(titikDua, at)
}

/**
 * Judul percakapan yang jujur untuk JID tanpa nama.
 *
 * Saluran dan grup yang namanya tidak bisa diambil tetap butuh
 * sebutan yang bisa dibaca. Menampilkan angka JID mentah membuat
 * pengguna mengira aplikasi rusak, padahal datanya memang tidak
 * tersedia; label di bawah menyebut jenisnya dengan jelas.
 */
internal fun judulChat(jid: String, nama: String, nomor: String = ""): String {
    if (nama.isNotBlank()) return nama
    return when {
        jid.endsWith("@newsletter") -> "Saluran tanpa nama"
        jid.endsWith("@g.us") -> "Grup tanpa nama"
        jid == "status@broadcast" -> "Status"
        jid.endsWith("@broadcast") -> "Siaran"
        // Percakapan berbentuk LID tidak memuat nomor telepon di JID-nya;
        // tanpa ini judulnya deretan digit LID.
        nomor.isNotBlank() -> nomorIndah(nomor)
        else -> nomorRapi(jid)
    }
}

/** Koordinat dalam bentuk yang enak dibaca, mis. "-6.2000, 106.8167". */
internal fun formatKoordinat(lintang: Double, bujur: Double): String =
    String.format(Locale.US, "%.4f, %.4f", lintang, bujur)

/** Label gelembung sekali lihat — tanpa pernah menampilkan isinya. */
internal fun labelSekali(p: Pesan): String = when {
    p.sekaliDibuka -> "Pesan sekali lihat — sudah dibuka"
    !p.sekaliIsi -> "Pesan sekali lihat — isi tidak bisa diambil"
    p.jenis == "gambar" -> "Foto sekali lihat"
    p.jenis == "video" -> "Video sekali lihat"
    p.jenis == "audio" -> "Pesan suara sekali lihat"
    else -> "Pesan sekali lihat"
}

internal fun labelJenis(jenis: String): String = when (jenis) {
    "gambar" -> "Gambar"
    "video" -> "Video"
    "ptv" -> "Video bulat"
    "gif" -> "GIF"
    "audio" -> "Suara"
    "dokumen" -> "Dokumen"
    "stiker" -> "Stiker"
    "kontak" -> "Kontak"
    "lokasi" -> "Lokasi"
    "teks" -> "Teks"
    "tak-terbaca" -> "Pesan belum terbaca"
    else -> "Media"
}

internal fun ukuranRapi(byte: Long): String {
    if (byte <= 0) return ""
    val kb = byte / 1024.0
    return when {
        kb < 1024 -> "${kb.roundToInt()} KB"
        else -> String.format(Locale.forLanguageTag("id-ID"), "%.1f MB", kb / 1024)
    }
}

internal fun formatJam(ms: Long): String {
    if (ms <= 0) return ""
    return formatTanggal("HH:mm", Locale.getDefault(), ms)
}

/** Tanggal + jam, untuk daftar salinan cadangan. */
internal fun formatTanggalJam(ms: Long): String {
    if (ms <= 0) return ""
    return formatTanggal("d MMM yyyy HH:mm", Locale.forLanguageTag("id-ID"), ms)
}

/**
 * Cetakan tanggal bersama.
 *
 * `SimpleDateFormat` mahal untuk dibuat dan tidak aman dipakai dari
 * beberapa thread sekaligus, jadi tiap thread memegang satu salinan
 * per pola. Dulu setiap gelembung membuat yang baru di tengah
 * penggambaran — itulah yang membuat menggulir percakapan tersendat.
 */
private val cetakanTanggal = object : ThreadLocal<MutableMap<String, SimpleDateFormat>>() {
    override fun initialValue() = HashMap<String, SimpleDateFormat>()
}

private fun formatTanggal(pola: String, lokal: Locale, ms: Long): String {
    val peta = cetakanTanggal.get()!!
    val kunci = pola + "|" + lokal.toLanguageTag() + "|" + lokal.country
    val cetak = peta.getOrPut(kunci) { SimpleDateFormat(pola, lokal) }
    return cetak.format(Date(ms))
}

/**
 * Kalender kerja per thread, dipakai ulang lewat `timeInMillis`
 * supaya tidak mengalokasikan objek baru untuk setiap label hari.
 */
private val kalenderKerja = object : ThreadLocal<Calendar>() {
    override fun initialValue() = Calendar.getInstance()
}

/**
 * Label hari hanya bergantung pada (hari ini, hari pesan), sehingga
 * seribu pesan di hari yang sama cukup dihitung sekali. Tanpa ini
 * [susunBaris] membuat dua `Calendar` dan satu format tanggal untuk
 * SETIAP pesan setiap kali daftar disusun ulang.
 */
private val cacheHari = HashMap<String, String>()

/** Jam untuk hari ini, "Kemarin" atau tanggal untuk hari lain. */
internal fun waktuRapi(ms: Long): String {
    if (ms <= 0) return ""
    val hari = labelHari(ms)
    return if (hari == "Hari ini") formatJam(ms) else hari
}

internal fun labelHari(ms: Long): String {
    if (ms <= 0) return ""
    val kalender = kalenderKerja.get()!!
    kalender.timeInMillis = System.currentTimeMillis()
    val hariIni = nomorHari(kalender)
    kalender.timeInMillis = ms
    val hariPesan = nomorHari(kalender)
    val beda = (hariIni - hariPesan).coerceAtLeast(0L)

    val kunci = hariIni.toString() + "|" + hariPesan
    cacheHari[kunci]?.let { return it }

    val label = when (beda) {
        0L -> "Hari ini"
        1L -> "Kemarin"
        else -> formatTanggal("d MMM yyyy", Locale.forLanguageTag("id-ID"), ms)
    }
    // Batas kecil: satu hari biasanya cukup beberapa entri; kalau
    // cache membesar (mis. menggulir banyak riwayat), mulai lagi.
    if (cacheHari.size > 512) cacheHari.clear()
    cacheHari[kunci] = label
    return label
}

internal fun selisihHari(a: Calendar, b: Calendar): Long {
    // Menghitung selisih dari tanggal sipil, bukan dari selisih
    // tengah malam dalam milidetik. Di zona waktu dengan pergantian
    // waktu musim, satu hari bisa 23 atau 25 jam, sehingga pembagian
    // tetap membuat "Kemarin" tampil sebagai "Hari ini".
    return (nomorHari(a) - nomorHari(b)).coerceAtLeast(0L)
}

/**
 * Nomor hari yang naik tepat satu setiap pergantian tanggal.
 *
 * Memakai algoritma hari-sipil. Rumus lama (tahun*372 + bulan*31 +
 * tanggal) meleset di awal bulan setelah bulan 28/30 hari: mis.
 * 28 Feb -> 1 Mar berselisih 4, sehingga "Kemarin" tampil sebagai
 * tanggal. Algoritma ini hanya melihat tanggal, jadi DST juga tidak
 * berpengaruh.
 */
internal fun nomorHari(c: Calendar): Long {
    val y = c.get(Calendar.YEAR)
    val m = c.get(Calendar.MONTH) + 1
    val d = c.get(Calendar.DAY_OF_MONTH)
    val yy = if (m <= 2) y - 1 else y
    val era = (if (yy >= 0) yy else yy - 399) / 400
    val yoe = yy - era * 400
    val mp = (m + 9) % 12
    val doy = (153 * mp + 2) / 5 + d - 1
    val doe = yoe * 365 + yoe / 4 - yoe / 100 + doy
    return era * 146097L + doe
}
