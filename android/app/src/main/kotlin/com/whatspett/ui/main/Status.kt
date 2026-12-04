package com.whatspett.ui.main

// Tab Status: pemutar status, pembuat status, dan latar warna.
// Dipisah dari MainScreen.kt supaya berkas itu tidak terus membengkak;
// isinya tidak diubah, hanya dipindah apa adanya.

import android.content.ContentValues
import android.content.ClipData
import android.content.Context
import android.content.res.Resources
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Canvas
import android.graphics.LinearGradient
import android.graphics.Matrix
import android.graphics.Paint
import android.graphics.Shader
import android.graphics.SurfaceTexture
import android.media.MediaMetadataRetriever
import android.media.MediaPlayer
import android.media.MediaRecorder
import android.graphics.ImageDecoder
import android.graphics.drawable.AnimatedImageDrawable
import android.graphics.drawable.Drawable
import android.os.Build
import android.os.Environment
import android.provider.MediaStore
import android.util.LruCache
import android.view.Surface
import android.view.TextureView
import android.widget.ImageView
import android.widget.Toast
import android.widget.VideoView
import androidx.activity.compose.BackHandler
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.scrollBy
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.gestures.detectTransformGestures
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.gestures.detectVerticalDragGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.ime
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.layout.union
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.pager.HorizontalPager
import androidx.compose.foundation.pager.rememberPagerState
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items as gridItems
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.ExitToApp
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material.icons.filled.Lock
import androidx.compose.material.icons.filled.MoreVert
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.Person
import androidx.compose.material.icons.filled.Phone
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.Share
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.snapshotFlow
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.RoundRect
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.geometry.toRect
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.Outline
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.graphics.vector.path
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.input.pointer.positionChange
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.LocalClipboard
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.TextRange
import androidx.compose.ui.text.font.FontStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.core.content.ContextCompat
import androidx.core.content.FileProvider
import androidx.navigation3.runtime.NavKey
import com.google.zxing.BarcodeFormat
import com.google.zxing.MultiFormatWriter
import com.whatspett.R
import com.whatspett.Notifikasi
import com.whatspett.bridge.AnggotaGrup
import com.whatspett.bridge.CadanganInfo
import com.whatspett.bridge.Chat
import com.whatspett.bridge.HasilCekNomor
import com.whatspett.bridge.InfoGrup
import com.whatspett.bridge.Keadaan
import com.whatspett.bridge.Komunitas
import com.whatspett.bridge.Kontak
import com.whatspett.bridge.MintaGabung
import com.whatspett.bridge.Pesan
import com.whatspett.bridge.Panggilan
import com.whatspett.bridge.Poll
import com.whatspett.bridge.Pratinjau
import com.whatspett.bridge.Saluran
import com.whatspett.bridge.Sebutan
import com.whatspett.bridge.SekaliTampil
import com.whatspett.ui.chat.PanelEkspresi
import com.whatspett.ui.kamera.KameraCepat
import com.whatspett.ui.kamera.PerekamBulat
import com.whatspett.ui.status.Pembaruan
import com.whatspett.bridge.SetelanPrivasi
import com.whatspett.bridge.Whatspett
import com.whatspett.ui.theme.LocalGelembung
import com.whatspett.ui.theme.W_Badge
import com.whatspett.ui.theme.W_Bahaya
import com.whatspett.ui.theme.W_Garis
import com.whatspett.ui.theme.W_Kaca
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_LangitTua
import com.whatspett.ui.theme.W_OnLine
import com.whatspett.ui.theme.W_Padat
import com.whatspett.ui.theme.W_PadatNaik
import com.whatspett.ui.theme.W_Pil
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import java.io.File
import java.text.SimpleDateFormat
import java.util.Calendar
import java.util.Date
import java.util.Locale
import kotlin.math.abs
import kotlin.math.roundToInt
import kotlin.math.sin

@Composable
internal fun TabStatus(
    k: Keadaan,
    onMuatStatus: () -> Unit,
    onKirimStatusTeks: (String, Long, Long) -> Unit,
    onKirimStatusMedia: (String, String, String) -> Unit,
    onTandaiStatusDibaca: (String, String) -> Unit,
    onBalasStatus: (String, String, String) -> Unit,
    onReaksiStatus: (String, String, String) -> Unit,
    onHapusStatus: (String) -> Unit,
    onMuatPenontonStatus: (String) -> Unit,
    onTutupPenontonStatus: () -> Unit,
    onMuatPrivasi: () -> Unit,
    onSetPrivasi: (String, String) -> Unit,
    onKirimTeks: (String, String) -> Unit,
    onMuatSaluran: () -> Unit,
    onIkutiSaluran: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    LaunchedEffect(Unit) { onMuatStatus() }

    // Satu kelompok per orang, urut lama->baru supaya pemutar bisa
    // berjalan maju seperti WhatsApp.
    val grup = remember(k.status) {
        k.status.groupBy { it.pengirim.ifBlank { it.chatJid } }
            .map { (jid, isi) ->
                val urut = isi.sortedBy { it.waktu }
                GrupStatus(
                    jid = jid,
                    nama = urut.last().nama.ifBlank {
                        // LID tanpa nama tampil sebagai deretan angka;
                        // sebut apa adanya di tab Status.
                        if (jid.endsWith("@lid")) "Kontak tak dikenal" else judulChat(jid, "")
                    },
                    daftar = urut,
                )
            }
    }
    val saya = remember(grup) { grup.filter { g -> g.daftar.any { it.dariSaya } } }
    // Kartu milik orang lain tidak boleh memuat status sendiri.
    // Urutannya sama dengan daftar kartu (belum dilihat dulu, lalu
    // terbaru), supaya geser kiri di pemutar mengikuti urutan yang
    // tampak di layar.
    val grupOrang = remember(grup) {
        grup.filter { g -> g.daftar.none { it.dariSaya } }
            .sortedWith(
                compareByDescending<GrupStatus> { it.adaBaru }
                    .thenByDescending { it.terakhir.waktu },
            )
    }
    val statusSaya = remember(k.status) { k.status.filter { it.dariSaya } }
    // Foto profil per pengirim untuk kartu & pemutar status. Dulu
    // Parameter foto diisi "" sehingga semua avatar status kosong.
    val fotoOrang = remember(k.chats, k.kontak, k.fotoOrang) {
        buildMap {
            k.chats.forEach {
                if (it.fotoBerkas.isNotEmpty()) {
                    put(it.jid, it.fotoBerkas)
                    if (it.nama.isNotBlank()) put(it.nama, it.fotoBerkas)
                }
            }
            k.kontak.forEach {
                if (it.fotoBerkas.isNotEmpty()) {
                    put(it.jid, it.fotoBerkas)
                    if (it.nama.isNotBlank()) put(it.nama, it.fotoBerkas)
                }
            }
            k.fotoOrang.forEach { (j, f) -> if (f.isNotEmpty()) put(j, f) }
        }
    }

    var buka by remember { mutableStateOf(false) }
    var putar by remember { mutableStateOf<List<GrupStatus>>(emptyList()) }
    var awalOrang by remember { mutableIntStateOf(0) }
    var mulai by remember { mutableIntStateOf(0) }
    var buat by remember { mutableStateOf(false) }
    var menuStatus by remember { mutableStateOf(false) }
    var privasiStatus by remember { mutableStateOf(false) }

    // Tampilan "Pembaruan": kartu status mendatar + daftar saluran,
    // seperti WhatsApp. Dialog buat-status dan pemutar status tetap
    // dipegang layar ini supaya state-nya tidak ikut hilang.
    Box(modifier.fillMaxSize()) {
        Pembaruan(
            status = k.status.filter { !it.dariSaya },
            saluran = k.saluran,
            galatSaluran = k.galatSaluran,
            namaSaya = k.profil?.nama?.ifEmpty { "Saya" } ?: "Saya",
            fotoSaya = k.profil?.fotoBerkas ?: "",
            statusSaya = statusSaya,
            fotoOrang = fotoOrang,
            onBuatStatus = {
                val s = saya.firstOrNull()
                if (s == null) buat = true else {
                    putar = listOf(s)
                    awalOrang = 0
                    mulai = 0
                    buka = true
                }
            },
            onBukaStatus = { daftar, i ->
                val p = daftar.getOrNull(i) ?: daftar.firstOrNull()
                val jid = p?.pengirim?.ifBlank { p.chatJid }
                val g = jid?.let { j -> grup.firstOrNull { it.jid == j } }
                if (g != null) {
                    // Status sendiri diputar terpisah; yang lain berurutan
                    // supaya geser kiri bisa lanjut ke orang berikutnya.
                    putar = if (g.daftar.any { it.dariSaya }) listOf(g) else grupOrang
                    awalOrang = if (putar.size == 1) 0
                        else grupOrang.indexOfFirst { it.jid == g.jid }.coerceAtLeast(0)
                    mulai = i
                    buka = true
                }
            },
            onMenu = { menuStatus = true },
            onIkutiSaluran = onIkutiSaluran,
            onSegarkanSaluran = onMuatSaluran,
            belumDibacaSaluran = remember(k.chats) {
                k.chats.filter { it.jid.endsWith("@newsletter") }
                    .associate { it.jid to it.belumDibaca }
            },
            modifier = Modifier.fillMaxSize(),
        )
        // Menu dipasang di sudut kepala supaya muncul dekat tombol ⋮,
        // bukan di pojok layar.
        Box(Modifier.align(Alignment.TopEnd).padding(top = 4.dp, end = 4.dp)) {
            MenuTema(expanded = menuStatus, onDismissRequest = { menuStatus = false }) {
                DropdownMenuItem(
                    text = { Text("Privasi status") },
                    onClick = { menuStatus = false; onMuatPrivasi(); privasiStatus = true },
                )
                DropdownMenuItem(
                    text = { Text("Segarkan") },
                    onClick = { menuStatus = false; onMuatStatus() },
                )
            }
        }
    }

    if (privasiStatus) {
        DialogPrivasiStatus(
            daftar = k.privasi,
            onUbah = onSetPrivasi,
            onTutup = { privasiStatus = false },
        )
    }

    if (buat) {
        DialogBuatStatus(
            onTutup = { buat = false },
            onKirimTeks = { t, w, f -> buat = false; onKirimStatusTeks(t, w, f) },
            onKirimMedia = { u, j, t -> buat = false; onKirimStatusMedia(u, j, t) },
        )
    }

    if (buka && putar.isNotEmpty()) {
        StatusPenuh(
            semua = putar,
            awalOrang = awalOrang,
            mulai = mulai,
            k = k,
            fotoOrang = fotoOrang,
            onTutup = { buka = false },
            onDilihat = { p -> if (!p.dibaca) onTandaiStatusDibaca(p.pengirim, p.id) },
            onBalas = onBalasStatus,
            onReaksi = onReaksiStatus,
            onHapus = onHapusStatus,
            onMuatPenonton = onMuatPenontonStatus,
            onTutupPenonton = onTutupPenontonStatus,
            onKirimTeks = onKirimTeks,
        )
    }
}

/**
 * Dialog privasi khusus status. whatsmeow hanya punya tombol
 * all/contacts/contact_blacklist/none untuk status — tidak ada API
 * untuk menyunting daftar "kecuali/hanya", jadi pilihan itu tidak
 * dipalsukan di sini.
 */
@Composable
private fun DialogPrivasiStatus(
    daftar: List<SetelanPrivasi>,
    onUbah: (String, String) -> Unit,
    onTutup: () -> Unit,
) {
    val baris = daftar.firstOrNull { it.kunci == "status" }
    val aktif = baris?.nilai ?: ""
    val pilihan = listOf(
        "all" to "Semua orang",
        "contacts" to "Kontak saya",
        "none" to "Tidak ada",
    )
    AlertDialog(
        onDismissRequest = onTutup,
        containerColor = W_Padat,
        shape = RoundedCornerShape(22.dp),
        title = { Text("Privasi status", color = W_Teks) },
        text = {
            Column {
                Text(
                    "Siapa yang bisa melihat status saya.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksKedua,
                )
                if (baris == null) {
                    Text(
                        "Memuat pengaturan…",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksRedup,
                        modifier = Modifier.padding(vertical = 10.dp),
                    )
                }
                pilihan.forEach { (nilai, label) ->
                    Row(
                        Modifier.fillMaxWidth()
                            .clip(RoundedCornerShape(12.dp))
                            .clickable { onUbah("status", nilai) }
                            .padding(vertical = 4.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        RadioButton(selected = aktif == nilai, onClick = { onUbah("status", nilai) })
                        Text(label, style = MaterialTheme.typography.bodyMedium, color = W_Teks)
                    }
                }
                if (aktif == "contact_blacklist") {
                    Text(
                        "Saat ini: semua kontak kecuali beberapa orang. Daftar pengecualian diatur dari WhatsApp.",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                        modifier = Modifier.padding(top = 6.dp),
                    )
                }
                Text(
                    "Pilihan \"kecuali…\" dan \"hanya…\" belum bisa diatur dari sini karena daftar namanya dikelola WhatsApp.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                    modifier = Modifier.padding(top = 10.dp),
                )
            }
        },
        confirmButton = {
            TextButton(onClick = onTutup) { Text("Tutup", color = W_Langit) }
        },
    )
}

/** Satu orang beserta seluruh pembaruan statusnya, urut lama->baru. */
internal class GrupStatus(
    val jid: String,
    val nama: String,
    val daftar: List<Pesan>,
) {
    val adaBaru: Boolean get() = daftar.any { !it.dibaca }
    val terakhir: Pesan get() = daftar.last()
}


/**
 * Pemutar status layar penuh (jendela dialog sendiri, jadi menutupi
 * seluruh aplikasi termasuk bilah tab).
 *
 * Ketuk kanan/kiri untuk pindah, tahan untuk menjeda, geser ke bawah
 * untuk menutup. Tersedia balas teks, reaksi cepat, simpan media,
 * salin teks, dan hapus untuk status sendiri.
 */
@Composable
internal fun StatusPenuh(
    semua: List<GrupStatus>,
    awalOrang: Int,
    mulai: Int,
    k: Keadaan,
    fotoOrang: Map<String, String>,
    onTutup: () -> Unit,
    onDilihat: (Pesan) -> Unit,
    onBalas: (String, String, String) -> Unit,
    onReaksi: (String, String, String) -> Unit,
    onHapus: (String) -> Unit,
    onMuatPenonton: (String) -> Unit,
    onTutupPenonton: () -> Unit,
    onKirimTeks: (String, String) -> Unit,
) {
    // Daftar dibekukan saat pemutar dibuka. Status yang masuk, dihapus,
    // atau kedaluwarsa di tengah pemutaran dulu menggeser indeks dan
    // membuat "next" tampak diam di status yang sama; dengan salinan ini
    // posisi tidak pernah berubah sendiri.
    val beku = remember {
        semua.map { GrupStatus(it.jid, it.nama, it.daftar.toList()) }
            .filter { it.daftar.isNotEmpty() }
    }
    if (beku.isEmpty()) {
        onTutup()
        return
    }
    // Posisi datar (orang, status). Seluruh navigasi hanya menggeser satu
    // angka `pos`; tidak ada lagi pencarian ulang lewat jid/id status.
    val tata = remember(beku) {
        val awal = IntArray(beku.size)
        val milik = IntArray(beku.sumOf { it.daftar.size })
        var n = 0
        beku.forEachIndexed { i, o ->
            awal[i] = n
            for (j in o.daftar.indices) milik[n + j] = i
            n += o.daftar.size
        }
        Triple(awal, milik, n)
    }
    val awalGrup = tata.first
    val pemilik = tata.second
    val jumlah = tata.third
    val awalPos = remember(beku) {
        val i = beku.indices.minByOrNull { kotlin.math.abs(it - awalOrang) } ?: 0
        awalGrup[i] + mulai.coerceIn(0, beku[i].daftar.lastIndex)
    }
    var pos by remember { mutableIntStateOf(awalPos) }
    var jeda by remember { mutableStateOf(false) }
    var geserY by remember { mutableStateOf(0f) }
    var geserX by remember { mutableStateOf(0f) }
    var progres by remember { mutableStateOf(0f) }
    var menu by remember { mutableStateOf(false) }
    var balas by remember { mutableStateOf("") }
    var penonton by remember { mutableStateOf(false) }
    var teruskanPesan by remember { mutableStateOf<Pesan?>(null) }

    pos = pos.coerceIn(0, jumlah - 1)
    val io = pemilik[pos]
    val orang = beku[io]
    val idx = pos - awalGrup[io]
    val fotoHeader = fotoOrang[orang.jid].orEmpty()
    LaunchedEffect(orang.jid, fotoHeader) {
        if (fotoHeader.isEmpty() && orang.jid.isNotBlank()) Whatspett.muatFotoOrang(orang.jid)
    }

    // Maju satu status; habis milik orang ini = lanjut ke orang berikutnya
    // — BUKAN langsung menutup pemutar.
    fun lanjut() {
        if (pos < jumlah - 1) pos++ else onTutup()
    }

    fun kembali() {
        if (pos > 0) pos-- else onTutup()
    }

    // Geser mendatar: langsung lompat ke ORANG berikutnya/sebelumnya,
    // bukan menyusuri statusnya satu per satu seperti WhatsApp.
    fun orangBerikut() {
        if (io < beku.lastIndex) pos = awalGrup[io + 1]
    }

    fun orangSebelum() {
        if (io > 0) pos = awalGrup[io - 1]
    }

    val ctx = LocalContext.current
    val klip = LocalClipboard.current
    val skopKlip = rememberCoroutineScope()
    // Dialog selalu melaporkan inset nol, jadi tinggi bilah sistem
    // dibaca langsung dari platform supaya kontrol tidak tertimpa
    // jam maupun tombol navigasi.
    val padAtas = with(LocalDensity.current) { tinggiBilahSistem("status_bar_height").toDp() }
    val padBawah = with(LocalDensity.current) { tinggiBilahSistem("navigation_bar_height").toDp() }
    val p = orang.daftar[idx]
    val milikSaya = p.dariSaya
    // Video memakai durasi aslinya; selain video 5 detik.
    val durasi = if (p.jenis == "video") {
        (p.durasi.takeIf { it > 0 }?.times(1000f) ?: 15_000f)
    } else 5_000f

    // Menu/penonton/teruskan menghentikan hitungan supaya status tidak
    // berganti sendiri saat pengguna sedang membaca daftarnya.
    val diam by rememberUpdatedState(jeda || menu || penonton || teruskanPesan != null)
    LaunchedEffect(pos) {
        progres = 0f
        while (progres < 1f) {
            delay(40)
            if (!diam) progres = (progres + 40f / durasi).coerceAtMost(1f)
        }
        lanjut()
    }
    LaunchedEffect(pos, p.id) { onDilihat(p) }
    // Status sendiri: daftar penonton dimuat otomatis supaya angka di
    // tombol mata langsung benar, bukan 0 sampai menu dibuka.
    LaunchedEffect(p.id, milikSaya) {
        if (milikSaya) onMuatPenonton(p.id)
    }
    val penontonKini = if (k.penontonStatusId == p.id) k.penontonStatus else emptyList()

    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(
            usePlatformDefaultWidth = false,
            decorFitsSystemWindows = false,
        ),
    ) {
        Box(
            Modifier.fillMaxSize().background(Color.Black)
                .offset { IntOffset(0, geserY.roundToInt()) },
        ) {
            Column(Modifier.fillMaxSize()) {
                // --- Area isi (penerima ketukan/geser) ---------------
                Box(
                    Modifier.fillMaxWidth().weight(1f)
                        .pointerInput(pos) {
                            // Navigasi HANYA untuk ketukan singkat. Dulu
                            // onTap tetap terpicu setelah jari ditahan
                            // lalu dilepas, jadi melepas jeda langsung
                            // melompat ke status berikutnya (atau keluar
                            // bila ini yang terakhir).
                            detectTapGestures(
                                onPress = { pos ->
                                    val mulaiKetuk = android.os.SystemClock.elapsedRealtime()
                                    jeda = true
                                    tryAwaitRelease()
                                    jeda = false
                                    // Ambang 250 ms dulu terlalu ketat: ketukan
                                    // manusia biasa 300-500 ms, sehingga "next"
                                    // diabaikan dan status tampak tidak berpindah.
                                    if (android.os.SystemClock.elapsedRealtime() - mulaiKetuk < 700) {
                                        if (pos.x < size.width * 0.35f) kembali() else lanjut()
                                    }
                                },
                            )
                        }
                        .pointerInput(io) {
                            // Geser horizontal: langsung pindah orang,
                            // seperti WhatsApp. Dulu geser ini menyusuri
                            // status satu per satu.
                            detectHorizontalDragGestures(
                                onDragStart = { geserX = 0f },
                                onDragEnd = {
                                    if (geserX < -60f) orangBerikut() else if (geserX > 60f) orangSebelum()
                                    geserX = 0f
                                },
                                onHorizontalDrag = { _, d -> geserX += d },
                            )
                        }
                        .pointerInput(Unit) {
                            detectVerticalDragGestures(
                                onDragEnd = {
                                    if (geserY > 220f) onTutup() else geserY = 0f
                                },
                                onVerticalDrag = { _, d ->
                                    if (d > 0 || geserY > 0f) geserY = (geserY + d).coerceAtLeast(0f)
                                },
                            )
                        },
                ) {
                    LatarStatus(p)

                    // Bilah progres tersegmen.
                    Row(
                        Modifier.fillMaxWidth()
                            .padding(start = 8.dp, end = 8.dp, top = padAtas + 6.dp),
                        horizontalArrangement = Arrangement.spacedBy(4.dp),
                    ) {
                        orang.daftar.forEachIndexed { i, _ ->
                            val bagian = when {
                                i < idx -> 1f
                                i == idx -> progres
                                else -> 0f
                            }
                            Box(
                                Modifier.weight(1f).height(3.dp)
                                    .clip(RoundedCornerShape(2.dp)).background(Color(0x55FFFFFF)),
                            ) {
                                Box(
                                    Modifier.fillMaxWidth(bagian).fillMaxHeight()
                                        .clip(RoundedCornerShape(2.dp)).background(Color.White),
                                )
                            }
                        }
                    }

                    // Kepala: avatar, nama, waktu, menu, tutup.
                    Row(
                        Modifier.fillMaxWidth()
                            .padding(start = 12.dp, end = 4.dp, top = padAtas + 18.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Avatar(
                            nama = orang.nama,
                            jid = orang.jid,
                            ukuran = 34.dp,
                            foto = fotoHeader,
                        )
                        Spacer(Modifier.width(10.dp))
                        Column(Modifier.weight(1f)) {
                            Text(
                                if (milikSaya) "Status saya" else orang.nama,
                                style = MaterialTheme.typography.titleSmall,
                                color = Color.White,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                            Text(
                                waktuRapi(p.waktu),
                                style = MaterialTheme.typography.labelSmall,
                                color = Color(0xCCFFFFFF),
                            )
                        }
                        Box {
                            IconButton(onClick = { menu = true }) {
                                Icon(Icons.Filled.MoreVert, contentDescription = "Menu", tint = Color.White)
                            }
                            MenuTema(expanded = menu, onDismissRequest = { menu = false }) {
                                if (p.mediaBerkas.isNotEmpty() &&
                                    (p.jenis == "gambar" || p.jenis == "video")
                                ) {
                                    DropdownMenuItem(
                                        text = { Text("Simpan ke galeri") },
                                        onClick = {
                                            menu = false
                                            simpanStatusKeGaleri(ctx, p)
                                        },
                                    )
                                }
                                if (p.teks.isNotBlank()) {
                                    DropdownMenuItem(
                                        text = { Text("Salin teks") },
                                        onClick = {
                                            menu = false
                                            skopKlip.launch {
                                                klip.setClipEntry(
                                                    ClipEntry(ClipData.newPlainText("Teks", p.teks))
                                                )
                                            }
                                            Toast.makeText(ctx, "Teks disalin", Toast.LENGTH_SHORT).show()
                                        },
                                    )
                                }
                                if (milikSaya) {
                                    DropdownMenuItem(
                                        text = { Text("Penonton") },
                                        onClick = {
                                            menu = false
                                            onMuatPenonton(p.id)
                                            penonton = true
                                        },
                                    )
                                    DropdownMenuItem(
                                        text = { Text("Hapus status") },
                                        onClick = {
                                            menu = false
                                            onHapus(p.id)
                                            onTutup()
                                        },
                                    )
                                } else {
                                    DropdownMenuItem(
                                        text = {
                                            Text(
                                                if (p.jenis == "teks") "Teruskan teks ini"
                                                else "Teruskan ke chat",
                                            )
                                        },
                                        onClick = {
                                            menu = false
                                            teruskanPesan = p
                                        },
                                    )
                                }
                                DropdownMenuItem(
                                    text = { Text("Tutup") },
                                    onClick = { menu = false; onTutup() },
                                )
                            }
                        }
                        IconButton(onClick = onTutup) {
                            Icon(Icons.Filled.Close, contentDescription = "Tutup", tint = Color.White)
                        }
                    }

                    // Keterangan media. Saat ini status sendiri, bilah
                    // mata di kiri bawah butuh ruang, jadi keterangan
                    // diangkat sedikit.
                    if (p.jenis != "teks" && p.teks.isNotBlank()) {
                        Text(
                            p.teks,
                            style = MaterialTheme.typography.bodyMedium,
                            color = Color.White,
                            modifier = Modifier.align(Alignment.BottomCenter)
                                .fillMaxWidth()
                                .padding(bottom = if (milikSaya) 52.dp else 0.dp)
                                .background(Color(0x88000000)).padding(16.dp),
                        )
                    }

                    // Tombol penonton (hanya status sendiri), seperti
                    // ikon mata di WhatsApp.
                    if (milikSaya) {
                        Surface(
                            onClick = {
                                onMuatPenonton(p.id)
                                penonton = true
                            },
                            shape = RoundedCornerShape(50),
                            color = Color(0x66000000),
                            modifier = Modifier.align(Alignment.BottomStart)
                                .padding(start = 14.dp, bottom = 14.dp),
                        ) {
                            Row(
                                Modifier.padding(horizontal = 12.dp, vertical = 7.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Text("👁", fontSize = 15.sp)
                                Spacer(Modifier.width(6.dp))
                                Text(
                                    "${penontonKini.size}",
                                    style = MaterialTheme.typography.labelLarge,
                                    color = Color.White,
                                )
                            }
                        }
                    }
                }

                // --- Bilah bawah: reaksi & balasan -------------------
                if (!milikSaya) {
                    Row(
                        Modifier.fillMaxWidth().background(Color(0x33000000))
                            .padding(start = 10.dp, end = 10.dp, top = 8.dp, bottom = padBawah + 8.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        BasicTextField(
                            value = balas,
                            onValueChange = { balas = it },
                            singleLine = true,
                            textStyle = MaterialTheme.typography.bodyMedium.copy(color = Color.White),
                            cursorBrush = SolidColor(Color.White),
                            modifier = Modifier.weight(1f)
                                .clip(RoundedCornerShape(50))
                                .background(Color(0x33FFFFFF))
                                .padding(horizontal = 14.dp, vertical = 10.dp),
                            decorationBox = { dalam ->
                                if (balas.isEmpty()) {
                                    Text(
                                        "Balas…",
                                        style = MaterialTheme.typography.bodyMedium,
                                        color = Color(0xAAFFFFFF),
                                    )
                                }
                                dalam()
                            },
                        )
                        Spacer(Modifier.width(6.dp))
                        IconButton(onClick = { onReaksi(p.pengirim, p.id, "❤️") }) {
                            Text("❤️", fontSize = 22.sp)
                        }
                        if (balas.isNotBlank()) {
                            IconButton(
                                onClick = {
                                    onBalas(p.pengirim, p.id, balas)
                                    balas = ""
                                },
                            ) {
                                Icon(Icons.AutoMirrored.Filled.Send, contentDescription = "Kirim", tint = Color.White)
                            }
                        }
                    }
                }
            }
        }
    }

    if (penonton) {
        Dialog(
            onDismissRequest = { penonton = false; onTutupPenonton() },
            properties = DialogProperties(
                usePlatformDefaultWidth = false,
                decorFitsSystemWindows = false,
            ),
        ) {
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.BottomCenter) {
                Surface(
                    color = W_Padat,
                    shape = RoundedCornerShape(topStart = 24.dp, topEnd = 24.dp),
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Column(Modifier.fillMaxWidth().padding(bottom = padBawah + 8.dp)) {
                        Box(
                            Modifier.align(Alignment.CenterHorizontally).padding(top = 10.dp)
                                .width(38.dp).height(4.dp)
                                .clip(RoundedCornerShape(2.dp)).background(W_KacaTepi),
                        )
                        Row(
                            Modifier.fillMaxWidth().padding(start = 20.dp, end = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                "Dilihat oleh ${penontonKini.size}",
                                style = MaterialTheme.typography.titleMedium,
                                color = W_Teks,
                                modifier = Modifier.weight(1f),
                            )
                            IconButton(onClick = { penonton = false; onTutupPenonton() }) {
                                Icon(Icons.Filled.Close, "Tutup", tint = W_TeksKedua)
                            }
                        }
                        if (penontonKini.isEmpty()) {
                            // WhatsApp hanya mengirim daftar penonton
                            // sebagai laporan "dibaca". Kalau laporan
                            // dibaca dimatikan, daftarnya memang kosong.
                            Text(
                                "Belum ada penonton yang tercatat. Daftar ini datang dari laporan dibaca " +
                                    "WhatsApp, jadi bila laporan dibaca dimatikan daftarnya tidak terisi.",
                                style = MaterialTheme.typography.bodySmall,
                                color = W_TeksKedua,
                                modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp),
                            )
                        }
                        LazyColumn(Modifier.fillMaxWidth().heightIn(max = 380.dp)) {
                            items(penontonKini, key = { it.jid + "|" + it.waktu }) { t ->
                                Row(
                                    Modifier.fillMaxWidth()
                                        .padding(horizontal = 20.dp, vertical = 8.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                ) {
                                    Avatar(nama = t.nama.ifBlank { t.jid }, jid = t.jid, ukuran = 36.dp)
                                    Spacer(Modifier.width(12.dp))
                                    Column(Modifier.weight(1f)) {
                                        Text(
                                            t.nama.ifBlank { nomorRapi(t.jid) },
                                            style = MaterialTheme.typography.bodyMedium,
                                            color = W_Teks,
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                        )
                                        Text(
                                            waktuPenonton(t.waktu),
                                            style = MaterialTheme.typography.labelSmall,
                                            color = W_TeksKedua,
                                        )
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    teruskanPesan?.let { st ->
        PilihTujuan(
            chats = k.chats.filter { it.jid != "status@broadcast" },
            onTutup = { teruskanPesan = null },
            onPilih = { jid ->
                onKirimTeks(jid, st.teks.ifBlank { "(status)" })
                teruskanPesan = null
            },
        )
    }
}

/** "Hari ini, 14:05" untuk penonton yang hari ini; selain itu label hari. */
private fun waktuPenonton(ms: Long): String {
    if (ms <= 0) return ""
    val hari = labelHari(ms)
    return if (hari == "Hari ini") "Hari ini, " + formatJam(ms) else hari
}

/** Isi status: video, gambar, atau teks di atas warna/gradasi. */
@Composable
internal fun LatarStatus(p: Pesan) {
    when {
        // Video bulat di status dulu berputar selamanya di spinner karena
        // hanya "video" yang diputar. Keduanya kini memakai pemutar sama.
        (p.jenis == "video" || p.jenis == "ptv") && p.mediaBerkas.isNotEmpty() ->
            PemutarVideo(p.mediaBerkas, Modifier.fillMaxSize())

        p.jenis == "gif" && p.mediaBerkas.isNotEmpty() ->
            VideoBisu(p.mediaBerkas, Modifier.fillMaxSize())

        p.jenis == "gambar" && p.mediaBerkas.isNotEmpty() ->
            GambarStatusPenuh(p.mediaBerkas)

        p.jenis == "gambar" || p.jenis == "video" || p.jenis == "ptv" || p.jenis == "gif" ->
            Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                CircularProgressIndicator(color = Color.White)
            }

        else -> {
            // Warna latar pilihan pengirim dipakai kalau ada; kalau
            // tidak, gradasi yang sama dengan avatarnya.
            val kuas: Brush = if (p.warna != 0L) {
                SolidColor(Color(p.warna.toInt()))
            } else {
                val (a, b) = avatarWarna(p.pengirim.ifBlank { p.chatJid })
                Brush.linearGradient(listOf(a, b))
            }
            Box(
                Modifier.fillMaxSize().background(kuas),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    p.teks.ifBlank { "(status tanpa teks)" },
                    style = MaterialTheme.typography.headlineSmall,
                    color = Color.White,
                    fontWeight = if (p.font == 6L) FontWeight.Bold else FontWeight.Normal,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.padding(32.dp),
                )
            }
        }
    }
}

/** Tinggi bilah sistem (status/navigasi) dalam piksel, 0 bila tak ada. */
internal fun tinggiBilahSistem(nama: String): Int {
    val id = Resources.getSystem().getIdentifier(nama, "dimen", "android")
    return if (id > 0) Resources.getSystem().getDimensionPixelSize(id) else 0
}

/**
 * Simpan berkas status ke galeri lewat MediaStore (Android 10+).
 * Di bawah itu penulisan butuh izin yang tidak diminta app ini.
 */
internal fun simpanStatusKeGaleri(ctx: Context, p: Pesan) {
    val utama = android.os.Handler(android.os.Looper.getMainLooper())
    fun kabar(teks: String) = utama.post { Toast.makeText(ctx, teks, Toast.LENGTH_SHORT).show() }
    if (Build.VERSION.SDK_INT < 29 || p.mediaBerkas.isEmpty()) {
        kabar("Butuh Android 10+; pakai Bagikan")
        return
    }
    val video = p.jenis == "video"
    Thread {
        val ok = runCatching {
            val nilai = ContentValues().apply {
                put(MediaStore.MediaColumns.DISPLAY_NAME, File(p.mediaBerkas).name)
                put(MediaStore.MediaColumns.MIME_TYPE,
                    p.mediaMime.ifEmpty { if (video) "video/mp4" else "image/jpeg" })
                put(MediaStore.MediaColumns.RELATIVE_PATH,
                    if (video) Environment.DIRECTORY_MOVIES else Environment.DIRECTORY_PICTURES)
            }
            val koleksi = if (video) {
                MediaStore.Video.Media.EXTERNAL_CONTENT_URI
            } else {
                MediaStore.Images.Media.EXTERNAL_CONTENT_URI
            }
            val uri = ctx.contentResolver.insert(koleksi, nilai) ?: error("MediaStore menolak")
            ctx.contentResolver.openOutputStream(uri)?.use { keluar ->
                File(p.mediaBerkas).inputStream().use { masuk -> masuk.copyTo(keluar) }
            } ?: error("berkas tidak bisa ditulis")
        }.isSuccess
        kabar(if (ok) "Disimpan ke galeri" else "Gagal menyimpan berkas")
    }.start()
}

@Composable
internal fun GambarStatusPenuh(berkas: String) {
    val bmp by produceState<ImageBitmap?>(initialValue = null, berkas) {
        value = withContext(Dispatchers.IO) { muatGambar(berkas, 1600) }
    }
    val b = bmp
    if (b == null) {
        Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            CircularProgressIndicator(color = Color.White)
        }
    } else {
        Image(b, contentDescription = null, modifier = Modifier.fillMaxSize(), contentScale = ContentScale.Fit)
    }
}

/** Warna latar status teks; nilai ARGB dikirim apa adanya ke WhatsApp. */
private val WarnaStatus = listOf(
    0xFF0B141A, 0xFF1FA15A, 0xFF128C7E,
    0xFF6D4C9F, 0xFF1F6FEB, 0xFFB03A2E,
)

@Composable
internal fun DialogBuatStatus(
    onTutup: () -> Unit,
    onKirimTeks: (String, Long, Long) -> Unit,
    onKirimMedia: (String, String, String) -> Unit,
) {
    var teks by remember { mutableStateOf("") }
    var warna by remember { mutableStateOf(0xFF1FA15A) }
    var font by remember { mutableStateOf(0L) }

    val pilihFoto = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        if (uri != null) onKirimMedia(uri.toString(), "gambar", teks.trim())
    }
    val pilihVideo = rememberLauncherForActivityResult(ActivityResultContracts.GetContent()) { uri ->
        if (uri != null) onKirimMedia(uri.toString(), "video", teks.trim())
    }

    Dialog(onDismissRequest = onTutup) {
        Surface(
            color = W_Padat,
            shape = RoundedCornerShape(20.dp),
            border = BorderStroke(1.dp, W_KacaTepi),
        ) {
            Column(Modifier.padding(16.dp)) {
                Text("Buat status", style = MaterialTheme.typography.titleMedium, color = W_Teks)
                Spacer(Modifier.height(12.dp))

                Box(
                    Modifier.fillMaxWidth().heightIn(min = 130.dp)
                        .clip(RoundedCornerShape(14.dp))
                        .background(Color(warna.toInt()))
                        .padding(16.dp),
                    contentAlignment = Alignment.Center,
                ) {
                    BasicTextField(
                        value = teks,
                        onValueChange = { teks = it },
                        textStyle = MaterialTheme.typography.titleLarge.copy(
                            color = Color.White,
                            textAlign = TextAlign.Center,
                            fontWeight = if (font == 6L) FontWeight.Bold else FontWeight.Normal,
                        ),
                        cursorBrush = SolidColor(Color.White),
                        modifier = Modifier.fillMaxWidth(),
                        decorationBox = { dalam ->
                            if (teks.isEmpty()) {
                                Text(
                                    "Ketik status…",
                                    style = MaterialTheme.typography.titleLarge,
                                    color = Color(0x99FFFFFF),
                                    textAlign = TextAlign.Center,
                                    modifier = Modifier.fillMaxWidth(),
                                )
                            }
                            dalam()
                        },
                    )
                }

                Spacer(Modifier.height(12.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                    WarnaStatus.forEach { w ->
                        Box(
                            Modifier.size(30.dp).clip(CircleShape)
                                .background(Color(w.toInt()))
                                .border(if (w == warna) 2.dp else 1.dp, if (w == warna) Color.White else W_KacaTepi, CircleShape)
                                .clickable { warna = w },
                        )
                    }
                }

                Spacer(Modifier.height(10.dp))
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    PilihanGaya("Normal", 0L, font) { font = it }
                    PilihanGaya("Tebal", 6L, font) { font = it }
                }

                Spacer(Modifier.height(6.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    TextButton(onClick = onTutup) { Text("Batal", color = W_TeksKedua) }
                    Spacer(Modifier.weight(1f))
                    TextButton(onClick = { pilihFoto.launch("image/*") }) { Text("Foto", color = W_Langit) }
                    TextButton(onClick = { pilihVideo.launch("video/*") }) { Text("Video", color = W_Langit) }
                    TextButton(
                        onClick = { if (teks.isNotBlank()) onKirimTeks(teks.trim(), warna, font) },
                        enabled = teks.isNotBlank(),
                    ) { Text("Kirim") }
                }
            }
        }
    }
}

@Composable
internal fun PilihanGaya(label: String, nilai: Long, aktif: Long, onPilih: (Long) -> Unit) {
    Surface(
        color = if (nilai == aktif) W_Langit else W_KacaNaik,
        shape = RoundedCornerShape(50),
        modifier = Modifier.clickable { onPilih(nilai) },
    ) {
        Text(
            label,
            style = MaterialTheme.typography.labelMedium,
            color = if (nilai == aktif) W_LangitTua else W_TeksKedua,
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 6.dp),
        )
    }
}

