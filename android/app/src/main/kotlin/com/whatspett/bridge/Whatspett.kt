package com.whatspett.bridge

import com.whatspett.Notifikasi
import com.whatspett.ui.main.nomorIndah
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import mobile.Bridge
import mobile.Listener
import mobile.Mobile
import java.util.concurrent.atomic.AtomicBoolean

// ---------------- Bentuk data (JSON dari Go) ----------------

@Serializable
data class Chat(
    val jid: String = "",
    val nama: String = "",
    val terakhir: String = "",
    val waktu: Long = 0,
    val diarsip: Boolean = false,
    val dibisukan: Boolean = false,
    val grup: Boolean = false,
    val disematkan: Boolean = false,
    val belumDibaca: Int = 0,
    val fotoBerkas: String = "",
    val tentang: String = "",
    val anggota: Int = 0,
    /** Nomor telepon orang ini (digit), dipakai saat judul tak punya nama. */
    val nomor: String = "",
)

@Serializable
data class Panggilan(
    val id: String = "",
    val jid: String = "",
    val nama: String = "",
    /** "suara" atau "video". */
    val media: String = "suara",
    /** "masuk" atau "keluar". */
    val arah: String = "masuk",
    /** berdering / diterima / terlewat / ditolak / dibatalkan. */
    val status: String = "berdering",
    val waktu: Long = 0,
    val durasi: Long = 0,
)

@Serializable
data class Reaksi(
    val pengirim: String = "",
    val nama: String = "",
    val emoji: String = "",
    val dariSaya: Boolean = false,
)

@Serializable
data class PollSuara(
    val pemilih: String = "",
    val pilihan: List<Int> = emptyList(),
)

@Serializable
data class Poll(
    val nama: String = "",
    val pilihan: List<String> = emptyList(),
    val bisaBanyak: Boolean = false,
    val suara: List<PollSuara> = emptyList(),
)

@Serializable
data class Pesan(
    val chatJid: String = "",
    val id: String = "",
    val pengirim: String = "",
    val nama: String = "",
    // Nomor pengirim hanya diisi Go saat namanya masih push name
    // (orangnya tidak ada di buku telepon); ditampilkan di kanan nama
    // gelembung grup seperti WhatsApp.
    val nomorPengirim: String = "",
    val dariSaya: Boolean = false,
    val waktu: Long = 0,
    val jenis: String = "teks",
    val teks: String = "",
    val balasId: String = "",
    val balasPengirim: String = "",
    val balasTeks: String = "",
    val mediaMime: String = "",
    val mediaBerkas: String = "",
    val mediaNama: String = "",
    val mediaUkuran: Long = 0,
    val ptt: Boolean = false,
    val durasi: Long = 0,
    val bintang: Boolean = false,
    val diteruskan: Boolean = false,
    val dihapus: Boolean = false,
    val ditahan: Boolean = false,
    val sekaliLihat: Boolean = false,
    val sekaliIsi: Boolean = false,
    val sekaliDibuka: Boolean = false,
    // --- Fitur lanjutan ---
    val status: Int = 0,
    val editWaktu: Long = 0,
    val reaksi: List<Reaksi> = emptyList(),
    val lintang: Double = 0.0,
    val bujur: Double = 0.0,
    val vcard: String = "",
    val poll: Poll? = null,
    val pratinjau: Pratinjau? = null,
    /** Orang yang di-tag di teks ("@nama"); jid untuk membuka kontak. */
    val sebutan: List<Sebutan> = emptyList(),
    /** Sudah ditonton (hanya bermakna untuk pembaruan status). */
    val dibaca: Boolean = false,
    /** Warna latar & gaya huruf status teks (ARGB / FontType). */
    val warna: Long = 0,
    val font: Long = 0,
    /** Lagu yang dipakai pembuat status; kosong bila tidak ada. */
    val lagu: String = "",
    val laguArtis: String = "",
    /** Stiker bersuara: nama berkas audio (kosong = belum diunduh). */
    val audioStiker: String = "",
    /** Penanda stiker ini bersuara ("audio/mp4" dsb.), tetap terisi
     *  walau audionya belum diunduh. */
    val audioMime: String = "",
)

@Serializable
data class Sebutan(
    val jid: String = "",
    val nama: String = "",
)

@Serializable
data class Pratinjau(
    val url: String = "",
    val judul: String = "",
    val deskripsi: String = "",
)

/**
 * Satu pembaca pesan kita di grup ("Info pesan").
 * [status] memakai skala yang sama dengan centang: 2 = diterima,
 * 3 = dibaca.
 */
@Serializable
data class TandaTerima(
    val jid: String = "",
    val nama: String = "",
    val status: Int = 0,
    val waktu: Long = 0,
    /** Berapa kali orang ini membuka status yang sama. */
    val kali: Int = 0,
)

@Serializable
data class Kontak(
    val jid: String = "",
    val nama: String = "",
    val tentang: String = "",
    val fotoBerkas: String = "",
    val diblokir: Boolean = false,
    val dariSaya: Boolean = false,
    val disematkan: Boolean = false,
    /** Disimpan pengguna (nama buku telepon HP atau nama kustom). */
    val tersimpan: Boolean = false,
)

@Serializable
data class Profil(
    val jid: String = "",
    val nama: String = "",
    val tentang: String = "",
    val fotoBerkas: String = "",
)

@Serializable
data class AnggotaGrup(
    val jid: String = "",
    val nama: String = "",
    val admin: Boolean = false,
    val dariSaya: Boolean = false,
)

@Serializable
data class InfoGrup(
    val jid: String = "",
    val nama: String = "",
    val deskripsi: String = "",
    val pemilik: String = "",
    val dibuat: Long = 0,
    val hanyaAdmin: Boolean = false,
    val terkunci: Boolean = false,
    val anggota: List<AnggotaGrup> = emptyList(),
    val jumlah: Int = 0,
    val tautan: String = "",
    val sayaAdmin: Boolean = false,
    val sayaPemilik: Boolean = false,
)

@Serializable
data class MintaGabung(
    val jid: String = "",
    val nama: String = "",
    val waktu: Long = 0,
)

@Serializable
data class SetelanPrivasi(
    val kunci: String = "",
    val judul: String = "",
    val nilai: String = "",
    val pilihan: List<String> = emptyList(),
)

/**
 * Setelan asisten AI (R bot).
 *
 * [status] adalah keadaan pemilik akun saat itu ("sedang rapat",
 * "tidur", ...) yang disampaikan asisten ke lawan bicara. Kunci API
 * TIDAK pernah dikirim balik ke UI: [kunciTerpasang] hanya penanda
 * bahwa kunci sudah tersimpan di perangkat.
 */
@Serializable
data class SetelanAsistenAI(
    val url: String = "",
    val model: String = "",
    val nama: String = "R bot",
    val gaya: String = "",
    val status: String = "",
    val pemilik: String = "",
    val kunciTerpasang: Boolean = false,
    val penyedia: String = "openai",
    val modelGemini: String = "",
    val kunciGeminiTerpasang: Boolean = false,
    val modelOpenRouter: String = "",
    val modelGroq: String = "",
    val kunciOpenRouterTerpasang: Boolean = false,
    val kunciGroqTerpasang: Boolean = false,
) {
    /** Kunci untuk penyedia yang sedang dipilih sudah tersimpan. */
    val kunciAktifTerpasang: Boolean
        get() = when (penyedia) {
            "gemini" -> kunciGeminiTerpasang
            "openrouter" -> kunciOpenRouterTerpasang
            "groq" -> kunciGroqTerpasang
            else -> kunciTerpasang
        }
}

@Serializable
data class Saluran(
    val jid: String = "",
    val nama: String = "",
    val deskripsi: String = "",
    val pengikut: Int = 0,
    val fotoUrl: String = "",
)

@Serializable
data class Komunitas(
    val jid: String = "",
    val nama: String = "",
    val deskripsi: String = "",
    val jumlah: Int = 0,
    val sub: List<SubGrup> = emptyList(),
)

@Serializable
data class SubGrup(
    val jid: String = "",
    val nama: String = "",
    val utama: Boolean = false,
)

/** Satu salinan basis data untuk pemulihan manual. */
@Serializable
data class CadanganInfo(
    val nama: String = "",
    val ukuran: Long = 0,
    val waktu: Long = 0,
)

@Serializable
data class PesanSaluran(
    val id: String = "",
    val waktu: Long = 0,
    val teks: String = "",
    val jenis: String = "teks",
    val mediaMime: String = "",
    val mediaUrl: String = "",
    val dilihat: Int = 0,
)

@Serializable
data class BarisBlokir(
    val jid: String = "",
    val nama: String = "",
)

@Serializable
data class HasilCekNomor(
    val nomor: String = "",
    val jid: String = "",
    val nama: String = "",
    val ada: Boolean = false,
)

@Serializable
private data class HasilSekaliLihat(
    val sebab: String = "",
    val jenis: String = "",
    val teks: String = "",
    val mediaMime: String = "",
    val mediaBerkas: String = "",
    val mediaNama: String = "",
)

/** Pesan sekali lihat yang sedang dilihat (di luar Go). */
data class SekaliTampil(
    val jid: String,
    val id: String,
    val jenis: String,
    val teks: String,
    val berkas: String,
    val mime: String,
    val nama: String,
)

/** Seluruh keadaan aplikasi yang diamati UI. */
data class Keadaan(
    val jalan: Boolean = false,
    val tersambung: Boolean = false,
    val tertaut: Boolean = false,
    val saya: String = "",
    val qr: String? = null,
    val galat: String? = null,
    val chats: List<Chat> = emptyList(),
    val terbuka: String? = null,
    val judulTerbuka: String = "",
    /**
     * Jumlah pesan belum dibaca saat percakapan dibuka.
     *
     * `Chat.belumDibaca` langsung dinolkan ketika chat dibuka, jadi UI
     * kehilangan titik "mulai belum dibaca". Nilai ini disimpan sekali
     * agar pembatas dan lompatan ke pesan pertama yang belum dibaca
     * tetap bisa dihitung.
     */
    val belumDibacaAwal: Int = 0,
    val pesan: List<Pesan> = emptyList(),
    /**
     * Sedang memuat pesan percakapan yang baru dibuka.
     *
     * Dipakai UI untuk membedakan "belum selesai dimuat" dari
     * "memang belum ada pesan". Tanpa penanda ini, percakapan yang
     * masih dimuat tampil sebagai "Belum ada pesan" — terlihat
     * seolah chat-nya kosong.
     */
    val memuatPesan: Boolean = false,
    /**
     * Id pesan yang berkas medianya sedang diunduh.
     *
     * Media dari riwayat hanya tercatat keterangannya, jadi
     * berkasnya baru diambil saat pengguna memintanya. Penanda ini
     * membuat tombol unduh berubah jadi "Mengunduh…" dan mencegah
     * unduhan ganda saat ditekan berulang.
     */
    val unduhMedia: Set<String> = emptySet(),
    val sekali: SekaliTampil? = null,
    // --- Fitur lanjutan ---
    /** jid percakapan -> nama orang yang sedang mengetik. */
    val ketik: Map<String, String> = emptyMap(),
    /** jid yang sedang online. */
    val online: Set<String> = emptySet(),
    val kontak: List<Kontak> = emptyList(),
    val profil: Profil? = null,
    /** Pembaruan status (tab Status), terbaru dulu. */
    val status: List<Pesan> = emptyList(),
    /** Riwayat panggilan (tab Panggilan), terbaru dulu. */
    val panggilan: List<Panggilan> = emptyList(),
    val infoGrup: InfoGrup? = null,
    /** Anggota grup untuk saran "@sebutan" (basis data, tanpa jaringan). */
    val anggotaTag: List<AnggotaGrup> = emptyList(),
    /** Permintaan bergabung ke grup yang sedang dibuka. */
    val mintaGabung: List<MintaGabung> = emptyList(),
    /** Pengaturan privasi akun. */
    val privasi: List<SetelanPrivasi> = emptyList(),
    /** Unduh media masuk otomatis: "selalu", "wifi", atau "tidak". */
    val unduhOtomatis: String = "selalu",
    /** Setelan asisten AI (R bot) untuk balasan otomatis. */
    val ai: SetelanAsistenAI = SetelanAsistenAI(),
    /** Setelan AI sudah berhasil dimuat; dialog belum boleh menyimpan sebelum ini. */
    val aiDimuat: Boolean = false,
    /** JID chat yang sedang dibalas otomatis oleh asisten AI. */
    val balasOtomatis: Set<String> = emptySet(),
    val saluran: List<Saluran> = emptyList(),
    /** Komunitas yang diikuti beserta subgrupnya. */
    val komunitas: List<Komunitas> = emptyList(),
    /**
     * Alasan tab Saluran tidak bisa menampilkan apa pun.
     *
     * Dipisah dari [galat] supaya kegagalan di tab lain tidak
     * membuat tab Saluran ikut menampilkan pesan yang salah.
     */
    val galatSaluran: String = "",
    /** Hasil pencarian pesan terakhir. */
    val hasilCari: List<Pesan> = emptyList(),
    /** Kata kunci yang menghasilkan [hasilCari]. */
    val cariKueri: String = "",
    /** Pesan yang dibintangi. */
    val berbintang: List<Pesan> = emptyList(),
    /** Hasil pemeriksaan nomor. */
    val hasilCek: List<HasilCekNomor> = emptyList(),
    /** Media & tautan percakapan yang dibuka ("" = belum dimuat). */
    val mediaJid: String = "",
    val mediaChat: List<Pesan> = emptyList(),
    val memuatMedia: Boolean = false,
    /** jid orang -> jalur foto profil, diunduh dari grup. */
    val fotoOrang: Map<String, String> = emptyMap(),
    /** id pesan yang infonya sedang dibuka ("" bila tidak ada). */
    val infoPesanId: String = "",
    /** Anggota grup yang sudah membaca [infoPesanId]. */
    val infoPesan: List<TandaTerima> = emptyList(),
    /** Status kita yang daftar penontonnya sedang dibuka. */
    val penontonStatusId: String = "",
    val penontonStatus: List<TandaTerima> = emptyList(),
    /** Daftar penonton masih diambil: UI belum tahu jumlahnya. */
    val penontonStatusMemuat: Boolean = false,
    /** Pesan yang tersemat di percakapan yang sedang dibuka (maks 3). */
    val semat: List<Pesan> = emptyList(),
    /** Jalur berkas hasil ekspor chat yang siap dibagikan. */
    val eksporBerkas: String = "",
)

/**
 * Penghubung tunggal ke jembatan Go.
 *
 * Semua callback dari Go (onQR, onUpdate, ...) datang dari
 * thread Go; MutableStateFlow aman diubah dari thread mana pun.
 * Pemanggilan balik ke Go (listChats, ...) dijalankan di
 * Dispatchers.IO supaya tidak menahan thread Go.
 */
object Whatspett : Listener {

    private val json = Json { ignoreUnknownKeys = true }

    /**
     * Satu-satunya penulis keadaan aplikasi.
     *
     * `Keadaan` disalin lalu ditulis ulang di banyak tempat (`.value =
     * .value.copy(...)`), dan pemanggil balik dari Go datang dari
     * beberapa thread sekaligus. Dua penulisan bersamaan bisa saling
     * menimpa — pesan yang baru dimuat bisa kembali ke isi lama, atau
     * pesan galat hilang. `limitedParallelism(1)` membuat semua tugas
     * di scope ini berjalan berurutan, sehingga tidak ada lagi
     * baca-ubah-tulis yang bertumpuk. Karena itu pula pemanggil balik
     * dari Go hanya menyerahkan pekerjaannya ke scope ini, tidak
     * menulis keadaan langsung.
     */
    private val scope =
        CoroutineScope(SupervisorJob() + Dispatchers.IO.limitedParallelism(1))

    /**
     * Pemanggilan Go yang memblokir (menunggu jaringan) dijalankan di
     * sini, BUKAN di [scope]. Dulu pengiriman menahan antrean [scope],
     * sehingga penyegaran daftar pesan (yang membawa baris "sedang
     * dikirim" berikon jam) ikut mengantre — gelembung baru muncul
     * setelah pengiriman selesai, dan sempat terlihat hilang.
     */
    private val scopeKirim = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    /**
     * Unduhan foto profil chat. Dipisah dari [scope] supaya ratusan
     * unduhan lambat tidak menahan pengiriman pesan dan pemuatan
     * percakapan. Hasilnya tetap ditulis lewat [scope] lewat antrean
     * yang sama (lihat pemakaian di segarkan()).
     */
    private val scopeFoto = CoroutineScope(SupervisorJob() + Dispatchers.IO)

    private var jembatan: Bridge? = null

    /**
     * Konteks aplikasi, dipakai untuk membaca berkas yang dipilih
     * lewat pemilih berkas Android (`content://...`).
     *
     * Go tidak bisa membuka URI semacam itu — ia hanya tahu jalur
     * berkas biasa. Karena itu berkasnya disalin dulu ke folder
     * cache, baru jalurnya diberikan ke Go.
     */
    private var konteksApp: android.content.Context? = null

    /** Pencarian yang sedang berjalan; dibatalkan saat kueri berubah. */
    private var pekerjaanCari: Job? = null

    /**
     * Memindahkan kunci API AI dari basis data polos ke Keystore.
     *
     * Urutan penting: baca kunci lama SEBELUM menghapusnya. Kalau
     * Keystore belum punya salinan, kunci lama disimpan dulu; kalau
     * sudah ada, salinan Keystore yang menang dan kunci polos dibuang.
     */
    private fun migrasiKunciAI(b: Bridge) {
        val ctx = konteksApp ?: return
        fun pindah(nama: String, lama: () -> String, hapus: () -> Unit, pasang: (String) -> Unit) {
            var kunci = runCatching { Rahasia.baca(ctx, nama) }.getOrDefault("")
            val polos = runCatching(lama).getOrDefault("")
            if (polos.isNotEmpty()) {
                if (kunci.isEmpty() && Rahasia.simpan(ctx, nama, polos)) kunci = polos
                // Apa pun hasilnya, kunci polos tidak boleh tertinggal
                // (kalau gagal disimpan, pengguna cukup mengisi ulang).
                runCatching(hapus)
            }
            if (kunci.isNotEmpty()) runCatching { pasang(kunci) }
        }
        pindah(Rahasia.KUNCI_AI, { b.kunciAITersimpan() }, { b.hapusKunciAITersimpan() }, { b.setKunciAI(it) })
        pindah(Rahasia.KUNCI_GEMINI, { b.kunciGeminiTersimpan() }, { b.hapusKunciGeminiTersimpan() }, { b.setKunciGemini(it) })
        pindah(
            Rahasia.KUNCI_OPENROUTER,
            { b.kunciOpenRouterTersimpan() },
            { b.hapusKunciOpenRouterTersimpan() },
            { b.setKunciOpenRouter(it) },
        )
        pindah(
            Rahasia.KUNCI_GROQ,
            { b.kunciGroqTersimpan() },
            { b.hapusKunciGroqTersimpan() },
            { b.setKunciGroq(it) },
        )
    }

    /** Token server lokal untuk halaman QR di laptop. */
    fun tokenServer(): String = runCatching { jembatan?.tokenServer() }.getOrNull().orEmpty()

    /**
     * Percakapan yang fotonya sudah dicoba diunduh. Tanpa penanda
     * ini, tiap penyegaran daftar chat akan meminta ulang foto yang
     * memang tidak ada.
     */
    private val fotoDicoba = java.util.concurrent.ConcurrentHashMap.newKeySet<String>()

    private val _keadaan = MutableStateFlow(Keadaan())
    val keadaan: StateFlow<Keadaan> = _keadaan.asStateFlow()

    /**
     * Percakapan yang harus dibuka karena ketukan notifikasi.
     *
     * Tidak dibuka langsung dari penerima notifikasi: saat aplikasi
     * baru dinyalakan, mesin Go belum siap. UI menunggu lalu
     * memanggil [buka] setelah sambungan ada.
     */
    private val _bukaDiminta = MutableStateFlow<Pair<String, String>?>(null)
    val bukaDiminta: StateFlow<Pair<String, String>?> = _bukaDiminta.asStateFlow()

    fun mintaBukaChat(chat: String, nama: String) {
        _bukaDiminta.value = chat to nama
    }

    fun bukaDimintaSelesai() {
        _bukaDiminta.value = null
    }

    private val sudahMulai = AtomicBoolean(false)

    /** Kapan terakhir indikator "mengetik" dikirim. */
    @Volatile
    private var ketikTerakhir = 0L

    /** Pembersih indikator "mengetik" per percakapan. */
    private val ketikJobs = java.util.concurrent.ConcurrentHashMap<String, Job>()

    /** Penjaga pergantian akun: hanya satu penukaran berjalan. */
    private val sedangGanti = AtomicBoolean(false)

    /** Penjaga satu percobaan sambung ulang saat jaringan kembali. */
    private val akanSambung = AtomicBoolean(false)

    /** Tugas pengirim pesan terjadwal. */
    private var jadwalJob: Job? = null

    /** Dipanggil sekali; aman kalau dipanggil berulang. */
    fun mulai(dataDir: String, konteks: android.content.Context? = null) {
        if (!sudahMulai.compareAndSet(false, true)) return
        konteksApp = konteks?.applicationContext
        scope.launch { jalankan(dataDir) }
    }

    /**
     * Menukar akun: hentikan mesin yang berjalan lalu nyalakan ulang
     * memakai folder data lain. Dipakai fitur multi-akun; satu folder
     * = satu sesi WhatsApp (satu nomor).
     */
    fun gantiAkun(dataDir: String) {
        if (!sedangGanti.compareAndSet(false, true)) return
        scope.launch {
            try {
                jalankan(dataDir)
            } finally {
                sedangGanti.set(false)
            }
        }
    }

    /** Folder data akun yang sedang aktif (lihat prefAkun). */
    fun dataDirAktif(ctx: android.content.Context): String {
        val nama = prefAkun(ctx).getString("aktif", "").orEmpty()
        return if (nama.isEmpty()) ctx.filesDir.absolutePath
        else java.io.File(ctx.filesDir, nama).absolutePath
    }

    fun akunTersimpan(ctx: android.content.Context): List<String> =
        ctx.filesDir.listFiles { f -> f.isDirectory && f.name.startsWith("akun") }
            ?.map { it.name }?.sorted().orEmpty()

    fun akunAktif(ctx: android.content.Context): String =
        prefAkun(ctx).getString("aktif", "").orEmpty()

    /** Membuat folder akun baru (kosong) dan mengembalikan namanya. */
    fun tambahAkun(ctx: android.content.Context): String {
        val nama = "akun" + System.currentTimeMillis()
        java.io.File(ctx.filesDir, nama).mkdirs()
        return nama
    }

    fun setAkunAktif(ctx: android.content.Context, nama: String) {
        prefAkun(ctx).edit().putString("aktif", nama).apply()
    }

    /**
     * Menukar akun aktif dari UI: simpan pilihan, hentikan mesin lama,
     * nyalakan yang baru, lalu beri tahu pengguna lewat Toast karena
     * seluruh layar akan dimuat ulang.
     */
    fun gantiAkunKe(ctx: android.content.Context, nama: String) {
        setAkunAktif(ctx, nama)
        val label = if (nama.isEmpty()) "akun utama" else nama
        android.widget.Toast.makeText(ctx, "Berpindah ke $label", android.widget.Toast.LENGTH_SHORT).show()
        gantiAkun(dataDirAktif(ctx))
    }

    /** Menghapus folder akun. Akun utama (nama kosong) tidak bisa. */
    fun hapusAkun(ctx: android.content.Context, nama: String): Boolean {
        if (nama.isEmpty() || nama == akunAktif(ctx)) return false
        return runCatching { java.io.File(ctx.filesDir, nama).deleteRecursively() }.getOrDefault(false)
    }

    private fun prefAkun(ctx: android.content.Context) =
        ctx.getSharedPreferences("akun", android.content.Context.MODE_PRIVATE)

    private suspend fun jalankan(dataDir: String) {
        // Mesin lama harus benar-benar berhenti dulu: dua klien atas
        // basis data yang sama akan saling merusak.
        jembatan?.let { runCatching { it.stop() } }
        jembatan = null
        jadwalJob?.cancel()
        _keadaan.value = Keadaan()
        try {
            val b = Mobile.start(dataDir, this@Whatspett)
            jembatan = b
            // Kunci API asisten hidup di Keystore, bukan di basis data.
            // Pindahkan dulu (termasuk kunci lama yang masih polos)
            // sebelum fitur AI dipakai.
            migrasiKunciAI(b)
            _keadaan.value = _keadaan.value.copy(
                jalan = true,
                // "tertaut" = ada sesi WhatsApp, bukan "sedang online".
                // Dulu syaratnya ikut `connected()`, sehingga jaringan
                // yang belum siap saat aplikasi dinyalakan (mis. layanan
                // PenerimaBoot tepat setelah HP menyala) membuat layar
                // melompat ke "Tautkan WhatsApp" padahal sesinya utuh -
                // dan menetap di sana sampai klien berhasil tersambung.
                // Sesi yang benar-benar dicabut server ditandai lewat
                // onError ("perangkat keluar"), bukan lewat flag ini.
                tertaut = b.loggedIn(),
                tersambung = b.connected(),
                saya = b.myJID(),
            )
            // Supaya WhatsApp mengirim indikator "mengetik" dan
            // status online lawan bicara, kita harus menyatakan
            // diri online.
            runCatching { b.setOnline(true) }
            // Server HTTP untuk laptop (127.0.0.1:8770). Setiap
            // permintaan wajib membawa token per-instal (Setelan →
            // Token server lokal), karena loopback juga bisa
            // dihubungi aplikasi lain di perangkat ini.
            runCatching { b.mulaiServerLokal(true) }
            segarkan()
            muatStatus()
            mulaiJadwal()
        } catch (t: Throwable) {
            _keadaan.value = _keadaan.value.copy(jalan = false, galat = t.message ?: "gagal memulai")
        }
    }

    // ---------------- Pesan terjadwal ----------------

    /**
     * Pemeriksa pesan terjadwal.
     *
     * Batas jujur: ini berjalan di dalam proses aplikasi, dan hanya
     * hidup selama prosesnya hidup (dijaga LayananTetap). Kalau
     * Android membunuh prosesnya, jadwal yang jatuh tempo akan
     * dikirim begitu aplikasi/proses dinyalakan lagi.
     */
    private fun mulaiJadwal() {
        jadwalJob?.cancel()
        jadwalJob = scope.launch {
            while (true) {
                kirimJadwalJatuhTempo()
                delay(30_000)
            }
        }
    }

    private suspend fun kirimJadwalJatuhTempo() {
        val ctx = konteksApp ?: return
        val b = jembatan ?: return
        val daftar = Jadwal.muat(ctx)
        if (daftar.isEmpty()) return
        val kini = System.currentTimeMillis()
        val jatuh = daftar.filter { it.waktu <= kini }
        if (jatuh.isEmpty()) return
        // Batas percobaan: setelah tiga kali gagal, pesan dilepas dan
        // dilaporkan, bukan dibiarkan berputar tiap 30 detik.
        val selesai = mutableSetOf<String>()
        val ulang = mutableSetOf<String>()
        var adaGagal = false
        for (j in jatuh) {
            // Pengiriman berjalan di scopeKirim, BUKAN scope serial: b.kirimTeks
            // menunggu jaringan sampai dua menit (kirim.go konteksKirim), dan
            // jika dijalankan di scope yang sama dengan pembaruan antarmuka,
            // seluruh antrean antarmuka ikut membeku selama itu.
            val hasil = runCatching { withContext(Dispatchers.IO) { b.kirimTeks(j.chat, j.teks, "") } }
            when {
                hasil.isSuccess -> selesai += j.id
                j.percobaan + 1 >= 3 -> {
                    selesai += j.id
                    adaGagal = true
                }
                // Gagal sementara (jaringan putus, sesi belum siap):
                // tetap disimpan dan dicoba lagi pada pemeriksaan
                // berikutnya. Dulu pesan yang gagal ikut terhapus,
                // jadi hilang tanpa jejak.
                else -> ulang += j.id
            }
        }
        // Tulis berdasarkan daftar TERBARU: jadwal yang ditambahkan
        // atau dibatalkan selama pengiriman tidak boleh hilang.
        Jadwal.ubah(ctx) { sekarang ->
            sekarang.mapNotNull { p ->
                when {
                    p.id in selesai -> null
                    p.id in ulang -> p.copy(percobaan = p.percobaan + 1)
                    else -> p
                }
            }
        }
        jatuh.forEach { segarkan(it.chat) }
        if (adaGagal) tampilkanGalat("Sebagian pesan terjadwal gagal dikirim setelah 3 percobaan")
    }

    /** Menyimpan satu pesan terjadwal. */
    fun jadwalkan(chat: String, teks: String, waktu: Long) {
        val ctx = konteksApp ?: return
        // Jadwal tanpa tujuan atau tanpa isi tidak bisa dikirim.
        if (chat.isBlank() || teks.isBlank() || waktu <= System.currentTimeMillis()) return
        Jadwal.tambah(ctx, Jadwal.Pesan(chat, teks, waktu))
    }

    fun daftarJadwal(): List<Jadwal.Pesan> {
        val ctx = konteksApp ?: return emptyList()
        return Jadwal.muat(ctx)
    }

    fun batalkanJadwal(id: String) {
        val ctx = konteksApp ?: return
        Jadwal.hapus(ctx, id)
    }

    // ---------------- Cadangan (pemulihan manual) ----------------

    suspend fun daftarCadangan(): List<CadanganInfo> = withContext(Dispatchers.IO) {
        val b = jembatan ?: return@withContext emptyList()
        runCatching {
            json.decodeFromString<List<CadanganInfo>>(b.daftarCadangan())
        }.getOrDefault(emptyList())
    }

    /**
     * Menitipkan permintaan pulihkan. Pemulihan sesungguhnya
     * dikerjakan Go saat aplikasi dibuka ulang — menimpa basis data
     * yang sedang terbuka tidak aman. Karena itu pengguna harus
     * menutup lalu membuka aplikasi.
     */
    fun mintaPulihkan(nama: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.mintaPulihkan(nama) }
                .onFailure { tampilkanGalat(it.message ?: "gagal meminta pemulihan") }
        }
    }

    // ---------------- Tindakan UI ----------------

    fun buka(jid: String, judul: String) {
        val kini = _keadaan.value
        // Membuka percakapan yang SAMA tidak boleh mengosongkan isi
        // yang sudah tampil. Dulu daftar pesan selalu dikosongkan,
        // sehingga mengetuk ulang chat yang sedang dibuka membuat
        // layar berkedip kosong sampai pemuatan selesai.
        if (kini.terbuka == jid) {
            _keadaan.update { it.copy(judulTerbuka = judul) }
            muatPesan(jid)
            return
        }
        val belum = kini.chats.firstOrNull { it.jid == jid }?.belumDibaca ?: 0
        _keadaan.update {
            it.copy(
                terbuka = jid,
                judulTerbuka = judul,
                belumDibacaAwal = belum,
                pesan = emptyList(),
                memuatPesan = true,
                infoPesanId = "",
                infoPesan = emptyList(),
                semat = emptyList(),
                chats = it.chats.map { c -> if (c.jid == jid) c.copy(belumDibaca = 0) else c },
            )
        }
        muatPesan(jid)
        konteksApp?.let { Notifikasi.lupakan(it, jid) }
        // Menandai dibaca sekaligus memberi tahu server; kalau
        // gagal (mis. offline) tidak perlu mengganggu pengguna.
        scope.launch {
            val b = jembatan ?: return@launch
            runCatching { b.tandaiDibaca(jid) }
        }
    }

    fun tutupPercakapan() {
        _keadaan.update {
            it.copy(
                terbuka = null,
                judulTerbuka = "",
                belumDibacaAwal = 0,
                pesan = emptyList(),
                memuatPesan = false,
                infoGrup = null,
                anggotaTag = emptyList(),
                infoPesanId = "",
                infoPesan = emptyList(),
                semat = emptyList(),
            )
        }
    }

    /**
     * Kirim teks. `balas` diisi kalau ini balasan terkutip, `edit`
     * diisi kalau ini penyuntingan pesan lama.
     */
    fun kirim(jid: String, teks: String, balas: Pesan? = null, edit: Pesan? = null) {
        if (teks.isBlank()) return
        val b = jembatan ?: return
        scopeKirim.launch {
            runCatching {
                val konteks = if (balas != null) {
                    """{"balasId":"${esc(balas.id)}","balasPengirim":"${esc(balas.pengirim)}","balasTeks":"${esc(balas.teks)}"}"""
                } else if (edit != null) {
                    """{"editId":"${esc(edit.id)}"}"""
                } else ""
                b.kirimTeks(jid, teks, konteks)
            }.onFailure { e ->
                // update (bukan baca-lalu-tulis): scopeKirim berjalan di
                // beberapa thread IO, jadi pola value = value.copy(...)
                // bisa saling menimpa state yang ditulis scope lain.
                _keadaan.update { it.copy(galat = e.message ?: "gagal mengirim") }
            }
            muatPesan(jid)
        }
    }

    /**
     * Balas dari notifikasi. Berbeda dari [kirim]: kalau proses baru
     * dinyalakan (balasan dari notifikasi bisa membangunkan aplikasi),
     * mesin Go belum siap — tunggu dulu sampai ada, baru kirim.
     */
    fun balasCepat(chat: String, teks: String) {
        if (teks.isBlank()) return
        scope.launch {
            var n = 0
            while (jembatan == null && n < 40) {
                delay(250)
                n++
            }
            val b = jembatan ?: return@launch
            runCatching { b.kirimTeks(chat, teks, "") }
            segarkan(chat)
        }
    }

    /**
     * Kirim media dari berkas lokal.
     *
     * `jenis`: gambar | video | audio | dokumen | stiker
     */
    fun kirimMedia(
        jid: String,
        jenis: String,
        berkas: String,
        teks: String,
        balas: Pesan? = null,
        hd: Boolean = false,
        sekaliLihat: Boolean = false,
    ) {
        val b = jembatan ?: return
        scopeKirim.launch {
            runCatching {
                // Pemilih berkas Android memberi `content://...`;
                // Go hanya bisa membaca jalur biasa.
                val jalur = siapkanBerkas(berkas, jenis)
                val balasJson = if (balas != null) {
                    """"balasId":"${esc(balas.id)}","balasPengirim":"${esc(balas.pengirim)}","balasTeks":"${esc(balas.teks)}","""
                } else ""
                // Durasi dibutuhkan pesan suara: tanpa itu penerima
                // menampilkan 0 detik walau isinya bisa diputar.
                // Audio dari galeri juga perlu, bukan hanya rekaman.
                // Video (termasuk video bulat) dan GIF juga memakainya
                // sebagai durasi pemutaran.
                val durasi = if (jenis == "suara" || jenis == "audio" ||
                    jenis == "video" || jenis == "ptv" || jenis == "gif"
                ) durasiDetik(jalur) else 0L
                val konteks = "{$balasJson\"durasi\":$durasi,\"hd\":$hd,\"sekaliLihat\":$sekaliLihat}"
                b.kirimMedia(jid, jenis, jalur, teks, konteks)
            }.onFailure { e ->
                _keadaan.update { it.copy(galat = e.message ?: "gagal mengirim media") }
            }
            muatPesan(jid)
        }
    }

    /** Durasi berkas audio dalam detik, 0 kalau tidak terbaca. */
    private fun durasiDetik(jalur: String): Long {
        val r = android.media.MediaMetadataRetriever()
        return runCatching {
            r.setDataSource(jalur)
            val ms = r.extractMetadata(
                android.media.MediaMetadataRetriever.METADATA_KEY_DURATION,
            )?.toLongOrNull() ?: 0L
            ms / 1000
        }.also { r.release() }.getOrDefault(0L)
    }

    /**
     * Menyalin berkas pilihan pengguna ke folder cache aplikasi.
     *
     * Jalur biasa dikembalikan apa adanya. URI `content://` dibaca
     * lewat ContentResolver lalu ditulis ke cache dengan nama yang
     * aman, supaya Go bisa membukanya dengan `os.ReadFile`.
     */
    private fun siapkanBerkas(berkas: String, jenis: String): String {
        if (!berkas.startsWith("content://")) return berkas
        val ctx = konteksApp ?: error("konteks aplikasi belum siap")
        val uri = android.net.Uri.parse(berkas)

        // Ekstensi HARUS mengikuti jenis berkas sebenarnya, bukan
        // jenis menu yang dipilih. Dulu PNG yang dikirim lewat menu
        // "Gambar" disalin jadi `.jpg`, lalu Go menebak MIME dari
        // ekstensi itu dan mengirim `image/jpeg` untuk isi PNG —
        // penerima gagal membuka gambarnya. Hal yang sama membuat
        // MP3 yang dikirim lewat menu "Suara" berlabel audio/ogg.
        val mime = runCatching { ctx.contentResolver.getType(uri) }.getOrNull()
        val asli = namaBerkas(uri)
        val ext = ekstensiBerkas(mime, asli, jenis)
        val dasar = if (asli.isNotEmpty()) {
            asli.substringBeforeLast('.').ifEmpty { "kirim" }
        } else {
            "kirim"
        }

        // Stiker WAJIB WebP. Galeri hampir selalu memberi PNG/JPG;
        // mengirimnya apa adanya membuat penerima tidak bisa memakai
        // stiker itu. Ubah di sini, sebelum Go membaca berkasnya.
        if (jenis == "stiker" && ext != "webp") {
            val tujuanWebp = java.io.File(ctx.cacheDir, "stiker_${System.currentTimeMillis()}.webp")
            ctx.contentResolver.openInputStream(uri).use { masukan ->
                if (masukan == null) error("berkas tidak bisa dibuka")
                val bmp = gambarStiker(masukan) ?: error("gambar stiker tidak bisa dibaca")
                // try/finally: kalau kompresi melempar, bitmap tetap
                // dilepas (foto besar bisa puluhan MB).
                try {
                    tulisWebp(bmp, tujuanWebp)
                } finally {
                    bmp.recycle()
                }
            }
            return tujuanWebp.absolutePath
        }

        val tujuan = java.io.File(
            ctx.cacheDir,
            "${dasar.filter { it.isLetterOrDigit() || it == '-' || it == '_' }.take(40)}" +
                "_${System.currentTimeMillis()}.$ext",
        )

        ctx.contentResolver.openInputStream(uri).use { masukan ->
            if (masukan == null) error("berkas tidak bisa dibuka")
            tujuan.outputStream().use { keluaran -> masukan.copyTo(keluaran) }
        }
        return tujuan.absolutePath
    }

    /** Nama berkas asli dari ContentResolver, atau "" kalau tak ada. */
    private fun namaBerkas(uri: android.net.Uri): String {
        val ctx = konteksApp ?: return ""
        return runCatching {
            ctx.contentResolver.query(uri, null, null, null, null)?.use { c ->
                val i = c.getColumnIndex(android.provider.OpenableColumns.DISPLAY_NAME)
                if (i >= 0 && c.moveToFirst()) c.getString(i) ?: "" else ""
            } ?: ""
        }.getOrDefault("")
    }

    /**
     * Membaca gambar untuk dijadikan stiker.
     *
     * Ukuran dibatasi lebih dulu (stiker WhatsApp maksimal 512x512)
     * supaya foto kamera 12 MP tidak menghabiskan memori, lalu
     * diperkecil ke sisi terpanjang 512 px dengan rasio tetap.
     */
    private fun gambarStiker(masukan: java.io.InputStream): android.graphics.Bitmap? {
        val mentah = java.io.ByteArrayOutputStream()
        masukan.copyTo(mentah)
        val bytes = mentah.toByteArray()
        val opsi = android.graphics.BitmapFactory.Options().apply { inJustDecodeBounds = true }
        android.graphics.BitmapFactory.decodeByteArray(bytes, 0, bytes.size, opsi)
        if (opsi.outWidth <= 0 || opsi.outHeight <= 0) return null

        // inSampleSize harus pangkat dua. Menghitungnya berulang
        // membuat foto 4000x3000 turun ke ~500 px sebelum diskalakan,
        // jadi memori puncaknya jauh lebih kecil daripada memakai
        // angka tetap 2.
        var sampel = 1
        while (maxOf(opsi.outWidth, opsi.outHeight) / (sampel * 2) >= 512) {
            sampel *= 2
        }
        val bmp = android.graphics.BitmapFactory.decodeByteArray(
            bytes,
            0,
            bytes.size,
            android.graphics.BitmapFactory.Options().apply { inSampleSize = sampel },
        ) ?: return null

        val sisi = maxOf(bmp.width, bmp.height)
        if (sisi <= 512) return bmp
        val skala = 512f / sisi
        val kecil = android.graphics.Bitmap.createScaledBitmap(
            bmp,
            (bmp.width * skala).toInt().coerceAtLeast(1),
            (bmp.height * skala).toInt().coerceAtLeast(1),
            true,
        )
        if (kecil !== bmp) bmp.recycle()
        return kecil
    }

    /**
     * Menulis bitmap sebagai WebP.
     *
     * `CompressFormat.WEBP_LOSSY` baru ada sejak API 30; perangkat
     * minSdk 24 harus memakai `WEBP` lama (yang di API >= 30 sudah
     * deprecated). Keduanya menghasilkan berkas WebP yang sama-sama
     * diterima WhatsApp.
     *
     * Kalau kompresi gagal, berkas setengah jadi dihapus dan galat
     * dilempar: lebih baik pengguna melihat pesan "stiker gagal
     * diubah ke WebP" daripada stiker terkirim sebagai PNG dan
     * ditolak/diabaikan penerima.
     */
    private fun tulisWebp(bmp: android.graphics.Bitmap, tujuan: java.io.File) {
        val berhasil = runCatching {
            tujuan.outputStream().use { keluaran ->
                val format = if (android.os.Build.VERSION.SDK_INT >= 30) {
                    android.graphics.Bitmap.CompressFormat.WEBP_LOSSY
                } else {
                    @Suppress("DEPRECATION")
                    android.graphics.Bitmap.CompressFormat.WEBP
                }
                if (!bmp.compress(format, 90, keluaran)) error("kompresi WebP ditolak")
            }
        }.isSuccess
        if (!berhasil || tujuan.length() == 0L) {
            tujuan.delete()
            throw IllegalStateException("stiker gagal diubah ke WebP")
        }
    }

    /**
     * Ekstensi untuk berkas yang disalin dari `content://`.
     *
     * Urutan: MIME dari ContentResolver dulu (paling akurat), lalu
     * ekstensi nama aslinya, baru tebakan dari jenis menu.
     */
    private fun ekstensiBerkas(mime: String?, nama: String, jenis: String): String {
        val m = (mime ?: "").lowercase()
        // Cabang audio diperiksa LEBIH DULU: "audio/mp4" juga memuat
        // "mp4", dan kalau tidak didahulukan ia salah jadi `.mp4`
        // (video) padahal isinya audio.
        return when {
            m.startsWith("audio/") -> when {
                m.contains("ogg") || m.contains("opus") -> "ogg"
                m.contains("mpeg") || m.contains("mp3") -> "mp3"
                m.contains("m4a") || m.contains("mp4") || m.contains("aac") -> "m4a"
                m.contains("wav") || m.contains("x-wav") -> "wav"
                m.contains("amr") -> "amr"
                else -> ekstensiNama(nama, jenis)
            }
            m.contains("jpeg") || m.contains("jpg") -> "jpg"
            m.contains("png") -> "png"
            m.contains("webp") -> "webp"
            m.contains("gif") -> "gif"
            m.contains("heic") -> "heic"
            m.contains("3gpp") -> "3gp"
            m.contains("mp4") -> "mp4"
            m.contains("pdf") -> "pdf"
            m.contains("zip") -> "zip"
            m.contains("text/plain") -> "txt"
            m.contains("vcard") -> "vcf"
            else -> ekstensiNama(nama, jenis)
        }
    }

    /** Ekstensi dari nama berkas asli; kalau tidak ada, dari jenis menu. */
    private fun ekstensiNama(nama: String, jenis: String): String {
        val ext = nama.substringAfterLast('.', "").lowercase()
        if (ext.isNotEmpty() && ext.length <= 5 && ext.all { it.isLetterOrDigit() }) {
            return ext
        }
        return when (jenis) {
            "gambar" -> "jpg"
            "video" -> "mp4"
            "ptv", "gif" -> "mp4"
            "audio" -> "ogg"
            "suara" -> "m4a"
            "stiker" -> "webp"
            else -> "bin"
        }
    }

    fun kirimLokasi(jid: String, lintang: Double, bujur: Double, teks: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.kirimLokasi(jid, lintang, bujur, teks, "") }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengirim lokasi") }
            muatPesan(jid)
        }
    }

    fun kirimKontak(jid: String, nama: String, nomor: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.kirimKontak(jid, nama, nomor, "") }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengirim kontak") }
            muatPesan(jid)
        }
    }

    fun teruskan(p: Pesan, keJid: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.teruskanPesan(p.chatJid, p.id, keJid) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal meneruskan") }
            muatPesan(p.chatJid)
        }
    }

    fun hapusUntukSemua(jid: String, id: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.hapusUntukSemua(jid, id) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal menghapus") }
            muatPesan(jid)
        }
    }

    /** Kirim indikator "sedang mengetik" (dibatasi tiap 3 detik). */
    fun kirimKetik(jid: String, mengetik: Boolean) {
        val b = jembatan ?: return
        val sekarang = System.currentTimeMillis()
        if (mengetik && sekarang - ketikTerakhir < 3000) return
        ketikTerakhir = sekarang
        scope.launch { runCatching { b.kirimKetik(jid, mengetik) } }
    }

    fun buatPoll(jid: String, pertanyaan: String, pilihan: List<String>, bisaBanyak: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            val daftar = pilihan.joinToString(",") { "\"${esc(it)}\"" }
            runCatching { b.buatPoll(jid, pertanyaan, "[$daftar]", bisaBanyak) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal membuat polling") }
            muatPesan(jid)
        }
    }

    fun pilihPoll(jid: String, id: String, indeks: List<Int>) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.pilihPoll(jid, id, indeks.joinToString(",", "[", "]")) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal memilih") }
            muatPesan(jid)
        }
    }

    fun bukaSekaliLihat(jid: String, id: String) {
        val b = jembatan ?: return
        scope.launch {
            val h = runCatching { json.decodeFromString<HasilSekaliLihat>(b.bukaSekaliLihat(jid, id)) }.getOrNull()
            if (h == null) {
                _keadaan.value = _keadaan.value.copy(galat = "gagal membuka pesan sekali lihat")
                return@launch
            }
            if (h.sebab.isNotEmpty()) {
                _keadaan.value = _keadaan.value.copy(galat = terjemahSebab(h.sebab))
                return@launch
            }
            _keadaan.value = _keadaan.value.copy(
                sekali = SekaliTampil(
                    jid = jid,
                    id = id,
                    jenis = h.jenis,
                    teks = h.teks,
                    berkas = if (h.mediaBerkas.isNotEmpty()) b.mediaPath(h.mediaBerkas) else "",
                    mime = h.mediaMime,
                    nama = h.mediaNama,
                ),
            )
        }
    }

    fun tutupSekaliLihat() {
        val s = _keadaan.value.sekali ?: return
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.tutupSekaliLihat(s.jid, s.id) }
            _keadaan.value = _keadaan.value.copy(sekali = null)
            muatPesan(s.jid)
        }
    }

    fun bintangi(jid: String, id: String, on: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.bintangi(jid, id, on) }
            muatPesan(jid)
        }
    }

    fun reaksi(jid: String, id: String, emoji: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.kirimReaksi(jid, id, emoji) }
            muatPesan(jid)
        }
    }

    fun buangLokal(jid: String, id: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.buangLokal(jid, id) }
            muatPesan(jid)
        }
    }

    /**
     * Unduh berkas media yang sebelumnya hanya tercatat
     * keterangannya (mis. stiker yang datang lewat riwayat).
     *
     * Baris seperti itu punya jenis, MIME, dan ukuran, tetapi
     * `mediaBerkas` kosong — jadi UI menampilkan "belum terunduh".
     * Dulu tidak ada jalan keluar sama sekali: berkasnya memang
     * tidak pernah bisa diunduh karena kunci unduhannya tidak ikut
     * tersimpan. Sekarang Go menyimpan kunci itu, dan fungsi ini
     * memakainya saat pengguna benar-benar meminta.
     */
    fun unduhMedia(jid: String, id: String) {
        val b = jembatan ?: return
        // Tandai sedang diunduh supaya UI bisa menampilkan kemajuan
        // dan pengguna tidak menekan tombolnya berkali-kali.
        _keadaan.update { it.copy(unduhMedia = it.unduhMedia + id) }
        scope.launch {
            val hasil = runCatching { b.unduhMedia(jid, id) }
            _keadaan.update { it.copy(unduhMedia = it.unduhMedia - id) }
            hasil.onFailure {
                _keadaan.update { s ->
                    s.copy(galat = it.message ?: "gagal mengunduh media")
                }
            }
            // Muat ulang supaya gelembungnya langsung berisi berkas
            // yang baru diunduh (Go sudah menempelkannya ke pesan).
            muatPesan(jid)
        }
    }

    /**
     * Pastikan suara stiker bersuara sudah terunduh, lalu kembalikan
     * jalur berkasnya (kosong kalau belum berhasil).
     *
     * Dipakai tombol putar di gelembung stiker. Audio normalnya
     * sudah diunduh bersama stikernya; jalur ini menutup kasus
     * stiker dari riwayat atau unduhan yang sempat gagal.
     */
    suspend fun unduhSuaraStiker(jid: String, id: String): String {
        val b = jembatan ?: return ""
        return runCatching { b.unduhSuaraStiker(jid, id) }
            .map { b.mediaPath(it) }
            .getOrElse {
                _keadaan.update { s -> s.copy(galat = it.message ?: "gagal mengunduh suara stiker") }
                ""
            }
    }

    fun setArsip(jid: String, on: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.setArsip(jid, on) }
            segarkan()
        }
    }

    fun setBisu(jid: String, on: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.setBisu(jid, on) }
            segarkan()
        }
    }

    fun sematChat(jid: String, semat: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.sematkanChat(jid, semat) }
            segarkan()
        }
    }

    // ---------------- Grup ----------------

    fun muatInfoGrup(jid: String) {
        val b = jembatan ?: return
        scope.launch {
            val hasil = runCatching { json.decodeFromString<InfoGrup>(b.infoGrupJSON(jid)) }.getOrNull()
            if (hasil != null) _keadaan.value = _keadaan.value.copy(infoGrup = hasil)
        }
    }

    /** Satu permintaan daftar tag berjalan saja pada satu waktu. */
    private var tagSedangDimuat = false

    /**
     * Anggota grup untuk saran "@sebutan". Dibaca dari basis data (tanpa
     * jaringan), jadi aman dipanggil berkali-kali sambil mengetik.
     */
    fun muatTagGrup(jid: String) {
        val b = jembatan ?: return
        if (tagSedangDimuat) return
        tagSedangDimuat = true
        scope.launch {
            try {
                val hasil = runCatching {
                    json.decodeFromString<List<AnggotaGrup>>(b.daftarTagGrup(jid))
                }.getOrNull()
                if (hasil != null) _keadaan.value = _keadaan.value.copy(anggotaTag = hasil)
            } finally {
                tagSedangDimuat = false
            }
        }
    }

    fun ubahGrup(jid: String, apa: String, nilai: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.ubahGrup(jid, apa, nilai) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah grup") }
            muatInfoGrup(jid)
            segarkan()
        }
    }

    fun ubahPesertaGrup(jid: String, aksi: String, peserta: List<String>) {
        val b = jembatan ?: return
        scope.launch {
            val daftar = peserta.joinToString(",") { "\"${esc(it)}\"" }
            runCatching { b.ubahPesertaGrup(jid, aksi, "[$daftar]") }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah anggota") }
            muatInfoGrup(jid)
        }
    }

    fun buatGrup(nama: String, peserta: List<String>) {
        val b = jembatan ?: return
        scope.launch {
            val daftar = peserta.joinToString(",") { "\"${esc(it)}\"" }
            runCatching { b.buatGrup(nama, "[$daftar]") }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal membuat grup") }
            segarkan()
        }
    }

    fun keluarGrup(jid: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.keluarGrup(jid) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal keluar grup") }
            segarkan()
        }
    }

    fun gabungGrup(tautan: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.gabungGrup(tautan) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal gabung grup") }
            segarkan()
        }
    }

    fun muatMintaGabung(jid: String) = scope.launch {
        val b = jembatan ?: return@launch
        val daftar = runCatching {
            json.decodeFromString<List<MintaGabung>>(b.mintaGabungJSON(jid))
        }.getOrDefault(emptyList())
        _keadaan.value = _keadaan.value.copy(mintaGabung = daftar)
    }

    fun putuskanGabung(jid: String, peserta: List<String>, setuju: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            val daftar = peserta.joinToString(",") { "\"${esc(it)}\"" }
            runCatching { b.putuskanGabung(jid, "[$daftar]", setuju) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        galat = it.message ?: if (setuju) "gagal menyetujui" else "gagal menolak",
                    )
                }
            muatMintaGabung(jid)
            muatInfoGrup(jid)
        }
    }

    fun buatUlangTautan(jid: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.tautanGrup(jid, true) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal membuat ulang tautan") }
            muatInfoGrup(jid)
        }
    }

    // ---------------- Privasi ----------------

    fun muatPrivasi() = scope.launch {
        val b = jembatan ?: return@launch
        val daftar = runCatching {
            json.decodeFromString<List<SetelanPrivasi>>(b.privasiJSON())
        }.getOrDefault(emptyList())
        _keadaan.value = _keadaan.value.copy(privasi = daftar)
    }

    fun setPrivasi(kunci: String, nilai: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.setPrivasi(kunci, nilai) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah privasi") }
            muatPrivasi()
        }
    }

    // ---------------- Unduh otomatis ----------------

    /** Pilihan unduh media masuk: "selalu", "wifi", atau "tidak". */
    fun muatUnduhOtomatis() = scope.launch {
        val b = jembatan ?: return@launch
        val nilai = runCatching { b.unduhOtomatis() }.getOrDefault("selalu")
        _keadaan.value = _keadaan.value.copy(unduhOtomatis = nilai)
    }

    fun setUnduhOtomatis(nilai: String) {
        val b = jembatan ?: return
        // Dipasang dulu supaya tombol langsung terasa ditekan; galat
        // dikembalikan ke nilai lama bila penyimpanan gagal.
        val lama = _keadaan.value.unduhOtomatis
        _keadaan.value = _keadaan.value.copy(unduhOtomatis = nilai)
        scope.launch {
            runCatching { b.setUnduhOtomatis(nilai) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        unduhOtomatis = lama,
                        galat = it.message ?: "gagal menyimpan setelan unduh",
                    )
                }
        }
    }

    /** Android memberi tahu jembatan setiap kali jaringan berubah. */
    fun aturJaringanWifi(aktif: Boolean) {
        val b = jembatan ?: return
        runCatching { b.setJaringanWifi(aktif) }
    }

    /** Internet HP putus; Go mencatatnya untuk jejak /status. */
    fun jaringanHilang() {
        val b = jembatan ?: return
        runCatching { b.jaringanHilang() }
    }

    /**
     * Internet HP tersedia lagi. Dijalankan di [scopeKirim] karena
     * percobaan sambung menunggu jaringan dan tidak boleh menahan
     * antrean tampilan [scope].
     */
    fun jaringanKembali() {
        if (!akanSambung.compareAndSet(false, true)) return
        scopeKirim.launch {
            try {
                val b = jembatan ?: return@launch
                runCatching { b.jaringanKembali() }
            } finally {
                akanSambung.set(false)
            }
        }
    }

    // ---------------- Balasan otomatis AI (R bot) ----------------

    /** Memuat setelan asisten AI dari penyimpanan lokal. */
    fun muatSetelanAI() = scope.launch {
        val b = jembatan ?: return@launch
        runCatching { b.setelanAIJSON() }
            .onSuccess { teks ->
                runCatching { json.decodeFromString<SetelanAsistenAI>(teks) }
                    .onSuccess { ai ->
                        _keadaan.value = _keadaan.value.copy(ai = ai, aiDimuat = true)
                    }
            }
            .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal memuat setelan AI") }
    }

    /** Menyimpan setelan asisten AI; kunci kosong = kunci lama dipakai. */
    fun simpanSetelanAI(
        url: String, model: String, nama: String, gaya: String, status: String,
        kunci: String, pemilik: String, penyedia: String, modelGemini: String,
        modelOpenRouter: String, modelGroq: String,
        kunciGemini: String, kunciOpenRouter: String, kunciGroq: String,
    ) {
        val b = jembatan
        if (b == null) {
            _keadaan.value = _keadaan.value.copy(galat = "mesin belum siap, coba lagi sebentar")
            return
        }
        val ctx = konteksApp
        val kunciBaru = kunci.trim()
        val geminiBaru = kunciGemini.trim()
        val openRouterBaru = kunciOpenRouter.trim()
        val groqBaru = kunciGroq.trim()
        scope.launch {
            // Go memvalidasi dulu (penyedia, alamat Harbor). Kunci baru baru
            // ditulis setelah setelan diterima, supaya penolakan tidak
            // meninggalkan kunci baru yang dipakai dengan alamat lama.
            val hasil = runCatching {
                b.simpanSetelanAI(
                    url, model, nama, gaya, status,
                    if (ctx == null) kunciBaru else "", pemilik, penyedia, modelGemini,
                    modelOpenRouter, modelGroq,
                )
            }
            if (hasil.isFailure) {
                _keadaan.value = _keadaan.value.copy(
                    galat = hasil.exceptionOrNull()?.message ?: "gagal menyimpan setelan AI",
                )
                return@launch
            }
            // Enkripsi Keystore bisa puluhan milidetik; jangan di
            // thread utama. Kalau gagal, jangan diam-diam menyimpan
            // kunci polos di basis data.
            if (ctx != null) {
                val gagal = (kunciBaru.isNotEmpty() && !Rahasia.simpan(ctx, Rahasia.KUNCI_AI, kunciBaru)) ||
                    (geminiBaru.isNotEmpty() && !Rahasia.simpan(ctx, Rahasia.KUNCI_GEMINI, geminiBaru)) ||
                    (openRouterBaru.isNotEmpty() &&
                        !Rahasia.simpan(ctx, Rahasia.KUNCI_OPENROUTER, openRouterBaru)) ||
                    (groqBaru.isNotEmpty() && !Rahasia.simpan(ctx, Rahasia.KUNCI_GROQ, groqBaru))
                if (gagal) {
                    _keadaan.value = _keadaan.value.copy(
                        galat = "Kunci API tidak bisa disimpan aman di perangkat ini",
                    )
                    return@launch
                }
            }
            if (kunciBaru.isNotEmpty()) b.setKunciAI(kunciBaru)
            if (geminiBaru.isNotEmpty()) b.setKunciGemini(geminiBaru)
            if (openRouterBaru.isNotEmpty()) b.setKunciOpenRouter(openRouterBaru)
            if (groqBaru.isNotEmpty()) b.setKunciGroq(groqBaru)
            muatSetelanAI()
        }
    }

    /** Memuat daftar chat yang dibalas otomatis. */
    fun muatBalasOtomatis() = scope.launch {
        val b = jembatan
        if (b == null) {
            _keadaan.value = _keadaan.value.copy(galat = "mesin belum siap, coba lagi sebentar")
            return@launch
        }
        runCatching { b.daftarAutoBalasJSON() }
            .mapCatching { json.decodeFromString<List<String>>(it) }
            // Gagal membaca bukan berarti semua sakelar mati: pertahankan
            // daftar lama supaya UI tidak menampilkan keadaan palsu.
            .onSuccess { daftar -> _keadaan.value = _keadaan.value.copy(balasOtomatis = daftar.toSet()) }
            .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal memuat daftar balasan AI") }
    }

    fun aturBalasOtomatis(jid: String, on: Boolean) {
        val b = jembatan
        if (b == null) {
            _keadaan.value = _keadaan.value.copy(galat = "mesin belum siap, coba lagi sebentar")
            return
        }
        // Diperbarui lebih dulu agar sakelar langsung merespons.
        val lama = _keadaan.value.balasOtomatis
        _keadaan.value = _keadaan.value.copy(
            balasOtomatis = if (on) lama + jid else lama - jid,
        )
        scope.launch {
            runCatching { b.aturAutoBalas(jid, on) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        balasOtomatis = lama,
                        galat = it.message ?: "gagal mengubah balasan AI",
                    )
                }
            muatBalasOtomatis()
        }
    }

    /** Menyalakan/mematikan balasan otomatis untuk banyak chat sekaligus. */
    fun aturBalasOtomatisBanyak(jids: List<String>, on: Boolean) {
        val b = jembatan
        if (b == null) {
            _keadaan.value = _keadaan.value.copy(galat = "mesin belum siap, coba lagi sebentar")
            return
        }
        if (jids.isEmpty()) return
        val lama = _keadaan.value.balasOtomatis
        _keadaan.value = _keadaan.value.copy(
            balasOtomatis = if (on) lama + jids else lama - jids.toSet(),
        )
        scope.launch {
            runCatching { b.aturAutoBalasBanyak(json.encodeToString(jids), on) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        balasOtomatis = lama,
                        galat = it.message ?: "gagal mengubah balasan AI",
                    )
                }
            muatBalasOtomatis()
        }
    }

    // ---------------- Profil & kontak ----------------

    fun muatKontak() = scope.launch {
        val b = jembatan ?: return@launch
        val ks = runCatching { json.decodeFromString<List<Kontak>>(b.daftarKontak()) }
            .getOrDefault(_keadaan.value.kontak)
            .map { it.copy(fotoBerkas = jalurMedia(it.fotoBerkas)) }
        _keadaan.value = _keadaan.value.copy(kontak = ks)
    }

    fun muatProfil() = scope.launch {
        val b = jembatan ?: return@launch
        val p = runCatching { json.decodeFromString<Profil>(b.profilSaya()) }.getOrNull()
        if (p != null) {
            _keadaan.value = _keadaan.value.copy(profil = p.copy(fotoBerkas = jalurMedia(p.fotoBerkas)))
        }
    }

    /**
     * Unduh foto profil satu orang (dipakai untuk pengirim di grup).
     * Hasilnya disimpan di peta terpisah karena orang itu belum tentu
     * punya baris percakapan sendiri.
     */
    fun muatFotoOrang(jid: String) = scope.launch {
        val b = jembatan ?: return@launch
        if (jid.isEmpty() || _keadaan.value.fotoOrang.containsKey(jid)) return@launch
        val berkas = runCatching { b.muatFotoChat(jid) }.getOrNull()
        val jalur = if (berkas.isNullOrEmpty()) "" else b.mediaPath(berkas)
        _keadaan.value = _keadaan.value.copy(
            fotoOrang = _keadaan.value.fotoOrang + (jid to jalur),
        )
    }

    fun simpanKontak(nama: String, nomor: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.simpanKontak(nama, nomor) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal menyimpan kontak") }
            muatKontak()
        }
    }

    /**
     * Menyalin nama dari buku telepon HP ke buku alamat WhatsPett.
     *
     * WhatsApp menampilkan nama dari buku telepon perangkat, bukan
     * push name WhatsApp — karena itu nama di WhatsPett bisa berbeda
     * dari WhatsApp asli kalau buku telepon tidak pernah dibaca.
     * Izin [android.Manifest.permission.READ_CONTACTS] harus sudah
     * diberikan sebelum memanggil ini; kalau belum, fungsi ini tidak
     * melakukan apa pun dan mengembalikan false.
     *
     * Mengembalikan true kalau buku telepon berhasil dibaca dan
     * dikirim ke Go.
     */
    suspend fun imporBukuTelepon(): Boolean = withContext(Dispatchers.IO) {
        val b = jembatan ?: return@withContext false
        val ctx = konteksApp ?: return@withContext false

        if (androidx.core.content.ContextCompat.checkSelfPermission(
                ctx,
                android.Manifest.permission.READ_CONTACTS,
            ) != android.content.pm.PackageManager.PERMISSION_GRANTED
        ) {
            return@withContext false
        }

        val daftar = runCatching { bacaBukuTelepon(ctx) }.getOrElse {
            _keadaan.value = _keadaan.value.copy(galat = "gagal membaca buku telepon")
            return@withContext false
        }
        if (daftar.isEmpty()) return@withContext false

        runCatching { b.imporBukuTelepon(daftar) }
            .onFailure {
                _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal menyalin buku telepon")
                return@withContext false
            }
        muatKontak()
        segarkan()
        true
    }

    /**
     * Membaca ulang buku telepon HP di latar, supaya kontak yang
     * baru disimpan di WhatsApp langsung muncul tanpa memulai ulang
     * aplikasi. Diam saja bila izin kontak belum diberikan.
     */
    fun pindaiBukuTelepon() {
        scope.launch { imporBukuTelepon() }
    }

    /**
     * Membaca seluruh nomor + nama dari buku telepon sebagai JSON.
     *
     * Hanya kontak yang punya nomor yang diambil. Nama diambil dari
     * kolom DISPLAY_NAME, yang sama dengan yang dipakai WhatsApp.
     */
    private fun bacaBukuTelepon(ctx: android.content.Context): String {
        val proyeksi = arrayOf(
            android.provider.ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME,
            android.provider.ContactsContract.CommonDataKinds.Phone.NUMBER,
        )
        val sb = StringBuilder("[")
        var pertama = true
        ctx.contentResolver.query(
            android.provider.ContactsContract.CommonDataKinds.Phone.CONTENT_URI,
            proyeksi,
            null,
            null,
            null,
        )?.use { c ->
            val iNama = c.getColumnIndex(
                android.provider.ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME,
            )
            val iNomor = c.getColumnIndex(
                android.provider.ContactsContract.CommonDataKinds.Phone.NUMBER,
            )
            if (iNama < 0 || iNomor < 0) return@use
            while (c.moveToNext()) {
                val nama = c.getString(iNama) ?: continue
                val nomor = c.getString(iNomor) ?: continue
                if (nama.isEmpty() || nomor.isEmpty()) continue
                if (!pertama) sb.append(',')
                pertama = false
                sb.append("{\"nama\":\"").append(esc(nama))
                    .append("\",\"nomor\":\"").append(esc(nomor)).append("\"}")
            }
        }
        return sb.append(']').toString()
    }

    fun ubahNamaKontak(jid: String, nama: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.ubahNamaKontak(jid, nama) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah nama") }
            // Judul percakapan yang sedang terbuka ikut berganti.
            if (_keadaan.value.terbuka == jid) {
                _keadaan.value = _keadaan.value.copy(judulTerbuka = nama)
            }
            muatKontak()
            segarkan(jid)
        }
    }

    fun blokirKontak(jid: String, blokir: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.blokirKontak(jid, blokir) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah blokir") }
            muatKontak()
        }
    }

    /** Sematkan kontak supaya selalu di atas daftar kontak. */
    fun sematkanKontak(jid: String, semat: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.sematkanKontak(jid, semat) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal menyematkan kontak") }
            muatKontak()
        }
    }

    fun setStatusSaya(teks: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.setStatus(teks) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah status") }
            muatProfil()
        }
    }

    /** Kirim status teks. [warna] ARGB, [font] gaya WhatsApp. */
    fun kirimStatusTeks(teks: String, warna: Long, font: Long) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.kirimStatusTeks(teks, warna, font) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengirim status") }
            muatStatus()
        }
    }

    /** Kirim status gambar/video dari berkas lokal. */
    fun kirimStatusMedia(berkas: String, jenis: String, teks: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching {
                // Pemilih galeri memberi `content://…`; Go hanya
                // bisa membaca jalur biasa.
                b.kirimStatusMedia(siapkanBerkas(berkas, jenis), jenis, teks)
            }.onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengirim status") }
            muatStatus()
        }
    }

    /** Tandai satu pembaruan status sudah ditonton. */
    fun tandaiStatusDibaca(pengirim: String, id: String) {
        val b = jembatan ?: return
        scope.launch { runCatching { b.tandaiStatusDibaca(pengirim, id) } }
    }

    /** Balas satu status; balasan masuk ke percakapan pengirimnya. */
    fun balasStatus(pengirim: String, id: String, teks: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.balasStatus(pengirim, id, teks) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal membalas status") }
        }
    }

    /** Kirim reaksi cepat ke satu status. */
    fun reaksiStatus(pengirim: String, id: String, emoji: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.reaksiStatus(pengirim, id, emoji) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal memberi reaksi") }
        }
    }

    /** Tarik kembali status milik sendiri. */
    fun hapusStatus(id: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.hapusStatus(id) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal menghapus status") }
            muatStatus()
        }
    }

    /** Mengganti nama tampilan (push name) akun ini. */
    fun setNamaSaya(nama: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.setNamaSaya(nama) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah nama") }
            muatProfil()
        }
    }

    /**
     * Meminta HP primer mengunggah potongan riwayat lama.
     *
     * Server tidak menjawab langsung: permintaannya diteruskan ke HP
     * primer, yang kemudian mengunggah riwayatnya. Karena itu hasil
     * fungsi ini hanya "sudah dikirim", bukan "riwayat sudah ada".
     */
    fun mintaRiwayat(chat: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.mintaRiwayat(chat, 50) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal meminta riwayat") }
        }
    }

    /** Mengganti foto profil grup dari berkas gambar. */
    fun setFotoGrup(jid: String, berkas: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.setFotoGrup(jid, berkas) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengubah foto grup") }
            muatInfoGrup(jid)
            segarkan()
        }
    }

    // ---------------- Pencarian & pesan berbintang ----------------

    /**
     * Mencari teks di seluruh percakapan.
     *
     * Hasilnya disimpan di [Keadaan.hasilCari] dan TIDAK memuat
     * pesan sekali lihat — Go yang menegakkan itu, bukan UI.
     */
    fun cariPesan(kueri: String) {
        val b = jembatan ?: return
        val q = kueri.trim()
        // Setiap ketukan membatalkan pencarian sebelumnya. Tanpa ini,
        // mengetik cepat memunculkan kueri lama di antrean jembatan
        // dan hasil yang tampil bisa milik ketukan yang tertinggal.
        pekerjaanCari?.cancel()
        if (q.isEmpty()) {
            _keadaan.value = _keadaan.value.copy(hasilCari = emptyList(), cariKueri = "")
            return
        }
        pekerjaanCari = scope.launch {
            // Jeda singkat: tunggu sampai orang berhenti mengetik.
            delay(220)
            val hasil = runCatching {
                json.decodeFromString<List<Pesan>>(b.cariPesan(q, 100))
            }
            if (hasil.isFailure) {
                _keadaan.value = _keadaan.value.copy(
                    galat = hasil.exceptionOrNull()?.message ?: "pencarian gagal",
                )
                return@launch
            }
            _keadaan.value = _keadaan.value.copy(
                hasilCari = jalanMedia(hasil.getOrDefault(emptyList())),
                cariKueri = q,
            )
        }
    }

    fun bersihkanCari() {
        _keadaan.value = _keadaan.value.copy(hasilCari = emptyList(), cariKueri = "")
    }

    /** Memuat media & tautan satu percakapan untuk layar info. */
    fun muatMedia(jid: String) {
        val b = jembatan ?: return
        _keadaan.update { it.copy(mediaJid = jid, memuatMedia = true) }
        scope.launch {
            val hasil = runCatching {
                json.decodeFromString<List<Pesan>>(b.mediaChat(jid, 500))
            }
            val daftar = hasil.getOrNull()
            _keadaan.update {
                if (it.mediaJid != jid) it
                else it.copy(
                    mediaChat = daftar?.let { ps -> jalanMedia(ps) } ?: it.mediaChat,
                    memuatMedia = false,
                )
            }
        }
    }

    fun bersihkanMedia() {
        _keadaan.update { it.copy(mediaJid = "", mediaChat = emptyList(), memuatMedia = false) }
    }

    /** Memuat pesan yang dibintangi. */
    fun muatBerbintang() {
        val b = jembatan ?: return
        scope.launch {
            val hasil = runCatching {
                json.decodeFromString<List<Pesan>>(b.listBerbintang(200))
            }
            if (hasil.isFailure) return@launch
            _keadaan.value = _keadaan.value.copy(
                berbintang = jalanMedia(hasil.getOrDefault(emptyList())),
            )
        }
    }

    /**
     * Info pesan: siapa saja yang sudah membaca pesan kita di grup.
     * Daftar kosong juga berarti "belum ada yang membaca"; UI
     * membedakannya lewat [Keadaan.infoPesanId] yang tidak kosong.
     */
    fun muatInfoPesan(jid: String, id: String) {
        val b = jembatan ?: return
        _keadaan.value = _keadaan.value.copy(infoPesanId = id, infoPesan = emptyList())
        scope.launch {
            val hasil = runCatching {
                json.decodeFromString<List<TandaTerima>>(b.infoPesan(jid, id))
            }.getOrDefault(emptyList())
            // Abaikan bila pengguna sudah menutup dialog atau pindah pesan.
            if (_keadaan.value.infoPesanId != id) return@launch
            _keadaan.value = _keadaan.value.copy(infoPesan = hasil)
        }
    }

    fun tutupInfoPesan() {
        _keadaan.value = _keadaan.value.copy(infoPesanId = "", infoPesan = emptyList())
    }

    /** Siapa yang menonton status kita; kosong = belum ada/belum termuat. */
    fun muatPenontonStatus(id: String) {
        val b = jembatan ?: return
        // Jangan dikosongkan bila masih status yang sama: penyegaran
        // berkala (tiap ada penonton baru) tidak boleh membuat daftar
        // berkedip.
        _keadaan.update {
            it.copy(
                penontonStatusId = id,
                penontonStatus = if (it.penontonStatusId == id) it.penontonStatus else emptyList(),
                // Selama permintaan berjalan jumlahnya BELUM diketahui.
                // Dulu tidak ada penandanya, jadi lembar penonton yang
                // baru dibuka sempat menampilkan "0"/"Belum ada penonton"
                // padahal daftarnya sedang diambil.
                penontonStatusMemuat = true,
            )
        }
        scope.launch {
            // Sampai DUA percobaan, seperti [muatPesan]: basis data
            // sesekali menolak permintaan yang datang bersamaan.
            // Sebelum ini satu kegagalan sekilas langsung tampil sebagai
            // "0 penonton" dan tidak pernah dicoba lagi.
            var hasil: List<TandaTerima>? = null
            for (percobaan in 1..2) {
                hasil = runCatching {
                    json.decodeFromString<List<TandaTerima>>(b.penontonStatus(id))
                }.getOrNull()
                if (hasil != null) break
                if (percobaan == 1) delay(250)
            }
            if (_keadaan.value.penontonStatusId != id) return@launch
            _keadaan.update {
                it.copy(
                    penontonStatus = hasil ?: it.penontonStatus,
                    penontonStatusMemuat = false,
                )
            }
        }
    }

    fun tutupPenontonStatus() {
        _keadaan.update {
            it.copy(penontonStatusId = "", penontonStatus = emptyList(), penontonStatusMemuat = false)
        }
    }

    /** Memeriksa apakah nomor-nomor ini terdaftar di WhatsApp. */
    fun cekNomor(nomor: String) {
        val b = jembatan ?: return
        scope.launch {
            // Go menerima JSON array nomor, mis. `["6281234"]`.
            val daftar = "[\"${esc(nomor.trim())}\"]"
            val hasil = runCatching {
                json.decodeFromString<List<HasilCekNomor>>(b.cekNomor(daftar))
            }
            if (hasil.isFailure) {
                _keadaan.value = _keadaan.value.copy(
                    galat = hasil.exceptionOrNull()?.message ?: "gagal memeriksa nomor",
                )
                return@launch
            }
            _keadaan.value = _keadaan.value.copy(hasilCek = hasil.getOrDefault(emptyList()))
        }
    }

    // ---------------- Saluran ----------------

    fun muatSaluran() = scope.launch {
        val b = jembatan ?: return@launch
        val hasil = runCatching { json.decodeFromString<List<Saluran>>(b.daftarSaluran()) }
        if (hasil.isFailure) {
            // whatsmeow belum bisa mengurai balasan saluran
            // ("argo decoding is currently broken"). Go sudah
            // menerjemahkannya; kalau ternyata galat lain, pesannya
            // dipakai apa adanya supaya tidak menyesatkan.
            val pesan = hasil.exceptionOrNull()?.message.orEmpty()
            _keadaan.value = _keadaan.value.copy(
                galatSaluran = if (pesan.isNotEmpty()) pesan else
                    "Saluran belum bisa dimuat. Fitur lain tetap jalan.",
            )
            return@launch
        }
        _keadaan.value = _keadaan.value.copy(
            saluran = hasil.getOrDefault(emptyList()),
            galatSaluran = "",
        )
        // Go menyimpan nama + baris chat tiap kanal di atas. Daftar
        // chat dibaca ulang supaya pil Saluran langsung memuatnya,
        // termasuk kanal yang belum pernah mengirim pesan.
        segarkan()
    }

    fun ikutiSaluran(tautan: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.ikutiSaluran(tautan) }
                .onFailure { _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengikuti saluran") }
            muatSaluran()
        }
    }

    // ---------------- Komunitas ----------------

    fun muatKomunitas() = scope.launch {
        val b = jembatan ?: return@launch
        val hasil = runCatching { json.decodeFromString<List<Komunitas>>(b.daftarKomunitas()) }
        if (hasil.isFailure) {
            _keadaan.value = _keadaan.value.copy(
                galat = hasil.exceptionOrNull()?.message ?: "gagal memuat komunitas",
            )
            return@launch
        }
        _keadaan.value = _keadaan.value.copy(komunitas = hasil.getOrDefault(emptyList()))
    }

    fun keluar() {
        val b = jembatan ?: return
        scope.launch { runCatching { b.logout() } }
    }

    fun bersihkanGalat() {
        _keadaan.value = _keadaan.value.copy(galat = null)
    }

    /** Tampilkan pesan galat dari UI (mis. perekam yang gagal siap). */
    fun tampilkanGalat(pesan: String) {
        _keadaan.value = _keadaan.value.copy(galat = pesan)
    }

    // ---------------- Pemuatan data ----------------

    /** Muat pembaruan status (tab Status). */
    fun muatStatus() = scope.launch {
        val b = jembatan ?: return@launch
        val ps = runCatching { json.decodeFromString<List<Pesan>>(b.daftarStatus()) }
            .getOrDefault(emptyList())
        _keadaan.value = _keadaan.value.copy(status = jalanMedia(ps))
        // Lembar penonton yang sedang terbuka ikut disegarkan supaya
        // "dilihat N×" naik tanpa perlu ditutup-buka.
        _keadaan.value.penontonStatusId.takeIf { it.isNotEmpty() }?.let { muatPenontonStatus(it) }
    }

    /** Muat riwayat panggilan (tab Panggilan). */
    fun muatPanggilan() = scope.launch {
        val b = jembatan ?: return@launch
        val ps = runCatching { json.decodeFromString<List<Panggilan>>(b.daftarPanggilan()) }
            .getOrDefault(_keadaan.value.panggilan)
        _keadaan.update { it.copy(panggilan = ps) }
    }

    /**
     * Apakah [a] dan [c] menunjuk orang yang sama?
     *
     * Satu orang bisa punya dua JID (nomor telepon dan LID), dan baris
     * chat bisa memakai salah satunya saja. Perbandingan teks biasa
     * gagal untuk pasangan itu; Go menyimpan peta pasangannya, jadi
     * keputusan diserahkan ke sana.
     */
    fun orangSama(a: String, c: String): Boolean {
        if (a == c) return true
        if (a.isEmpty() || c.isEmpty()) return false
        val b = jembatan ?: return false
        return runCatching { b.orangSama(a, c) }.getOrDefault(false)
    }

    /**
     * JID baris daftar chat yang mewakili [jid]. Baris chat memakai
     * satu bentuk JID saja; kejadian dari Go (mengetik, kehadiran,
     * pesan baru) bisa datang dengan bentuk yang lain.
     */
    fun jidBaris(jid: String): String {
        val chats = _keadaan.value.chats
        chats.firstOrNull { it.jid == jid }?.let { return it.jid }
        return chats.firstOrNull { orangSama(it.jid, jid) }?.jid ?: jid
    }

    /** Muat ulang daftar chat (dan pesan yang sedang terbuka). */
    fun segarkan(jid: String? = null) = scope.launch {
        val b = jembatan ?: return@launch
        val s = _keadaan.value
        val cs = runCatching { json.decodeFromString<List<Chat>>(b.listChats()) }
            .getOrDefault(s.chats)
            .map { it.copy(fotoBerkas = jalurMedia(it.fotoBerkas)) }
        // Daftar chat ditulis lebih dulu dan TIDAK menyentuh `pesan`.
        //
        // Dulu fungsi ini ikut menulis `pesan` memakai cuplikan
        // keadaan yang diambil SEBELUM pemanggilan Go. Akibatnya
        // muncul balapan yang persis seperti keluhan "chat kosong":
        //
        //   1. pesan baru masuk -> onUpdate -> segarkan() mulai,
        //      menyalin keadaan saat itu (terbuka = null, pesan = []);
        //   2. pengguna membuka percakapan -> buka() mengosongkan
        //      `pesan` lalu memuat isinya;
        //   3. muatPesan selesai, isi percakapan tampil;
        //   4. segarkan() yang lama baru selesai dan menulis
        //      `pesan = []` dari cuplikan lamanya -> CHAT KOSONG.
        //
        // Keluar lalu masuk lagi memicu muat baru, jadi isinya
        // muncul kembali. Itulah sebabnya gejalanya "kadang kosong,
        // keluar dulu baru ada".
        //
        // Sekarang pemuatan pesan ditangani muatPesan() yang dijaga
        // nomor generasi, sehingga hasil yang sudah kedaluwarsa tidak
        // pernah bisa menimpa hasil yang lebih baru.
        // `update` dipakai, bukan `value = value.copy(...)`: penulisan
        // daftar chat tidak boleh memakai cuplikan keadaan yang sudah
        // basi, karena bisa mengembalikan `pesan` ke nilai lama.
        _keadaan.update { it.copy(chats = cs) }

        val kini = _keadaan.value
        val jidTerbuka = kini.terbuka
        // Baris chat bisa tersimpan sebagai LID, sedangkan pemberitahuan
        // Go sudah dinormalkan ke nomor telepon orang yang sama. Dulu
        // keduanya dibandingkan sebagai teks, jadi percakapan yang
        // terbuka dianggap "chat lain": pesan barunya tidak dimuat dan
        // lencana belum dibaca tertinggal sampai chat ditutup-buka.
        if (jidTerbuka != null && (jid == null || orangSama(jid, jidTerbuka))) {
            if (jid != null) {
                // Go tidak boleh dipanggil dari utas callback, dan
                // panggilan ini bisa lambat: jalankan di coroutine
                // sendiri supaya pemuatan pesan di bawah tidak menunggu.
                _keadaan.update { st ->
                    st.copy(
                        chats = st.chats.map { c ->
                            if (c.jid == jidTerbuka) c.copy(belumDibaca = 0) else c
                        },
                    )
                }
                scope.launch { runCatching { b.tandaiDibaca(jidTerbuka) } }
            }
            muatPesan(jidTerbuka)
        }

        // Foto profil diunduh menyusul, satu per satu, hanya untuk
        // chat yang belum punya. Unduhannya berjalan di [scopeFoto]
        // supaya tidak menahan antrean kerja utama; penulisan hasilnya
        // tetap kembali ke [scope].
        for (c in cs) {
            if (c.fotoBerkas.isNotEmpty()) continue
            if (!fotoDicoba.add(c.jid)) continue
            val bb = jembatan ?: break
            scopeFoto.launch {
                val berkas = runCatching { bb.muatFotoChat(c.jid) }.getOrNull()
                if (berkas.isNullOrEmpty()) return@launch
                scope.launch {
                    _keadaan.update { s ->
                        s.copy(
                            chats = s.chats.map {
                                if (it.jid == c.jid) it.copy(fotoBerkas = bb.mediaPath(berkas)) else it
                            },
                        )
                    }
                }
            }
        }
    }

    /**
     * Penjaga urutan pemuatan pesan (lihat [PenjagaMuat]).
     *
     * Memastikan hasil pemuatan yang lebih lama tidak pernah menimpa
     * hasil yang lebih baru, dan bahwa galat dari permintaan yang
     * sudah tergantikan tidak dilaporkan.
     */
    private val penjagaMuat = PenjagaMuat()

    private fun muatPesan(jid: String) = scope.launch {
        val b = jembatan
        if (b == null) {
            _keadaan.update { it.copy(memuatPesan = false) }
            return@launch
        }
        val gen = penjagaMuat.mulai()

        // Sampai DUA percobaan. Basis data sesekali menolak permintaan
        // karena sedang sibuk (satu koneksi dipakai bergantian); dulu
        // kegagalan sekilas itu langsung diperlakukan sebagai
        // "percakapan kosong". Percobaan kedua hampir selalu berhasil,
        // jadi pengguna tidak perlu keluar-masuk chat untuk melihat
        // isinya.
        var ps: List<Pesan>? = null
        var galatTerakhir: String? = null
        for (percobaan in 1..2) {
            val hasil = runCatching { json.decodeFromString<List<Pesan>>(b.listMessages(jid, 300)) }
            ps = hasil.getOrNull()
            if (ps != null) break
            galatTerakhir = hasil.exceptionOrNull()?.message ?: "gagal memuat pesan"
            if (percobaan == 1) delay(250)
        }

        // Gagal membaca BUKAN berarti percakapan kosong: isi yang
        // sudah tampil dipertahankan dan galatnya dilaporkan.
        if (ps == null) {
            if (penjagaMuat.galatMasihRelevan(gen)) {
                val pesan = galatTerakhir ?: "gagal memuat pesan"
                _keadaan.update { s ->
                    if (s.terbuka != jid) s
                    else s.copy(memuatPesan = false, galat = pesan)
                }
            }
            return@launch
        }
        // Hasil yang lebih lama tidak boleh menimpa hasil yang lebih
        // baru. Tetapi hasil lama TETAP dipakai kalau belum ada hasil
        // yang berhasil sama sekali — kalau tidak, satu permintaan
        // yang gagal bisa membuat percakapan kosong selamanya.
        if (!penjagaMuat.bolehPakai(gen)) return@launch
        val sudah = jalanMedia(ps)
        _keadaan.update { s ->
            // Diperiksa ULANG di dalam update: antara pemeriksaan di
            // atas dan penulisan ini, pengguna bisa saja sudah
            // menutup atau berpindah percakapan.
            if (s.terbuka != jid) s
            else s.copy(pesan = sudah, memuatPesan = false)
        }
        riwayatHabis.remove(jid)
        // Spanduk sematan ikut disegarkan di sini supaya [onUpdate]
        // (yang memanggil muatPesan) juga memperbarui sematan baru
        // dari perangkat lain.
        muatSemat(jid)
    }

    /** JID yang riwayat lamanya sudah habis dimuat. */
    private val riwayatHabis = java.util.Collections.synchronizedSet(mutableSetOf<String>())

    /**
     * Memuat potongan riwayat yang lebih lama dari pesan tertua yang
     * sudah tampil, dipanggil saat daftar pesan digulir ke paling atas.
     */
    fun muatPesanLama(jid: String) = scope.launch {
        val b = jembatan ?: return@launch
        val kini = _keadaan.value
        if (kini.terbuka != jid || kini.memuatPesan) return@launch
        // Kurang dari satu halaman penuh berarti sudah tidak ada sisa.
        if (kini.pesan.size < 300 || jid in riwayatHabis) return@launch
        val tertua = kini.pesan.minWithOrNull(
            compareBy<Pesan>({ it.waktu }, { it.id })
        ) ?: return@launch
        val hasil = runCatching {
            json.decodeFromString<List<Pesan>>(
                b.listMessagesSebelum(jid, 100, tertua.waktu, tertua.id)
            )
        }.getOrNull() ?: return@launch
        if (hasil.isEmpty()) {
            riwayatHabis.add(jid)
            return@launch
        }
        val sudah = jalanMedia(hasil)
        _keadaan.update { s ->
            if (s.terbuka != jid) s
            else {
                // Dibuang yang sudah ada supaya pesan tidak berlipat
                // bila ada pesan baru masuk saat potongan ini dimuat.
                val ada = s.pesan.mapTo(HashSet()) { it.id }
                s.copy(pesan = sudah.filter { it.id !in ada } + s.pesan)
            }
        }
    }

    /** Memuat pesan yang tersemat di percakapan, bila ada. */
    private fun muatSemat(jid: String) = scope.launch {
        val b = jembatan ?: return@launch
        val hasil = runCatching {
            json.decodeFromString<List<Pesan>>(b.pesanTersemat(jid))
        }.getOrNull()
        _keadaan.update { s ->
            if (s.terbuka != jid) s else s.copy(semat = hasil.orEmpty())
        }
    }

    /** Menyematkan atau melepas sematan sebuah pesan. */
    fun sematkanPesan(jid: String, id: String, semat: Boolean) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.sematkanPesan(jid, id, semat) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal menyematkan")
                }
            muatPesan(jid)
        }
    }

    /**
     * Menulis seluruh percakapan ke berkas cache lalu menandainya
     * siap dibagikan. UI yang membuka lembar "bagikan".
     */
    fun eksporChat(jid: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching {
                val isi = b.eksporChat(jid)
                val ctx = konteksApp ?: error("konteks aplikasi belum siap")
                val aman = jid.replace(Regex("[^A-Za-z0-9]+"), "_")
                val f = java.io.File(
                    ctx.cacheDir,
                    "ekspor_${aman}_${System.currentTimeMillis()}.txt",
                )
                f.writeText(isi)
                _keadaan.value = _keadaan.value.copy(eksporBerkas = f.absolutePath)
            }.onFailure {
                _keadaan.value = _keadaan.value.copy(galat = it.message ?: "gagal mengekspor chat")
            }
        }
    }

    /** Dipanggil UI setelah lembar bagikan dibuka. */
    fun selesaiEkspor() {
        _keadaan.update { it.copy(eksporBerkas = "") }
    }

    /**
     * Menghapus percakapan dari daftar chat LOKAL beserta isinya.
     * Tidak ada yang dikirim ke WhatsApp, jadi percakapan tetap ada
     * di HP primer.
     */
    fun hapusChat(jid: String) = hapusChatBanyak(listOf(jid))

    /**
     * Menghapus beberapa percakapan sekaligus dalam satu transaksi.
     * Sama seperti [hapusChat]: lokal saja, HP primer tidak tersentuh.
     */
    fun hapusChatBanyak(jids: List<String>) {
        val b = jembatan ?: return
        if (jids.isEmpty()) return
        scope.launch {
            val arr = jids.joinToString(",", "[", "]") { "\"${esc(it)}\"" }
            runCatching { b.hapusChatBanyak(arr) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        galat = it.message ?: "gagal menghapus chat",
                    )
                }
            // Kalau salah satu percakapan yang dihapus sedang terbuka,
            // tutup dulu.
            _keadaan.update { s ->
                if (s.terbuka == null || s.terbuka !in jids) s
                else s.copy(
                    terbuka = null,
                    judulTerbuka = "",
                    pesan = emptyList(),
                    memuatPesan = false,
                    semat = emptyList(),
                    infoPesanId = "",
                    infoPesan = emptyList(),
                )
            }
            segarkan()
        }
    }

    /**
     * Membuang seluruh pesan sebuah percakapan LOKAL tetapi
     * mempertahankan barisnya di daftar chat (jadi kosong), seperti
     * "Bersihkan chat" di WhatsApp. HP primer tidak terpengaruh.
     */
    fun bersihkanChat(jid: String) {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.bersihkanChat(jid) }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        galat = it.message ?: "gagal membersihkan chat",
                    )
                }
            _keadaan.update { s ->
                if (s.terbuka != jid) s
                else s.copy(
                    pesan = emptyList(),
                    semat = emptyList(),
                    infoPesanId = "",
                    infoPesan = emptyList(),
                )
            }
            segarkan()
        }
    }

    /**
     * Membuang seluruh pesan SEMUA percakapan LOKAL tetapi baris chat
     * (orang/grup) tetap ada di daftar chat. HP primer tidak terpengaruh.
     */
    fun bersihkanSemuaChat() {
        val b = jembatan ?: return
        scope.launch {
            runCatching { b.bersihkanSemuaChat() }
                .onFailure {
                    _keadaan.value = _keadaan.value.copy(
                        galat = it.message ?: "gagal membersihkan semua chat",
                    )
                }
            _keadaan.update { s ->
                if (s.terbuka == null) s
                else s.copy(
                    pesan = emptyList(),
                    semat = emptyList(),
                    infoPesanId = "",
                    infoPesan = emptyList(),
                )
            }
            segarkan()
        }
    }

    /** Ubah nama berkas media di database jadi jalur penuh. */
    private fun jalanMedia(ps: List<Pesan>): List<Pesan> {
        val b = jembatan ?: return ps
        return ps.map {
            when {
                it.mediaBerkas.isEmpty() && it.audioStiker.isEmpty() -> it
                else -> it.copy(
                    mediaBerkas = if (it.mediaBerkas.isEmpty()) "" else b.mediaPath(it.mediaBerkas),
                    audioStiker = if (it.audioStiker.isEmpty()) "" else b.mediaPath(it.audioStiker),
                )
            }
        }
    }

    /** Nama berkas foto profil → jalur penuh, atau "" kalau kosong. */
    private fun jalurMedia(berkas: String): String {
        if (berkas.isEmpty()) return ""
        return jembatan?.mediaPath(berkas) ?: ""
    }

    private fun terjemahSebab(s: String) = when (s) {
        "tidak-ada" -> "Pesan tidak ditemukan"
        "bukan-sekali-lihat" -> "Ini bukan pesan sekali lihat"
        "sudah-dibuka" -> "Pesan ini sudah pernah dibuka"
        "isi-tidak-pernah-sampai" -> "Isinya tidak bisa diambil (tidak pernah sampai ke perangkat ini)"
        else -> s
    }

    /** Escape minimal untuk menyisipkan teks ke JSON. */
    private fun esc(s: String): String = buildString(s.length + 8) {
        for (c in s) {
            when (c) {
                '"' -> append("\\\"")
                '\\' -> append("\\\\")
                '\n' -> append("\\n")
                '\r' -> append("\\r")
                '\t' -> append("\\t")
                else -> if (c < ' ') append("\\u%04x".format(c.code)) else append(c)
            }
        }
    }

    // ---------------- Listener dari Go ----------------

    // Semua callback datang dari thread Go. Pekerjaannya diserahkan ke
    // [scope] (satu antrean) supaya penulisan keadaan tidak bertumpuk
    // dengan pemuatan dari coroutine UI.

    override fun onQR(code: String) {
        scope.launch { _keadaan.update { it.copy(qr = code) } }
    }

    override fun onConnected(jid: String) {
        scope.launch {
            _keadaan.update { s ->
                s.copy(
                    tersambung = true,
                    tertaut = true,
                    qr = null,
                    saya = jid.ifEmpty { s.saya },
                )
            }
            val b = jembatan
            if (b != null) runCatching { b.setOnline(true) }
            segarkan()
            muatProfil()
            muatStatus()
            muatPanggilan()
        }
    }

    override fun onDisconnected(reason: String) {
        // "tertaut" TIDAK diubah di sini. Sesi masih sah, hanya
        // sambungannya putus; UI menampilkan "menyambung…" lewat
        // flag tersambung. Yang mengakhiri sesi hanya onError
        // untuk penolakan server (lihat di bawah).
        scope.launch { _keadaan.update { it.copy(tersambung = false) } }
    }

    override fun onError(msg: String) {
        // Penolakan server (mis. stream:error 516) meninggalkan
        // Store.ID sudah terisi padahal sesinya tidak sah. Kalau
        // "tertaut" dibiarkan true, UI menampilkan Beranda dan
        // pengguna mengira berhasil — padahal tiap percobaan baru
        // menambah hitungan di akun yang sedang ditolak.
        //
        // "perangkat keluar" (events.LoggedOut) juga mengakhiri sesi:
        // server/HP primer mencabut tautan. Karena tertaut kini tidak
        // lagi bergantung connected(), tanpa ini UI akan menetap di
        // Beranda walau sesinya sudah hilang.
        val ditolak = msg.contains("516") || msg.contains("ditolak server") ||
            msg.contains("perangkat keluar")
        scope.launch {
            _keadaan.update { s ->
                s.copy(
                    galat = msg,
                    tersambung = if (ditolak) false else s.tersambung,
                    tertaut = if (ditolak) false else s.tertaut,
                )
            }
        }
    }

    override fun onUpdate(jid: String) {
        // Status punya jalur muat sendiri; tidak menyentuh chat.
        if (jid == "status@broadcast") {
            muatStatus()
            return
        }
        // Pesan yang masuk di percakapan yang sedang terbuka tidak
        // boleh meninggalkan lencana belum dibaca. Pencocokan JID-nya
        // dilakukan di segarkan(), karena di sana Go boleh dipanggil
        // (bandingkan [orangSama]).
        // Kejadian panggilan memakai jid kosong: muat riwayat lagi
        // supaya tab Panggilan ikut berubah saat masih terbuka.
        if (jid.isEmpty()) muatPanggilan()
        segarkan(jid)
    }

    override fun onKetik(jid: String, pengirim: String, sedang: Boolean) {
        scope.launch {
            // Kunci indikator memakai JID baris chat, bukan JID mentah
            // dari Go: satu orang bisa datang sebagai LID sementara
            // barisnya tersimpan sebagai nomor (atau sebaliknya).
            val kunci = jidBaris(jid)
            ketikJobs.remove(kunci)?.cancel()
            if (!sedang) {
                hapusKetik(kunci)
                return@launch
            }
            // Go sudah mengirim NAMA kalau orangnya dikenal, dan JID
            // mentah kalau belum. JID saja yang perlu dirapikan.
            val nama = when {
                pengirim.isEmpty() -> ""
                pengirim.contains('@') -> pengirim.substringBefore('@').substringBefore(':')
                else -> pengirim
            }
            _keadaan.update { s ->
                val baru = s.ketik + (kunci to nama)
                if (baru != s.ketik) s.copy(ketik = baru) else s
            }
            // WhatsApp tidak selalu mengirim "berhenti mengetik".
            // Bersihkan sendiri setelah 8 detik tanpa pembaruan.
            ketikJobs[kunci] = scope.launch {
                delay(8000)
                hapusKetik(kunci)
                ketikJobs.remove(kunci)
            }
        }
    }

    private fun hapusKetik(jid: String) {
        _keadaan.update { s -> if (jid in s.ketik) s.copy(ketik = s.ketik - jid) else s }
    }

    override fun onKehadiran(jid: String, online: Boolean) {
        scope.launch {
            val kunci = jidBaris(jid)
            _keadaan.update { s ->
                val baru = if (online) s.online + kunci else s.online - kunci
                if (baru != s.online) s.copy(online = baru) else s
            }
        }
    }

    override fun onPesanBaru(
        chat: String,
        pengirim: String,
        nama: String,
        teks: String,
        sekaliLihat: Boolean,
    ) {
        val ctx = konteksApp ?: return
        scope.launch {
            // Samakan dengan JID baris chat supaya pemeriksaan "chat ini
            // sedang terbuka / dibisukan" di Notifikasi tidak meleset
            // saat Go mengirim bentuk JID yang lain (LID vs nomor).
            val baris = jidBaris(chat)
            val grup = baris.endsWith("@g.us")
            val barisChat = _keadaan.value.chats.firstOrNull { it.jid == baris }
            val judul: String
            val isi: String
            if (grup) {
                var namaGrup = barisChat?.nama
                if (namaGrup.isNullOrEmpty()) {
                    // Daftar chat belum termuat (mis. aplikasi baru
                    // dihidupkan dari notifikasi): tanya Go langsung
                    // supaya judul memakai nama grup, bukan "Grup".
                    namaGrup = jembatan?.let { b ->
                        runCatching { json.decodeFromString<List<Chat>>(b.listChats()) }
                            .getOrNull()?.firstOrNull { it.jid == baris }?.nama
                    }
                }
                judul = namaGrup?.takeIf { it.isNotEmpty() } ?: "Grup"
                isi = if (nama.isNotEmpty()) "$nama: $teks" else teks
            } else {
                // Judul 1:1 mengikuti daftar chat (nama kontak, atau
                // nomor telepon kalau belum disimpan) — bukan push name.
                judul = (barisChat?.nama ?: nama)
                    .ifEmpty { nomorIndah(barisChat?.nomor ?: baris) }
                isi = teks
            }
            // Foto pengirim diambil dari buku kontak supaya tiap baris
            // notifikasi bergambar seperti WhatsApp.
            val fotoPengirim = _keadaan.value.kontak
                .firstOrNull { orangSama(it.jid, pengirim) }?.fotoBerkas.orEmpty()
            Notifikasi.perlihatkan(
                ctx, baris, judul, isi, sekaliLihat,
                pengirim = nama,
                grup = grup,
                fotoChat = barisChat?.fotoBerkas.orEmpty(),
                fotoPengirim = fotoPengirim,
                jumlah = barisChat?.belumDibaca ?: 0,
            )
        }
    }

    /** Menandai chat sudah dibaca dari tombol notifikasi. */
    fun tandaiDibacaChat(chat: String) = scope.launch {
        val b = jembatan ?: return@launch
        runCatching { b.tandaiDibaca(jidBaris(chat)) }
    }
}
