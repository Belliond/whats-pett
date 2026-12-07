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
import androidx.compose.foundation.Canvas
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
import androidx.compose.foundation.gestures.calculatePan
import androidx.compose.foundation.gestures.calculateZoom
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
import androidx.compose.material.icons.filled.Favorite
import androidx.compose.material.icons.filled.Star
import androidx.compose.material.icons.outlined.Face
import androidx.compose.material.icons.outlined.FavoriteBorder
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
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.ClipEntry
import androidx.compose.ui.platform.LocalClipboard
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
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
import com.whatspett.bridge.TandaTerima
import com.whatspett.ui.chat.PanelEkspresi
import com.whatspett.ui.kamera.KameraCepat
import com.whatspett.ui.kamera.KameraStatus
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
import com.whatspett.ui.theme.W_OnLatar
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
import androidx.compose.foundation.interaction.MutableInteractionSource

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
    var kamera by remember { mutableStateOf(false) }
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
            statusSaya = statusSaya,
            onBuatStatus = {
                val s = saya.firstOrNull()
                if (s == null) buat = true else {
                    putar = listOf(s)
                    awalOrang = 0
                    mulai = 0
                    buka = true
                }
            },
            onKamera = { kamera = true },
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
            fotoOrang = fotoOrang,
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

    // Layar kamera status (rancangan "Kamera Status"): pratinjau penuh,
    // jepret, galeri, dan pilihan Teks | Foto | Video. Jendela dialog
    // penuh layar — pola yang sama dengan pemutar [StatusPenuh] — supaya
    // geseran tab di belakangnya tidak ikut bergerak.
    if (kamera) {
        Dialog(
            onDismissRequest = { kamera = false },
            properties = DialogProperties(
                usePlatformDefaultWidth = false,
                decorFitsSystemWindows = false,
            ),
        ) {
            KameraStatus(
                onTutup = { kamera = false },
                // Tab "Teks" menutup kamera dan membuka penulis status teks.
                onTeks = { kamera = false; buat = true },
                // Hasil jepretan/pilihan galeri langsung dikirim ke status.
                onKirim = { berkas, jenis ->
                    kamera = false
                    onKirimStatusMedia(berkas, jenis, "")
                },
            )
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
 * Struktur:
 *  - Satu halaman per ORANG (`HorizontalPager`), jadi geser kiri/kanan
 *    berpindah orang dengan animasi geser — bukan lompatan mendadak.
 *  - Di dalam satu orang, status dimajukan dengan ketukan kanan / kiri.
 *  - Ketukan kanan yang cepat tidak lagi "macet": navigasi dihitung dari
 *    angka `pos` saat itu juga (`rememberUpdatedState`), bukan dari
 *    penangkapan nilai lama di dalam lambda gesture yang bisa basi.
 *  - Usap ke atas membuka daftar penonton (status sendiri) dengan
 *    animasi geser; usap ke bawah menutup pemutar.
 */
@OptIn(ExperimentalFoundationApi::class)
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
    val pager = rememberPagerState(
        initialPage = awalOrang.coerceIn(0, beku.lastIndex),
        pageCount = { beku.size },
    )
    var indeksStatus by remember { mutableIntStateOf(mulai) }
    var arah by remember { mutableIntStateOf(1) }
    var jeda by remember { mutableStateOf(false) }
    var progres by remember { mutableStateOf(0f) }
    var menu by remember { mutableStateOf(false) }
    var balas by remember { mutableStateOf("") }
    var penonton by remember { mutableStateOf(false) }
    var emojiTerbuka by remember { mutableStateOf(false) }
    var teruskanPesan by remember { mutableStateOf<Pesan?>(null) }

    val io = pager.currentPage.coerceIn(0, beku.lastIndex)
    val orang = beku[io]
    val idx = indeksStatus.coerceIn(0, orang.daftar.lastIndex)
    val p = orang.daftar[idx]
    val milikSaya = p.dariSaya
    // Hati status: garis putih sebelum ditekan, penuh merah sesudah.
    // (Reaksi tersimpan di server; penanda di sini hanya umpan balik
    // seketika saat tombolnya diketuk.)
    var sudahReaksi by remember(p.id) { mutableStateOf(false) }
    val fotoHeader = fotoOrang[orang.jid].orEmpty()

    // Panjang daftar saat ini dibaca gesture lewat state, bukan ditangkap
    // sekali saat pointerInput dibuat — inilah sumber bug "ketuk kanan
    // tidak pindah" ketika jumlah status orang itu berubah.
    val kini = rememberUpdatedState(
        object {
            val halaman = io
            val status = idx
            val jumlahHalaman = beku.size
            val jumlahStatus = orang.daftar.size
        },
    )

    LaunchedEffect(orang.jid, fotoHeader) {
        if (fotoHeader.isEmpty() && orang.jid.isNotBlank()) Whatspett.muatFotoOrang(orang.jid)
    }
    // Halaman yang statusnya sedang dilacak `indeksStatus`. Saat pager
    // pindah KARENA GESERAN TANGAN, status mulai dari yang pertama;
    // perpindahan yang kita atur sendiri (lanjut/kembali) menyetel ini
    // lebih dulu supaya "kembali ke orang sebelumnya" tetap mendarat di
    // status TERAKHIRnya.
    var halamanIdx by remember { mutableIntStateOf(pager.currentPage) }
    LaunchedEffect(io) {
        if (halamanIdx != io) {
            halamanIdx = io
            indeksStatus = 0
        }
    }

    // Korutin untuk animasi pindah halaman. Dideklarasikan SEBELUM
    // lanjut()/kembali() karena keduanya memakainya (fungsi lokal tidak
    // bisa merujuk variabel lokal yang dideklarasikan setelahnya).
    val skop = rememberCoroutineScope()

    // Maju satu status; habis milik orang ini = lanjut ke orang berikutnya
    // dengan animasi geser, BUKAN langsung menutup pemutar.
    fun lanjut() {
        val n = kini.value
        if (n.status < n.jumlahStatus - 1) {
            arah = 1
            indeksStatus = n.status + 1
        } else if (n.halaman < n.jumlahHalaman - 1) {
            arah = 1
            indeksStatus = 0
            halamanIdx = n.halaman + 1
            skop.launch { pager.animateScrollToPage(n.halaman + 1) }
        } else {
            onTutup()
        }
    }

    fun kembali() {
        val n = kini.value
        if (n.status > 0) {
            arah = -1
            indeksStatus = n.status - 1
        } else if (n.halaman > 0) {
            arah = -1
            val tujuan = n.halaman - 1
            indeksStatus = beku[tujuan].daftar.lastIndex
            halamanIdx = tujuan
            skop.launch { pager.animateScrollToPage(tujuan) }
        } else {
            onTutup()
        }
    }

    val ctx = LocalContext.current
    val klip = LocalClipboard.current
    val skopKlip = rememberCoroutineScope()
    // Dialog selalu melaporkan inset nol, jadi tinggi bilah sistem
    // dibaca langsung dari platform supaya kontrol tidak tertimpa
    // jam maupun tombol navigasi.
    val padAtas = with(LocalDensity.current) { tinggiBilahSistem("status_bar_height").toDp() }
    val padBawah = with(LocalDensity.current) { tinggiBilahSistem("navigation_bar_height").toDp() }
    // Tinggi papan ketik dibaca di sini supaya bilah balas terangkat di
    // atasnya. Di dalam Dialog inset tidak diterapkan sendiri
    // (`decorFitsSystemWindows = false`), jadi dulu papan ketik menutupi
    // kartu ketik sampai yang tampak hanya papan ketiknya.
    val imeBawah = WindowInsets.ime.getBottom(LocalDensity.current)
    val kbd = LocalSoftwareKeyboardController.current
    // Panel emoji MENGGANTIKAN papan ketik: selama panel terbuka kolom
    // ketik diganti teks biasa, jadi tidak ada penyunting yang memegang
    // IME dan papan ketik benar-benar turun (bukan menumpuk).
    LaunchedEffect(emojiTerbuka) { if (emojiTerbuka) kbd?.hide() }
    // Kolom ketik yang berfokus kembali saat panel ditutup lewat ketukan,
    // supaya papan ketik muncul lagi seperti di WhatsApp.
    val fokusKetik = remember { FocusRequester() }
    var mintaKetik by remember { mutableStateOf(false) }
    LaunchedEffect(mintaKetik, emojiTerbuka) {
        if (mintaKetik && !emojiTerbuka) {
            mintaKetik = false
            fokusKetik.requestFocus()
        }
    }
    // Video memakai durasi aslinya; selain video 5 detik.
    val durasi = if (p.jenis == "video") {
        (p.durasi.takeIf { it > 0 }?.times(1000f) ?: 15_000f)
    } else 5_000f

    // Menu/penonton/teruskan menghentikan hitungan supaya status tidak
    // berganti sendiri saat pengguna sedang membaca daftarnya.
    val diam by rememberUpdatedState(jeda || menu || penonton || teruskanPesan != null)
    LaunchedEffect(io, idx, p.id) {
        progres = 0f
        // Waktu sejak hitungan terakhir berjalan. Bila jeda memakan
        // waktu lama (jari ditahan), hitungan dilanjutkan dengan SISA
        // waktu yang wajar, bukan sisa yang sudah habis.
        var sejakJalan = 0L
        while (progres < 1f) {
            delay(40)
            // Selama jeda berjalan (jari menahan / menu terbuka), waktu
            // tidak bertambah sama sekali. Dulu waktu tetap berjalan di
            // balik layar, sehingga saat jari dilepas timer sudah habis
            // dan status langsung melompat ke berikutnya.
            if (diam) continue
            sejakJalan += 40
            if (sejakJalan > 400) {
                // Hitungan baru dilanjutkan setelah jeda: kembalikan
                // posisi supaya paling sedikit ~1,2 detik lagi tersisa.
                val sisaMs = (1f - progres) * durasi
                if (sisaMs < 1_200f) {
                    progres = ((durasi - 1_200f) / durasi).coerceIn(0f, 0.98f)
                }
                sejakJalan = 0
            }
            progres = (progres + 40f / durasi).coerceAtMost(1f)
        }
        lanjut()
    }
    LaunchedEffect(p.id) { onDilihat(p) }
    // Status sendiri: daftar penonton dimuat otomatis supaya angka di
    // tombol mata langsung benar, bukan 0 sampai menu dibuka.
    LaunchedEffect(p.id, milikSaya) {
        if (milikSaya) onMuatPenonton(p.id)
    }
    // Daftar penonton DIBIARKAN termuat selama pemutar masih terbuka:
    // kalau dikosongkan saat lembarnya ditutup, angka di tombol mata
    // langsung jatuh ke 0. Baru saat pemutar ditinggalkan seluruhnya
    // daftarnya dilepas (sekaligus menghentikan penyegaran berkala).
    DisposableEffect(Unit) { onDispose { onTutupPenonton() } }
    val penontonKini = if (k.penontonStatusId == p.id) k.penontonStatus else emptyList()
    // Animasi buka/tutup lembar penonton: digeser dari bawah, bukan
    // muncul tiba-tiba.
    val geserPenonton by animateFloatAsState(
        targetValue = if (penonton) 0f else 1f,
        animationSpec = tween(if (penonton) 260 else 200),
        label = "lembarPenonton",
    )

    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(
            usePlatformDefaultWidth = false,
            decorFitsSystemWindows = false,
        ),
    ) {
        Box(
            // Latar hitam penuh. Dulu seluruh pemutar ikut bergeser
            // naik-turun mengikuti usapan jari; animasi itulah yang
            // terasa aneh, jadi layarnya sekarang diam.
            Modifier.fillMaxSize().background(Color.Black),
        ) {
            Column(Modifier.fillMaxSize()) {
                // --- Halaman per orang -------------------------------
                HorizontalPager(
                    state = pager,
                    modifier = Modifier.fillMaxWidth().weight(1f),
                    // 0: halaman tetangga TIDAK disusun lebih dulu.
                    // Sebelumnya 1, jadi video halaman sebelah ikut
                    // diputar dan suaranya menimpa video yang aktif.
                    beyondViewportPageCount = 0,
                    userScrollEnabled = true,
                ) { halaman ->
                    val o = beku[halaman]
                    val iS = if (halaman == io) idx else 0
                    val s = o.daftar[iS.coerceIn(0, o.daftar.lastIndex)]
                    // Gestur tinggal DI DALAM halaman. Dulu kotak penerima
                    // ketukan adalah SAUDARA pager yang menutupi seluruh
                    // layar; karena Compose hanya mengirim sentuhan ke
                    // saudara teratas, pager tidak pernah menerima geseran
                    // mendatar — hanya usap vertikal yang bekerja.
                    // Sebagai anak pager, gestur mendatar yang tidak
                    // dikonsumsi di sini diteruskan ke pager.
                    Box(
                        Modifier.fillMaxSize()
                            .pointerInput(s.id) {
                                if (halaman != io) return@pointerInput
                                detectTapGestures(
                                    onPress = {
                                        val mulaiKetuk = android.os.SystemClock.elapsedRealtime()
                                        jeda = true
                                        val dilepas = tryAwaitRelease()
                                        jeda = false
                                        val lama = android.os.SystemClock.elapsedRealtime() - mulaiKetuk
                                        // Hanya KETUKAN SINGKAT yang berpindah;
                                        // usap (yang dikonsumsi detektor lain)
                                        // tidak ikut melompat.
                                        if (dilepas && lama < 700) {
                                            if (it.x < size.width * 0.35f) kembali() else lanjut()
                                        }
                                    },
                                )
                            }
                            .pointerInput(s.id) {
                                if (halaman != io) return@pointerInput
                                // Hanya usap KE ATAS pada status sendiri
                                // yang membuka daftar penonton. Layarnya
                                // tidak ikut bergeser (lihat komentar di
                                // latar hitam); geseran mendatar tetap
                                // milik HorizontalPager.
                                var naik = 0f
                                detectVerticalDragGestures(
                                    onDragEnd = {
                                        if (naik < -140f && s.dariSaya) {
                                            onMuatPenonton(s.id)
                                            penonton = true
                                        }
                                        naik = 0f
                                    },
                                    onVerticalDrag = { _, d ->
                                        naik = (naik + d).coerceAtMost(0f)
                                    },
                                )
                            },
                    ) {
                        LatarStatus(s, aktif = halaman == io, jeda = jeda)

                        // Bilah progres tersegmen.
                        Row(
                            Modifier.fillMaxWidth()
                                .padding(start = 8.dp, end = 8.dp, top = padAtas + 6.dp),
                            horizontalArrangement = Arrangement.spacedBy(4.dp),
                        ) {
                            o.daftar.forEachIndexed { i, _ ->
                                val bagian = when {
                                    i < iS -> 1f
                                    i == iS -> if (halaman == io) progres else 0f
                                    else -> 0f
                                }
                                Box(
                                    Modifier.weight(1f).height(3.dp)
                                        .clip(RoundedCornerShape(2.dp))
                                        .background(Color(0x55FFFFFF)),
                                ) {
                                    Box(
                                        Modifier.fillMaxWidth(bagian).fillMaxHeight()
                                            .clip(RoundedCornerShape(2.dp)).background(Color.White),
                                    )
                                }
                            }
                        }

                        // Kepala: avatar, nama, waktu (+ lagu), menu.
                        Row(
                            Modifier.fillMaxWidth()
                                .padding(start = 12.dp, end = 4.dp, top = padAtas + 18.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            // Tombol kembali di ujung kiri, seperti di
                            // rancangan.
                            IconButton(onClick = onTutup) {
                                Icon(
                                    Icons.AutoMirrored.Filled.ArrowBack,
                                    contentDescription = "Kembali",
                                    tint = Color.White,
                                )
                            }
                            Avatar(
                                nama = o.nama,
                                jid = o.jid,
                                ukuran = 34.dp,
                                foto = fotoOrang[o.jid].orEmpty(),
                            )
                            Spacer(Modifier.width(10.dp))
                            Column(Modifier.weight(1f)) {
                                Text(
                                    if (s.dariSaya) "Status saya" else o.nama,
                                    style = MaterialTheme.typography.titleSmall,
                                    color = Color.White,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                Text(
                                    waktuRapi(s.waktu),
                                    style = MaterialTheme.typography.labelSmall,
                                    color = Color(0xCCFFFFFF),
                                )
                                // Lagu yang dipakai pembuat status, seperti
                                // di WhatsApp: judul + artis di bawah waktu.
                                if (s.lagu.isNotBlank()) {
                                    Row(verticalAlignment = Alignment.CenterVertically) {
                                        Icon(
                                            Icons.Filled.PlayArrow,
                                            contentDescription = null,
                                            tint = Color(0xCCFFFFFF),
                                            modifier = Modifier.size(13.dp),
                                        )
                                        Spacer(Modifier.width(3.dp))
                                        Text(
                                            if (s.laguArtis.isNotBlank()) "${s.lagu} · ${s.laguArtis}" else s.lagu,
                                            style = MaterialTheme.typography.labelSmall,
                                            color = Color(0xCCFFFFFF),
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                        )
                                    }
                                }
                            }
                            if (halaman == io) {
                                Box {
                                    IconButton(onClick = { menu = true }) {
                                        Icon(Icons.Filled.MoreVert, contentDescription = "Menu", tint = Color.White)
                                    }
                                    MenuTema(expanded = menu, onDismissRequest = { menu = false }) {
                                        if (s.mediaBerkas.isNotEmpty() &&
                                            (s.jenis == "gambar" || s.jenis == "video")
                                        ) {
                                            DropdownMenuItem(
                                                text = { Text("Simpan ke galeri") },
                                                onClick = {
                                                    menu = false
                                                    simpanStatusKeGaleri(ctx, s)
                                                },
                                            )
                                        }
                                        if (s.teks.isNotBlank()) {
                                            DropdownMenuItem(
                                                text = { Text("Salin teks") },
                                                onClick = {
                                                    menu = false
                                                    skopKlip.launch {
                                                        klip.setClipEntry(
                                                            ClipEntry(ClipData.newPlainText("Teks", s.teks))
                                                        )
                                                    }
                                                    Toast.makeText(ctx, "Teks disalin", Toast.LENGTH_SHORT).show()
                                                },
                                            )
                                        }
                                        if (s.dariSaya) {
                                            DropdownMenuItem(
                                                text = { Text("Penonton") },
                                                onClick = {
                                                    menu = false
                                                    onMuatPenonton(s.id)
                                                    penonton = true
                                                },
                                            )
                                            DropdownMenuItem(
                                                text = { Text("Hapus status") },
                                                onClick = {
                                                    menu = false
                                                    onHapus(s.id)
                                                    onTutup()
                                                },
                                            )
                                        } else {
                                            DropdownMenuItem(
                                                text = {
                                                    Text(
                                                        if (s.jenis == "teks") "Teruskan teks ini"
                                                        else "Teruskan ke chat",
                                                    )
                                                },
                                                onClick = {
                                                    menu = false
                                                    teruskanPesan = s
                                                },
                                            )
                                        }
                                        DropdownMenuItem(
                                            text = { Text("Tutup") },
                                            onClick = { menu = false; onTutup() },
                                        )
                                    }
                                }
                            } else {
                                Spacer(Modifier.size(48.dp))
                            }
                        }

                        // Keterangan media: di TENGAH-BAWAH (bukan di
                        // tengah layar), di atas bilah balasan / tombol
                        // mata, seperti WhatsApp.
                        if (s.jenis != "teks" && s.teks.isNotBlank()) {
                            Text(
                                s.teks,
                                style = MaterialTheme.typography.bodyMedium,
                                color = Color.White,
                                textAlign = TextAlign.Center,
                                modifier = Modifier.align(Alignment.BottomCenter)
                                    .fillMaxWidth()
                                    .padding(
                                        start = 20.dp,
                                        end = 20.dp,
                                        bottom = if (s.dariSaya) 74.dp else 22.dp,
                                    )
                                    .background(Color(0x88000000), RoundedCornerShape(8.dp))
                                    .padding(horizontal = 16.dp, vertical = 10.dp),
                            )
                        }

                        // Tombol penonton (hanya status sendiri), di tengah
                        // bawah seperti ikon mata WhatsApp.
                        if (s.dariSaya) {
                            Surface(
                                onClick = {
                                    onMuatPenonton(s.id)
                                    penonton = true
                                },
                                shape = RoundedCornerShape(50),
                                color = Color(0x66000000),
                                modifier = Modifier.align(Alignment.BottomCenter)
                                    .padding(bottom = 14.dp),
                            ) {
                                Row(
                                    Modifier.padding(horizontal = 12.dp, vertical = 7.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                ) {
                                    IkonMata(Modifier.size(17.dp))
                                    Spacer(Modifier.width(6.dp))
                                    Text(
                                        // WhatsApp menghitung ORANG; hitungan
                                        // "dilihat N×" per orang ada di
                                        // lembar penonton. Selama daftarnya
                                        // masih diambil, "0" tidak ditampilkan
                                        // dulu supaya tidak menyesatkan.
                                        if (penontonKini.isEmpty() && k.penontonStatusMemuat) "…"
                                        else "${penontonKini.size}",
                                        style = MaterialTheme.typography.labelLarge,
                                        color = Color.White,
                                    )
                                }
                            }
                        }
                    }
                }

                // --- Bilah bawah: reaksi & balasan -------------------
                if (!milikSaya) {
                    Row(
                        Modifier.fillMaxWidth().background(Color(0x33000000))
                            // Angkat di atas papan ketik; jarak bilah
                            // navigasi tidak dihitung dua kali saat papan
                            // ketik terbuka karena sudah tertutup papan.
                            .windowInsetsPadding(WindowInsets.ime)
                            .padding(
                                start = 10.dp, end = 10.dp, top = 8.dp,
                                bottom = if (imeBawah > 0 || emojiTerbuka) 8.dp else padBawah + 8.dp,
                            ),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        // Pil balas: kaca putih, sama seperti pil komposer
                        // di daftar chat — ikon senyum garis di kiri, baru
                        // teks. Isi pil memakai teks navy supaya terbaca
                        // di atas kaca putih (bukan putih di atas putih).
                        Surface(
                            color = W_KacaNaik,
                            shape = RoundedCornerShape(50),
                            border = BorderStroke(1.dp, W_KacaTepi),
                            modifier = Modifier.weight(1f),
                        ) {
                            Row(
                                Modifier.padding(start = 12.dp, end = 14.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                // Ikon senyum: membuka panel emoji, sama
                                // seperti di bilah ketik percakapan. Dulu
                                // ikonnya hanya gambar tanpa aksi.
                                Box(
                                    Modifier
                                        .size(30.dp)
                                        .clickable {
                                            // Papan ketik ditutup oleh
                                            // LaunchedEffect di atas.
                                            emojiTerbuka = !emojiTerbuka
                                        },
                                    contentAlignment = Alignment.Center,
                                ) {
                                    Icon(
                                        Icons.Outlined.Face,
                                        contentDescription = "Emoji",
                                        tint = W_TeksKedua,
                                        modifier = Modifier.size(20.dp),
                                    )
                                }
                                Spacer(Modifier.width(8.dp))
                                if (emojiTerbuka) {
                                    // Tanpa penyunting teks selama panel
                                    // emoji terbuka: IME ikut turun dan
                                    // panel mengisi tempatnya. Mengetuk
                                    // teks menutup panel (papan ketik
                                    // kembali).
                                    Text(
                                        balas.ifEmpty { "Balas status..." },
                                        style = MaterialTheme.typography.bodyMedium,
                                        color = if (balas.isEmpty()) W_TeksKedua else W_Teks,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                        modifier = Modifier.weight(1f)
                                            .padding(vertical = 11.dp)
                                            .clickable { emojiTerbuka = false; mintaKetik = true },
                                    )
                                } else {
                                    BasicTextField(
                                        value = balas,
                                        onValueChange = { balas = it },
                                        singleLine = true,
                                        textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                                        cursorBrush = SolidColor(W_Langit),
                                        modifier = Modifier.weight(1f).padding(vertical = 11.dp)
                                            .focusRequester(fokusKetik),
                                        decorationBox = { dalam ->
                                            if (balas.isEmpty()) {
                                                Text(
                                                    "Balas status...",
                                                    style = MaterialTheme.typography.bodyMedium,
                                                    color = W_TeksKedua,
                                                )
                                            }
                                            dalam()
                                        },
                                    )
                                }
                            }
                        }
                        Spacer(Modifier.width(6.dp))
                        // Hati GARIS putih di luar pil (di atas media);
                        // setelah dikirim menjadi hati PENUH merah.
                        IconButton(onClick = {
                            sudahReaksi = true
                            onReaksi(p.pengirim, p.id, "❤️")
                        }) {
                            Icon(
                                if (sudahReaksi) Icons.Filled.Favorite else Icons.Outlined.FavoriteBorder,
                                contentDescription = "Suka",
                                tint = if (sudahReaksi) W_Bahaya else W_OnLatar,
                            )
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

                // Panel emoji di bawah bilah balas — MENGGANTIKAN papan
                // ketik (papan ketik disembunyikan oleh LaunchedEffect di
                // atas), bukan menumpuk di atasnya.
                if (emojiTerbuka && !milikSaya) {
                    Surface(
                        color = W_Padat.copy(alpha = 0.78f),
                        shape = RoundedCornerShape(topStart = 16.dp, topEnd = 16.dp),
                        border = BorderStroke(1.dp, W_KacaTepi),
                        modifier = Modifier.padding(bottom = padBawah),
                    ) {
                        PanelEkspresi(
                            stiker = emptyList(),
                            onPilihStiker = {},
                            onImporStiker = {},
                            onBuatStiker = {},
                            onEmoji = { balas += it },
                            onGif = {},
                            onHapus = { balas = balas.dropLast(1) },
                            hanyaEmoji = true,
                        )
                    }
                }
            }
        }
    }

    // Lembar penonton: muncul dengan animasi geser dari bawah.
    if (penonton || geserPenonton < 1f) {
        Dialog(
            onDismissRequest = { penonton = false },
            properties = DialogProperties(
                usePlatformDefaultWidth = false,
                decorFitsSystemWindows = false,
            ),
        ) {
            Box(
                Modifier.fillMaxSize().background(Color.Black.copy(alpha = 0.45f * (1f - geserPenonton)))
                    .clickable(
                        indication = null,
                        interactionSource = remember { MutableInteractionSource() },
                    ) { penonton = false },
                contentAlignment = Alignment.BottomCenter,
            ) {
                Surface(
                    color = W_Padat,
                    shape = RoundedCornerShape(topStart = 24.dp, topEnd = 24.dp),
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier.fillMaxWidth()
                        .offset { IntOffset(0, (geserPenonton * 900f).toInt()) }
                        .clickable(
                            indication = null,
                            interactionSource = remember { MutableInteractionSource() },
                        ) { },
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
                                // Jumlah ORANG (bukan jumlah laporan),
                                // ditambah total tayangan bila ada yang
                                // menonton lebih dari sekali.
                                buildString {
                                    append("Dilihat oleh ${penontonKini.size}")
                                    val tayangan = penontonKini.sumOf { if (it.kali > 0) it.kali else 1 }
                                    if (tayangan > penontonKini.size) append(" · $tayangan× tayang")
                                },
                                style = MaterialTheme.typography.titleMedium,
                                color = W_Teks,
                                modifier = Modifier.weight(1f),
                            )
                            IconButton(onClick = { penonton = false }) {
                                Icon(Icons.Filled.Close, "Tutup", tint = W_TeksKedua)
                            }
                        }
                        if (penontonKini.isEmpty()) {
                            // WhatsApp hanya mengirim daftar penonton
                            // sebagai laporan "dibaca". Kalau laporan
                            // dibaca dimatikan, daftarnya memang kosong.
                            Text(
                                if (k.penontonStatusMemuat) "Memuat penonton…"
                                else "Belum ada penonton yang tercatat. Daftar ini datang dari laporan dibaca " +
                                    "WhatsApp, jadi bila laporan dibaca dimatikan daftarnya tidak terisi.",
                                style = MaterialTheme.typography.bodySmall,
                                color = W_TeksKedua,
                                modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp),
                            )
                        }
                        LazyColumn(Modifier.fillMaxWidth().heightIn(max = 380.dp)) {
                            items(penontonKini, key = { it.jid + "|" + it.waktu }) { t ->
                                // Foto profil penonton diunduh menyusul:
                                // tanpa ini avatar-nya selalu siluet.
                                LaunchedEffect(t.jid) {
                                    if (fotoOrang[t.jid].isNullOrEmpty()) Whatspett.muatFotoOrang(t.jid)
                                }
                                Row(
                                    Modifier.fillMaxWidth()
                                        .padding(horizontal = 20.dp, vertical = 8.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                ) {
                                    Avatar(
                                        nama = t.nama.ifBlank { t.jid },
                                        jid = t.jid,
                                        ukuran = 36.dp,
                                        foto = fotoOrang[t.jid].orEmpty(),
                                    )
                                    Spacer(Modifier.width(12.dp))
                                    Column(Modifier.weight(1f)) {
                                        Text(
                                            t.nama.ifBlank { nomorRapi(t.jid) },
                                            style = MaterialTheme.typography.bodyMedium,
                                            color = W_Teks,
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                        )
                                        val sub = penontonSubjudul(t)
                                        if (sub.isNotEmpty()) {
                                            Text(
                                                sub,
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
    }

    teruskanPesan?.let { st ->
        PilihTujuan(
            chats = k.chats.filter { it.jid != "status@broadcast" },
            kontak = k.kontak,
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

/**
 * Baris kecil di bawah nama penonton: kapan orang itu melihat.
 *
 * WhatsApp asli menampilkan SATU baris per penonton, tanpa angka "berapa
 * kali". Itu bukan keterbatasan tampilan: server WhatsApp memang hanya
 * mengirim satu laporan baca per orang per status. Dibuktikan dari
 * stanza mentah di /status — status dibuka 3× dari satu akun, server
 * mengirim tepat satu `<receipt type="read">` (tanpa atribut jumlah).
 * Jadi "1×" selalu sama untuk setiap orang dan hanya mengotori tampilan.
 *
 * Angka tetap ditampilkan bila benarnya lebih dari satu kali: itu bisa
 * terjadi hanya bila penontonnya memakai WhatsPett, yang mengirim
 * laporan baru setiap kali status dibuka.
 */
internal fun penontonSubjudul(t: TandaTerima): String {
    val waktu = waktuPenonton(t.waktu)
    val kali = if (t.kali > 0) t.kali else 1
    return when {
        kali > 1 && waktu.isEmpty() -> "dilihat $kali×"
        kali > 1 -> "$waktu · dilihat $kali×"
        else -> waktu
    }
}

/**
 * Ikon mata untuk tombol penonton di status sendiri.
 *
 * Digambar (vector) dan bukan emoji "👁", dengan gaya garis yang sama
 * seperti ikon hati di status orang lain — permintaan pengguna. Ikon
 * material `Visibility` tidak dipakai karena hanya `material-icons-core`
 * yang terpasang di proyek ini.
 */
@Composable
private fun IkonMata(modifier: Modifier = Modifier, warna: Color = Color.White) {
    Canvas(modifier) {
        val w = size.width
        val h = size.height
        // Kelopak: dua busur yang bertemu di sudut kiri dan kanan.
        val kelopak = Path().apply {
            moveTo(0f, h / 2f)
            quadraticTo(w / 2f, -h * 0.08f, w, h / 2f)
            quadraticTo(w / 2f, h * 1.08f, 0f, h / 2f)
            close()
        }
        drawPath(kelopak, warna, style = Stroke(width = w * 0.09f))
        drawCircle(warna, radius = w * 0.16f, center = Offset(w / 2f, h / 2f))
    }
}

/**
 * Cubit-zoom untuk isi status: dua jari memperbesar (maksimal 6×), satu
 * jari menggeser saat sudah diperbesar; zoom kembali ke 1× saat status
 * berganti. Detektornya SENGAJA hanya memakan sentuhan sejak cubitan dua
 * jari terdeteksi — kalau tidak, ketukan maju/mundur, usap vertikal
 * pembuka penonton, dan geser pager akan ikut tertelan.
 */
@Composable
private fun ZoomStatus(berkas: String, isi: @Composable () -> Unit) {
    var skala by remember(berkas) { mutableFloatStateOf(1f) }
    var geserX by remember(berkas) { mutableFloatStateOf(0f) }
    var geserY by remember(berkas) { mutableFloatStateOf(0f) }
    Box(
        Modifier.fillMaxSize()
            .graphicsLayer {
                scaleX = skala
                scaleY = skala
                translationX = geserX
                translationY = geserY
            }
            .pointerInput(berkas) {
                awaitEachGesture {
                    awaitFirstDown(requireUnconsumed = false)
                    var cubit = false
                    while (true) {
                        val ev = awaitPointerEvent()
                        if (ev.changes.count { it.pressed } >= 2) cubit = true
                        // Setelah diperbesar, satu jari menggeser gambar
                        // (bukan pindah status). Sentuhan yang hanya
                        // menekan tanpa bergerak TIDAK dimakan, supaya
                        // ketukan maju/mundur tetap bekerja.
                        if (cubit || skala > 1f) {
                            val baru = (skala * ev.calculateZoom()).coerceIn(1f, 6f)
                            val pan = ev.calculatePan()
                            skala = baru
                            if (baru <= 1f) {
                                geserX = 0f
                                geserY = 0f
                            } else {
                                geserX += pan.x
                                geserY += pan.y
                            }
                            ev.changes.forEach {
                                if (it.position != it.previousPosition) it.consume()
                            }
                        }
                        if (ev.changes.none { it.pressed }) break
                    }
                }
            },
        contentAlignment = Alignment.Center,
    ) { isi() }
}

/**
 * Isi status: video, gambar, atau teks di atas warna/gradasi.
 *
 * [jeda] menahan video di tempatnya saat pengguna menahan jari (seperti
 * WhatsApp); bilah progres sudah ditahan di luar sini.
 */
@Composable
internal fun LatarStatus(p: Pesan, aktif: Boolean = true, jeda: Boolean = false) {
    when {
        // Video bulat di status dulu berputar selamanya di spinner karena
        // hanya "video" yang diputar. Keduanya kini memakai pemutar sama.
        //
        // Hanya halaman AKTIF yang memutar video: halaman tetangga yang
        // ikut disusun saat menggeser hanya menampilkan satu bingkai
        // diam, supaya dua video tidak berbunyi bersamaan (musik tumpang
        // tindih).
        (p.jenis == "video" || p.jenis == "ptv") && p.mediaBerkas.isNotEmpty() ->
            ZoomStatus(p.mediaBerkas) {
                if (aktif) PemutarVideo(p.mediaBerkas, Modifier.fillMaxSize(), jeda)
                else PosterVideoStatus(p.mediaBerkas)
            }

        p.jenis == "gif" && p.mediaBerkas.isNotEmpty() ->
            ZoomStatus(p.mediaBerkas) {
                if (aktif) VideoBisu(p.mediaBerkas, Modifier.fillMaxSize())
                else PosterVideoStatus(p.mediaBerkas)
            }

        p.jenis == "gambar" && p.mediaBerkas.isNotEmpty() ->
            ZoomStatus(p.mediaBerkas) { GambarStatusPenuh(p.mediaBerkas) }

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

/** Bingkai diam video: dipakai halaman status yang TIDAK sedang diputar. */
@Composable
private fun PosterVideoStatus(berkas: String) {
    val bmp by produceState<ImageBitmap?>(initialValue = null, berkas) {
        value = withContext(Dispatchers.IO) { posterVideo(berkas) }
    }
    Box(Modifier.fillMaxSize().background(Color.Black), contentAlignment = Alignment.Center) {
        bmp?.let {
            Image(it, contentDescription = null, modifier = Modifier.fillMaxSize(), contentScale = ContentScale.Fit)
        }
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

