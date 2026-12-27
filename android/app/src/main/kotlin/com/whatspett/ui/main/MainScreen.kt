@file:OptIn(ExperimentalFoundationApi::class, ExperimentalMaterial3Api::class)

package com.whatspett.ui.main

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
import androidx.compose.foundation.interaction.MutableInteractionSource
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
import androidx.compose.ui.focus.onFocusChanged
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
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.automirrored.outlined.ExitToApp
import androidx.compose.material.icons.outlined.Info
import androidx.compose.material.icons.outlined.KeyboardArrowDown
import androidx.compose.material.icons.outlined.Lock
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.Person
import androidx.compose.material.icons.outlined.PlayArrow
import androidx.compose.material.icons.outlined.Refresh
import androidx.compose.material.icons.outlined.Share
import androidx.compose.material.icons.outlined.Star
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Email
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
import androidx.compose.runtime.key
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
import androidx.compose.ui.platform.LocalFocusManager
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
import com.whatspett.ui.theme.W_KacaTipis
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_LangitTua
import com.whatspett.ui.theme.W_Malam
import com.whatspett.ui.theme.W_OnLine
import com.whatspett.ui.theme.W_OnLatar
import com.whatspett.ui.theme.W_OnLatarRedup
import com.whatspett.ui.theme.W_Padat
import com.whatspett.ui.theme.W_PadatNaik
import com.whatspett.ui.theme.W_Pil
import com.whatspett.ui.theme.W_PilAktif
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.first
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

// =========================================================
//  WhatsPett — layar utama.
//
//  Tampilan: panel kaca di atas lanskap senja (drawable/latar).
//  Tiga keadaan: belum tertaut (QR), beranda (Chat/Status/
//  Panggilan), percakapan. Semua warna dari ui/theme/Color.kt.
// =========================================================

@Composable
fun MainScreen(
    onItemClick: (NavKey) -> Unit,
    modifier: Modifier = Modifier,
    viewModel: MainScreenViewModel = viewModel(),
) {
    val context = LocalContext.current
    val keadaan by viewModel.keadaan.collectAsStateWithLifecycle()

    LaunchedEffect(Unit) { viewModel.mulai(context.applicationContext) }
    LaunchedEffect(Unit) { viewModel.muatUnduhOtomatis() }

    // Ketukan notifikasi: buka percakapan yang diminta, tapi tunggu
    // sampai sambungan siap (kalau aplikasi baru bangun, mesin Go
    // belum ada).
    val diminta by viewModel.bukaDiminta.collectAsStateWithLifecycle()
    LaunchedEffect(diminta, keadaan.tertaut) {
        val d = diminta ?: return@LaunchedEffect
        if (!keadaan.tertaut) return@LaunchedEffect
        viewModel.bukaDimintaSelesai()
        viewModel.buka(d.first, judulChat(d.first, d.second))
    }

    // Buku telepon HP: WhatsApp menampilkan nama dari sana, jadi
    // tanpa izin ini nama kontak di sini berbeda dari WhatsApp asli.
    // Izin bersifat opsional — menolaknya tidak menghalangi apa pun.
    val scopeKontak = rememberCoroutineScope()
    var mintaIzinKontak by remember { mutableStateOf(false) }
    val izinKontak = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { boleh ->
        if (boleh) {
            // Buku telepon dibaca SEKALI setelah izin diberikan;
            // hasilnya disimpan di basis data, jadi tidak perlu
            // dibaca ulang tiap kali aplikasi dibuka.
            scopeKontak.launch { viewModel.imporBukuTelepon() }
        }
    }
    LaunchedEffect(keadaan.tertaut) {
        if (keadaan.tertaut && !mintaIzinKontak) {
            mintaIzinKontak = true
            if (androidx.core.content.ContextCompat.checkSelfPermission(
                    context,
                    android.Manifest.permission.READ_CONTACTS,
                ) == android.content.pm.PackageManager.PERMISSION_GRANTED
            ) {
                scopeKontak.launch { viewModel.imporBukuTelepon() }
            } else {
                izinKontak.launch(android.Manifest.permission.READ_CONTACTS)
            }
        }
    }

    Isi(
        k = keadaan,
        onBuka = viewModel::buka,
        onTutup = viewModel::tutupPercakapan,
        onKirim = viewModel::kirim,
        onKirimMedia = viewModel::kirimMedia,
        onKirimLokasi = viewModel::kirimLokasi,
        onKirimKontak = viewModel::kirimKontak,
        onTeruskan = viewModel::teruskan,
        onHapusSemua = viewModel::hapusUntukSemua,
        onKetik = viewModel::kirimKetik,
        onBuatPoll = viewModel::buatPoll,
        onPilihPoll = viewModel::pilihPoll,
        onBukaSekali = viewModel::bukaSekaliLihat,
        onTutupSekali = viewModel::tutupSekaliLihat,
        onBintang = viewModel::bintangi,
        onReaksi = viewModel::reaksi,
        onBuang = viewModel::buangLokal,
        onArsip = viewModel::setArsip,
        onBisu = viewModel::setBisu,
        onSematChat = viewModel::sematChat,
        onSegarkan = viewModel::segarkan,
        onMuatMedia = viewModel::muatMedia,
        onBersihkanMedia = viewModel::bersihkanMedia,
        onBlokirKontak = viewModel::blokirKontak,
        onHapusChat = viewModel::hapusChat,
        onKeluar = viewModel::keluar,
        onBersihkanGalat = viewModel::bersihkanGalat,
        onGalat = viewModel::tampilkanGalat,
        onMuatInfoGrup = viewModel::muatInfoGrup,
        onMuatTagGrup = viewModel::muatTagGrup,
        onUbahGrup = viewModel::ubahGrup,
        onUbahPeserta = viewModel::ubahPesertaGrup,
        onBuatGrup = viewModel::buatGrup,
        onKeluarGrup = viewModel::keluarGrup,
        onGabungGrup = viewModel::gabungGrup,
        onMuatMintaGabung = viewModel::muatMintaGabung,
        onPutuskanGabung = viewModel::putuskanGabung,
        onBuatUlangTautan = viewModel::buatUlangTautan,
        onMuatPrivasi = viewModel::muatPrivasi,
        onSetPrivasi = viewModel::setPrivasi,
        onMuatKontak = viewModel::muatKontak,
        onMuatProfil = viewModel::muatProfil,
        onMuatFotoOrang = viewModel::muatFotoOrang,
        onMuatLama = viewModel::muatPesanLama,
        onUnduhMedia = viewModel::unduhMedia,
        onSimpanKontak = viewModel::simpanKontak,
        onBlokir = viewModel::blokirKontak,
        onSematkanKontak = viewModel::sematkanKontak,
        onSetStatus = viewModel::setStatusSaya,
        onMuatSaluran = viewModel::muatSaluran,
        onIkutiSaluran = viewModel::ikutiSaluran,
        onCariPesan = viewModel::cariPesan,
        onBersihkanCari = viewModel::bersihkanCari,
        onMuatBerbintang = viewModel::muatBerbintang,
        onUbahNamaKontak = viewModel::ubahNamaKontak,
        onCekNomor = viewModel::cekNomor,
        onMintaRiwayat = viewModel::mintaRiwayat,
        onSetNamaSaya = viewModel::setNamaSaya,
        onMuatStatus = viewModel::muatStatus,
        onMuatPanggilan = viewModel::muatPanggilan,
        onKirimStatusTeks = viewModel::kirimStatusTeks,
        onKirimStatusMedia = viewModel::kirimStatusMedia,
        onTandaiStatusDibaca = viewModel::tandaiStatusDibaca,
        onBalasStatus = viewModel::balasStatus,
        onReaksiStatus = viewModel::reaksiStatus,
        onHapusStatus = viewModel::hapusStatus,
        onMuatPenontonStatus = viewModel::muatPenontonStatus,
        onTutupPenontonStatus = viewModel::tutupPenontonStatus,
        onKirimTeks = { jid, teks -> viewModel.kirim(jid, teks, null, null) },
        onMuatInfoPesan = viewModel::muatInfoPesan,
        onTutupInfoPesan = viewModel::tutupInfoPesan,
        onSematkan = viewModel::sematkanPesan,
        onEksporChat = viewModel::eksporChat,
        onSelesaiEkspor = viewModel::selesaiEkspor,
        onHapusChatBanyak = viewModel::hapusChatBanyak,
        onSiarkan = viewModel::siarkan,
        onBersihkanChat = viewModel::bersihkanChat,
        modifier = modifier,
    )
}

@Composable
private fun Isi(
    k: Keadaan,
    onBuka: (String, String) -> Unit,
    onTutup: () -> Unit,
    onKirim: (String, String, Pesan?, Pesan?) -> Unit,
    onKirimMedia: (String, String, String, String, Pesan?, Boolean, Boolean) -> Unit,
    onKirimLokasi: (String, Double, Double, String) -> Unit,
    onKirimKontak: (String, String, String) -> Unit,
    onTeruskan: (Pesan, String) -> Unit,
    onHapusSemua: (String, String) -> Unit,
    onKetik: (String, Boolean) -> Unit,
    onBuatPoll: (String, String, List<String>, Boolean) -> Unit,
    onPilihPoll: (String, String, List<Int>) -> Unit,
    onBukaSekali: (String, String) -> Unit,
    onTutupSekali: () -> Unit,
    onBintang: (String, String, Boolean) -> Unit,
    onReaksi: (String, String, String) -> Unit,
    onBuang: (String, String) -> Unit,
    onArsip: (String, Boolean) -> Unit,
    onBisu: (String, Boolean) -> Unit,
    onSematChat: (String, Boolean) -> Unit,
    onSegarkan: () -> Unit,
    onMuatMedia: (String) -> Unit,
    onBersihkanMedia: () -> Unit,
    onBlokirKontak: (String, Boolean) -> Unit,
    onKeluar: () -> Unit,
    onBersihkanGalat: () -> Unit,
    onGalat: (String) -> Unit,
    onMuatInfoGrup: (String) -> Unit,
    onMuatTagGrup: (String) -> Unit,
    onUbahGrup: (String, String, String) -> Unit,
    onUbahPeserta: (String, String, List<String>) -> Unit,
    onBuatGrup: (String, List<String>) -> Unit,
    onKeluarGrup: (String) -> Unit,
    onGabungGrup: (String) -> Unit,
    onMuatMintaGabung: (String) -> Unit,
    onPutuskanGabung: (String, List<String>, Boolean) -> Unit,
    onBuatUlangTautan: (String) -> Unit,
    onMuatPrivasi: () -> Unit,
    onSetPrivasi: (String, String) -> Unit,
    onMuatKontak: () -> Unit,
    onMuatProfil: () -> Unit,
    onMuatFotoOrang: (String) -> Unit,
    onMuatLama: (String) -> Unit,
    onSimpanKontak: (String, String) -> Unit,
    onBlokir: (String, Boolean) -> Unit,
    onSematkanKontak: (String, Boolean) -> Unit,
    onSetStatus: (String) -> Unit,
    onMuatSaluran: () -> Unit,
    onIkutiSaluran: (String) -> Unit,
    onCariPesan: (String) -> Unit,
    onBersihkanCari: () -> Unit,
    onMuatBerbintang: () -> Unit,
    onUbahNamaKontak: (String, String) -> Unit,
    onCekNomor: (String) -> Unit,
    onMintaRiwayat: (String) -> Unit,
    onSetNamaSaya: (String) -> Unit,
    onMuatStatus: () -> Unit,
    onMuatPanggilan: () -> Unit,
    onKirimStatusTeks: (String, Long, Long) -> Unit,
    onKirimStatusMedia: (String, String, String) -> Unit,
    onTandaiStatusDibaca: (String, String) -> Unit,
    onBalasStatus: (String, String, String) -> Unit,
    onReaksiStatus: (String, String, String) -> Unit,
    onHapusStatus: (String) -> Unit,
    onMuatPenontonStatus: (String) -> Unit,
    onTutupPenontonStatus: () -> Unit,
    onKirimTeks: (String, String) -> Unit,
    onUnduhMedia: (String, String) -> Unit,
    onMuatInfoPesan: (String, String) -> Unit,
    onTutupInfoPesan: () -> Unit,
    onSematkan: (String, String, Boolean) -> Unit,
    onEksporChat: (String) -> Unit,
    onSelesaiEkspor: () -> Unit,
    onHapusChat: (String) -> Unit,
    onHapusChatBanyak: (List<String>) -> Unit,
    onSiarkan: (List<String>, String) -> Unit,
    onBersihkanChat: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    Box(modifier = modifier.fillMaxSize()) {
        // Berkas ekspor chat yang sudah siap: buka lembar "bagikan".
        // Dibersihkan dari keadaan segera setelahnya agar tidak
        // terpicu ulang saat recompose.
        val ctxEkspor = LocalContext.current
        LaunchedEffect(k.eksporBerkas) {
            val jalur = k.eksporBerkas
            if (jalur.isNotEmpty()) {
                runCatching {
                    val f = File(jalur)
                    val uri = FileProvider.getUriForFile(
                        ctxEkspor, ctxEkspor.packageName + ".fileprovider", f,
                    )
                    val niat = android.content.Intent(android.content.Intent.ACTION_SEND).apply {
                        type = "text/plain"
                        putExtra(android.content.Intent.EXTRA_STREAM, uri)
                        addFlags(android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION)
                    }
                    ctxEkspor.startActivity(
                        android.content.Intent.createChooser(niat, "Ekspor chat"),
                    )
                }
                onSelesaiEkspor()
            }
        }
        Latar()

        BackHandler(enabled = k.terbuka != null || k.sekali != null) {
            if (k.sekali != null) onTutupSekali() else onTutup()
        }

        Column(
            // Bilah sistem + IME. ROM ini memaksa `adjust=pan` untuk
            // jendela, jadi kita matikan pan (adjustNothing) dan mengurus
            // IME sendiri lewat inset: header tetap di atas, komposer
            // tepat di atas keyboard.
            Modifier.fillMaxSize().windowInsetsPadding(
                WindowInsets.systemBars
                    .union(WindowInsets.displayCutout)
                    .union(WindowInsets.ime),
            ),
        ) {
            if (!k.tertaut) {
                KepalaTaut()
                k.galat?.let { BarisGalat(it, onBersihkanGalat) }
                BelumTertaut(k)
            } else if (k.terbuka == null) {
                Beranda(
                    k = k,
                    onBuka = onBuka,
                    onArsip = onArsip,
                    onBisu = onBisu,
                    onSematChat = onSematChat,
                    onHapusChat = onHapusChat,
                    onHapusChatBanyak = onHapusChatBanyak,
                    onSiarkan = onSiarkan,
                    onBersihkanChat = onBersihkanChat,
                    onSegarkan = onSegarkan,
                    onKeluar = onKeluar,
                    onBersihkanGalat = onBersihkanGalat,
                    onMuatKontak = onMuatKontak,
                    onMuatProfil = onMuatProfil,
                    onSimpanKontak = onSimpanKontak,
                    onBlokir = onBlokir,
                    onKeluarGrup = onKeluarGrup,
                    onSematkanKontak = onSematkanKontak,
                    onSetStatus = onSetStatus,
                    onMuatSaluran = onMuatSaluran,
                    onIkutiSaluran = onIkutiSaluran,
                    onBuatGrup = onBuatGrup,
                    onGabungGrup = onGabungGrup,
                    onMuatPrivasi = onMuatPrivasi,
                    onSetPrivasi = onSetPrivasi,
                    onCariPesan = onCariPesan,
                    onBersihkanCari = onBersihkanCari,
                    onMuatBerbintang = onMuatBerbintang,
                    onUbahNamaKontak = onUbahNamaKontak,
                    onCekNomor = onCekNomor,
                    onMintaRiwayat = onMintaRiwayat,
                    onSetNamaSaya = onSetNamaSaya,
                    onMuatStatus = onMuatStatus,
                    onMuatPanggilan = onMuatPanggilan,
                    onKirimStatusTeks = onKirimStatusTeks,
                    onKirimStatusMedia = onKirimStatusMedia,
                    onTandaiStatusDibaca = onTandaiStatusDibaca,
                    onBalasStatus = onBalasStatus,
                    onReaksiStatus = onReaksiStatus,
                    onHapusStatus = onHapusStatus,
                    onMuatPenontonStatus = onMuatPenontonStatus,
                    onTutupPenontonStatus = onTutupPenontonStatus,
                    onKirimTeks = onKirimTeks,
                    onMuatFotoOrang = onMuatFotoOrang,
                    onUnduhMedia = onUnduhMedia,
                    onMuatMedia = onMuatMedia,
                    onBersihkanMedia = onBersihkanMedia,
                    onMuatInfoGrup = onMuatInfoGrup,
                    onMuatMintaGabung = onMuatMintaGabung,
                    onUbahGrup = onUbahGrup,
                    onUbahPeserta = onUbahPeserta,
                    onPutuskanGabung = onPutuskanGabung,
                    onBuatUlangTautan = onBuatUlangTautan,
                )
            } else {
                Percakapan(
                    k = k,
                    onTutup = onTutup,
                    onBuka = onBuka,
                    onKirim = onKirim,
                    onKirimMedia = onKirimMedia,
                    onKirimLokasi = onKirimLokasi,
                    onKirimKontak = onKirimKontak,
                    onTeruskan = onTeruskan,
                    onHapusSemua = onHapusSemua,
                    onKetik = onKetik,
                    onBuatPoll = onBuatPoll,
                    onPilihPoll = onPilihPoll,
                    onBukaSekali = onBukaSekali,
                    onBintang = onBintang,
                    onReaksi = onReaksi,
                    onBuang = onBuang,
                    onArsip = onArsip,
                    onBisu = onBisu,
                    onBersihkanGalat = onBersihkanGalat,
                    onMuatInfoGrup = onMuatInfoGrup,
                    onMuatTagGrup = onMuatTagGrup,
                    onUbahGrup = onUbahGrup,
                    onUbahPeserta = onUbahPeserta,
                    onKeluarGrup = onKeluarGrup,
                    onMuatMintaGabung = onMuatMintaGabung,
                    onPutuskanGabung = onPutuskanGabung,
                    onBuatUlangTautan = onBuatUlangTautan,
                    onMintaRiwayat = onMintaRiwayat,
                    onUbahNamaKontak = onUbahNamaKontak,
                    onMuatFotoOrang = onMuatFotoOrang,
                    onMuatLama = onMuatLama,
                    onUnduhMedia = onUnduhMedia,
                    onGalat = onGalat,
                    onMuatInfoPesan = onMuatInfoPesan,
                    onTutupInfoPesan = onTutupInfoPesan,
                    onSematkan = onSematkan,
                    onEksporChat = onEksporChat,
                    onMuatMedia = onMuatMedia,
                    onBersihkanMedia = onBersihkanMedia,
                    onBlokirKontak = onBlokirKontak,
                    onHapusChat = onHapusChat,
                    onBersihkanChat = onBersihkanChat,
                )
            }
        }

        k.sekali?.let { SekaliOverlay(it, onTutupSekali) }
    }
}

/** Lanskap Fuji + selubung supaya teks tetap terbaca (terang atau gelap). */
@Composable
internal fun Latar() {
    val gelap = com.whatspett.ui.theme.Tampilan.gelap
    // Wallpaper "Polos" melewatkan foto dan memakai gradasi saja.
    if (com.whatspett.ui.theme.Tampilan.polos) {
        Box(
            Modifier.fillMaxSize().background(
                Brush.verticalGradient(
                    if (gelap) listOf(Color(0xFF16203A), Color(0xFF0A101C))
                    else listOf(Color(0xFFF3F7FD), Color(0xFFDCE5F4)),
                ),
            ),
        )
        return
    }
    val ctx = LocalContext.current
    BoxWithConstraints(Modifier.fillMaxSize()) {
        val w = constraints.maxWidth
        val h = constraints.maxHeight
        // Lanskap + selubung digambar SEKALI ke satu bitmap,
        // lalu tiap frame tinggal satu blit 1:1. Sebelumnya tiap frame
        // menggambar foto penuh (diskala Crop) PLUS gradasi penuh layar:
        // dua lintasan 1080x2400 per frame — terukur ~5 ms GPU dan
        // ~7 ms CPU di perangkat kelas bawah, biang tersendat saat
        // menggulir percakapan.
        val bmp = remember(w, h, gelap) { gambarLatar(ctx, w, h, gelap) }
        if (bmp != null) {
            Image(
                bitmap = bmp,
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.FillBounds,
            )
        }
    }
}

/** Gabungkan [R.drawable.latar] (crop-fill) + selubung jadi satu bitmap. */
private fun gambarLatar(ctx: android.content.Context, w: Int, h: Int, gelap: Boolean): ImageBitmap? {
    if (w <= 0 || h <= 0) return null
    val bmp = runCatching { Bitmap.createBitmap(w, h, Bitmap.Config.ARGB_8888) }.getOrNull()
        ?: return null
    val c = Canvas(bmp)
    val foto = ctx.getDrawable(R.drawable.latar)
    if (foto != null && foto.intrinsicWidth > 0 && foto.intrinsicHeight > 0) {
        val iw = foto.intrinsicWidth
        val ih = foto.intrinsicHeight
        val skala = maxOf(w.toFloat() / iw, h.toFloat() / ih)
        val dw = (iw * skala).toInt()
        val dh = (ih * skala).toInt()
        foto.setBounds((w - dw) / 2, (h - dh) / 2, (w + dw) / 2, (h + dh) / 2)
        foto.draw(c)
    } else {
        c.drawColor(if (gelap) 0xFF0A101C.toInt() else 0xFFDCE5F4.toInt())
    }
    // Rancangan TIDAK memutihkan lanskap: pegunungan dan danau tetap
    // terlihat, hanya dikabutkan biru navy. Terukur di rancangan hampir
    // SERAGAM dari atas ke bawah: atas ≈ #5D6F93, tengah ≈ #67799E,
    // bawah ≈ #687BA1 (lanskap mentah: atas #7587AE, bawah #8BA0C5) —
    // jadi kabut navy ~0,30 yang menipis tipis ke bawah.
    val selubung = if (gelap) {
        intArrayOf(0xA60A101C.toInt(), 0x7A0A101C, 0x730A101C, 0x990A101C.toInt())
    } else {
        // Rancangan 01 hampir SERAGAM dari atas ke bawah (#5E6F94 →
        // #6B7FA3). Selubung lama menipis ke bawah sehingga langit dan
        // danau tetap putih susu; sekarang kabutnya rata ~0,45.
        intArrayOf(0x73233A63, 0x7A233A63, 0x7A233A63, 0x6E233A63)
    }
    c.drawRect(
        0f, 0f, w.toFloat(), h.toFloat(),
        Paint().apply {
            shader = LinearGradient(
                0f, 0f, 0f, h.toFloat(),
                selubung,
                floatArrayOf(0f, 0.34f, 0.68f, 1f),
                Shader.TileMode.CLAMP,
            )
        },
    )
    return bmp.asImageBitmap()
}

// ---------------- Kepala ----------------

@Composable
private fun LogoWordmark() {
    Image(
        painter = painterResource(R.drawable.logo),
        contentDescription = null,
        modifier = Modifier.height(27.dp),
        contentScale = ContentScale.Fit,
    )
    Spacer(Modifier.width(9.dp))
    Text("WhatsPett", style = MaterialTheme.typography.headlineSmall, color = W_OnLatar)
}

@Composable
private fun KepalaTaut() {
    Row(
        modifier = Modifier.fillMaxWidth().height(64.dp).padding(horizontal = 16.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        LogoWordmark()
    }
}

@Composable
private fun BarisGalat(pesan: String, onTutup: () -> Unit) {
    Surface(color = Color(0x33F27C8A), shape = RoundedCornerShape(14.dp), modifier = Modifier.fillMaxWidth().padding(horizontal = 14.dp)) {
        Row(
            modifier = Modifier.padding(start = 12.dp, end = 2.dp, top = 2.dp, bottom = 2.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                pesan,
                style = MaterialTheme.typography.bodySmall,
                color = W_Teks,
                modifier = Modifier.weight(1f).padding(vertical = 8.dp),
            )
            IconButton(onClick = onTutup) {
                Icon(Icons.Filled.Close, contentDescription = "Tutup pesan galat", modifier = Modifier.size(18.dp), tint = W_Teks)
            }
        }
    }
}

// ---------------- Belum tertaut ----------------

@Composable
private fun BelumTertaut(k: Keadaan) {
    Column(
        modifier = Modifier.fillMaxSize().padding(horizontal = 26.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text("Tautkan WhatsApp", style = MaterialTheme.typography.titleLarge, color = W_Teks)
        Spacer(Modifier.height(8.dp))
        Text(
            "HP tidak bisa memindai layarnya sendiri. Buka halaman QR di laptop " +
                "(alat\\qr-live.ps1), lalu pindai dari layar laptop.",
            style = MaterialTheme.typography.bodySmall,
            color = W_TeksKedua,
            textAlign = TextAlign.Center,
        )
        Spacer(Modifier.height(22.dp))

        val kode = k.qr
        if (kode == null) {
            Surface(color = W_Kaca, shape = RoundedCornerShape(20.dp), border = BorderStroke(1.dp, W_KacaTepi)) {
                Text(
                    "Menunggu QR dari WhatsApp...",
                    style = MaterialTheme.typography.bodyMedium,
                    color = W_TeksKedua,
                    modifier = Modifier.padding(horizontal = 20.dp, vertical = 16.dp),
                )
            }
        } else {
            QrKotak(kode)
            Spacer(Modifier.height(14.dp))
            Text(
                "WhatsApp → Perangkat tertaut → Tautkan perangkat",
                style = MaterialTheme.typography.labelSmall,
                color = W_TeksRedup,
                textAlign = TextAlign.Center,
            )
        }
    }
}

@Composable
private fun QrKotak(kode: String) {
    val bmp = remember(kode) { buatQr(kode) }
    Surface(color = Color.White, shape = RoundedCornerShape(22.dp), shadowElevation = 10.dp) {
        Box(Modifier.padding(14.dp), contentAlignment = Alignment.Center) {
            if (bmp != null) {
                Image(bitmap = bmp, contentDescription = "Kode QR tautan WhatsApp", modifier = Modifier.size(226.dp))
            } else {
                Box(Modifier.size(226.dp), contentAlignment = Alignment.Center) {
                    Text("QR tidak dapat digambar", color = Color.Black)
                }
            }
        }
    }
}

// ---------------- Beranda (Chat / Status / Panggilan) ----------------

private enum class Tab(val label: String) {
    CHAT("Chat"),
    KONTAK("Kontak"),
    SALURAN("Saluran"),
    STATUS("Status"),
    PANGGL("Panggilan"),
}

/** Pil navbar yang tampil. Kontak & Saluran lewat menu ⋮. */
private val PilTampil = listOf(Tab.CHAT, Tab.STATUS, Tab.PANGGL)

/** Apa yang harus ditutup/dituju tombol Back di beranda. */
internal enum class Back { CARI, BINTANG, SETELAN, PILIH, CHAT }

/**
 * Mode pilih daftar chat diangkat ke [Beranda] supaya bilah atas
 * aplikasi bisa diganti bilah aksi (pin/bisukan/arsip/hapus) saat
 * memilih — bukan menu sembulan. Dipegang satu holder agar
 * [DaftarChat] tetap membacanya sebagai state Compose biasa.
 */
private class PilihDaftar {
    val aktif = mutableStateOf(false)
    val terpilih = mutableStateOf<Set<String>>(emptySet())
}

/**
 * Keputusan tombol Back di beranda saat tidak ada percakapan terbuka.
 * Dilapisan paling atas dulu: bintang → cari → setelan → mode pilih →
 * tab bukan daftar chat (kembali ke Chat). `null` = sudah di daftar
 * chat, serahkan ke Activity (menutup aplikasi) — perilaku bawaan.
 *
 * Murni supaya bisa diuji tanpa Compose.
 */
internal fun sasaranBack(
    tab: Int,
    modeCari: Boolean,
    modeBintang: Boolean,
    layarSetelan: Boolean,
    modePilih: Boolean = false,
): Back? = when {
    modeBintang -> Back.BINTANG
    modeCari -> Back.CARI
    layarSetelan -> Back.SETELAN
    modePilih -> Back.PILIH
    tab != Tab.CHAT.ordinal -> Back.CHAT
    else -> null
}

private enum class Saring(val label: String) {
    SEMUA("Semua"),
    BELUM("Belum dibaca"),
    GRUP("Grup"),
    FAVORIT("Favorit"),
}

@Composable
private fun Beranda(
    k: Keadaan,
    onBuka: (String, String) -> Unit,
    onArsip: (String, Boolean) -> Unit,
    onBisu: (String, Boolean) -> Unit,
    onSematChat: (String, Boolean) -> Unit,
    onHapusChat: (String) -> Unit,
    onHapusChatBanyak: (List<String>) -> Unit,
    onSiarkan: (List<String>, String) -> Unit,
    onBersihkanChat: (String) -> Unit = {},
    onSegarkan: () -> Unit,
    onKeluar: () -> Unit,
    onBersihkanGalat: () -> Unit,
    onMuatKontak: () -> Unit,
    onMuatProfil: () -> Unit,
    onSimpanKontak: (String, String) -> Unit,
    onBlokir: (String, Boolean) -> Unit,
    onKeluarGrup: (String) -> Unit = {},
    onSematkanKontak: (String, Boolean) -> Unit,
    onSetStatus: (String) -> Unit,
    onMuatSaluran: () -> Unit,
    onIkutiSaluran: (String) -> Unit,
    onBuatGrup: (String, List<String>) -> Unit,
    onGabungGrup: (String) -> Unit,
    onMuatPrivasi: () -> Unit,
    onSetPrivasi: (String, String) -> Unit,
    onCariPesan: (String) -> Unit,
    onBersihkanCari: () -> Unit,
    onMuatBerbintang: () -> Unit,
    onUbahNamaKontak: (String, String) -> Unit,
    onCekNomor: (String) -> Unit,
    onMintaRiwayat: (String) -> Unit,
    onSetNamaSaya: (String) -> Unit,
    onMuatStatus: () -> Unit,
    onMuatPanggilan: () -> Unit,
    onKirimStatusTeks: (String, Long, Long) -> Unit,
    onKirimStatusMedia: (String, String, String) -> Unit,
    onTandaiStatusDibaca: (String, String) -> Unit,
    onBalasStatus: (String, String, String) -> Unit,
    onReaksiStatus: (String, String, String) -> Unit,
    onHapusStatus: (String) -> Unit,
    onMuatPenontonStatus: (String) -> Unit,
    onTutupPenontonStatus: () -> Unit,
    onKirimTeks: (String, String) -> Unit,
    onMuatFotoOrang: (String) -> Unit,
    onUnduhMedia: (String, String) -> Unit,
    // Untuk lembar info kontak/grup yang dibuka dari avatar daftar chat.
    onMuatMedia: (String) -> Unit = {},
    onBersihkanMedia: () -> Unit = {},
    onMuatInfoGrup: (String) -> Unit = {},
    onMuatMintaGabung: (String) -> Unit = {},
    onUbahGrup: (String, String, String) -> Unit = { _, _, _ -> },
    onUbahPeserta: (String, String, List<String>) -> Unit = { _, _, _ -> },
    onPutuskanGabung: (String, List<String>, Boolean) -> Unit = { _, _, _ -> },
    onBuatUlangTautan: (String) -> Unit = {},
) {
    var tab by rememberSaveable { mutableIntStateOf(0) }
    var saring by rememberSaveable { mutableIntStateOf(0) }
    var modeCari by rememberSaveable { mutableStateOf(false) }
    var cari by rememberSaveable { mutableStateOf("") }
    var saringCari by rememberSaveable { mutableIntStateOf(0) }
    var modeBintang by rememberSaveable { mutableStateOf(false) }
    var dialogPrivasi by remember { mutableStateOf(false) }
    var dialogKomunitas by remember { mutableStateOf(false) }
    var layarSetelan by remember { mutableStateOf(false) }
    // Lembar info kontak / grup yang dibuka dari avatar daftar chat.
    var infoKontakJid by remember { mutableStateOf<String?>(null) }
    var infoGrupJid by remember { mutableStateOf<String?>(null) }
    // Mode pilih daftar chat (tekan lama). Dipegang di sini supaya bilah
    // atas aplikasi bisa diganti bilah aksi, bukan hanya daftarnya.
    val pilih = remember { PilihDaftar() }

    // Setelan aplikasi yang dulu menumpuk di menu ⋮ daftar chat kini
    // tinggal di layar Setelan; state-nya dipegang di sini supaya
    // LayarSetelan (yang memicunya) dan dialognya satu tempat.
    val ctxAman = LocalContext.current
    val prefAman = remember {
        ctxAman.getSharedPreferences("keamanan", android.content.Context.MODE_PRIVATE)
    }
    var notifAktif by remember { mutableStateOf(Notifikasi.aktif(ctxAman)) }
    var blokirTangkap by remember {
        mutableStateOf(prefAman.getBoolean("blokir_tangkapan", false))
    }
    var kunciAplikasi by remember {
        mutableStateOf(prefAman.getBoolean("kunci_aplikasi", false))
    }
    var dialogAkun by remember { mutableStateOf(false) }
    var dialogSimpan by remember { mutableStateOf(false) }
    var dialogToken by remember { mutableStateOf(false) }
    var tokenServer by remember { mutableStateOf("") }
    var daftarCadangan by remember { mutableStateOf<List<CadanganInfo>>(emptyList()) }
    var pulihkanNama by remember { mutableStateOf<String?>(null) }
    val skopSimpan = rememberCoroutineScope()
    fun aturBlokirTangkap(on: Boolean) {
        prefAman.edit().putBoolean("blokir_tangkapan", on).apply()
        val jendela = (ctxAman as? android.app.Activity)?.window
        if (on) jendela?.addFlags(android.view.WindowManager.LayoutParams.FLAG_SECURE)
        else jendela?.clearFlags(android.view.WindowManager.LayoutParams.FLAG_SECURE)
        blokirTangkap = on
    }
    fun aturKunciAplikasi(on: Boolean) {
        val km = ctxAman.getSystemService(android.content.Context.KEYGUARD_SERVICE)
            as? android.app.KeyguardManager
        if (on && km?.isDeviceSecure != true) {
            android.widget.Toast.makeText(
                ctxAman,
                "Atur PIN atau pola layar lebih dulu",
                android.widget.Toast.LENGTH_LONG,
            ).show()
            return
        }
        prefAman.edit().putBoolean("kunci_aplikasi", on).apply()
        kunciAplikasi = on
    }

    // Back di beranda: tutup lapisan atas dulu, lalu kembali ke daftar
    // chat dari tab lain (Kontak/Saluran/...). Di daftar chat sendiri
    // Back dibiarkan ke perilaku bawaan (keluar aplikasi).
    val sasaranKembali = sasaranBack(tab, modeCari, modeBintang, layarSetelan, pilih.aktif.value)
    BackHandler(enabled = sasaranKembali != null) {
        when (sasaranKembali) {
            Back.PILIH -> {
                pilih.aktif.value = false
                pilih.terpilih.value = emptySet()
            }
            Back.BINTANG -> modeBintang = false
            Back.CARI -> {
                modeCari = false
                cari = ""
                onBersihkanCari()
            }
            Back.SETELAN -> layarSetelan = false
            Back.CHAT -> tab = Tab.CHAT.ordinal
            null -> {}
        }
    }

    // Data tab lain dimuat saat tabnya dibuka, bukan saat aplikasi
    // mulai: permintaan ke server (foto profil, daftar saluran)
    // tidak perlu menahan tampilan awal.
    LaunchedEffect(tab) {
        when (Tab.entries[tab]) {
            Tab.KONTAK -> { Whatspett.pindaiBukuTelepon(); onMuatKontak(); onMuatProfil() }
            Tab.SALURAN -> onMuatSaluran()
            Tab.STATUS -> onMuatStatus()
            Tab.PANGGL -> onMuatPanggilan()
            else -> Unit
        }
    }

    // Geser kiri/kanan memindah tab Chat -> Status -> Panggilan, jadi
    // pil dan geseran memakai satu sumber kebenaran yang sama.
    val pager = rememberPagerState(
        initialPage = PilTampil.indexOfFirst { it.ordinal == tab }.coerceAtLeast(0),
    ) { PilTampil.size }
    LaunchedEffect(pager.settledPage) {
        val tujuan = PilTampil[pager.settledPage].ordinal
        if (tab != tujuan) tab = tujuan
    }
    LaunchedEffect(tab) {
        val i = PilTampil.indexOfFirst { it.ordinal == tab }
        if (i >= 0 && i != pager.currentPage) pager.animateScrollToPage(i)
    }

    Box(Modifier.fillMaxSize()) {
        Column(Modifier.fillMaxSize()) {
            // Halaman "Pesan dibintangi" memakai kepalanya sendiri
            // (panah kembali + judul), seperti rancangan layar 09.
            // Saat memilih chat, kepala beranda juga disembunyikan:
            // DaftarChat menaruh bilah aksinya tepat di atas layar.
            if (!modeBintang && !pilih.aktif.value) {
                KepalaBeranda(
                    modeCari = modeCari,
                    cari = cari,
                    onCari = { cari = it; onCariPesan(it) },
                    onMulaiCari = { modeCari = true },
                    onTutupCari = { modeCari = false; cari = ""; onBersihkanCari() },
                    onSetelan = { layarSetelan = true },
                )
                k.galat?.let { BarisGalat(it, onBersihkanGalat) }
                PilTab(
                    posisi = pager.currentPage + pager.currentPageOffsetFraction,
                    onPilih = { tab = it },
                )
                Spacer(Modifier.height(6.dp))
            }

            if (dialogPrivasi) {
                DialogPrivasi(
                    daftar = k.privasi,
                    onUbah = onSetPrivasi,
                    onTutup = { dialogPrivasi = false },
                )
            }

            if (dialogKomunitas) {
                DialogKomunitas(k.komunitas, onTutup = { dialogKomunitas = false })
            }

            if (dialogAkun) {
                DialogAkun(
                    ctx = ctxAman,
                    akunAktif = remember(dialogAkun) { Whatspett.akunAktif(ctxAman) },
                    daftar = remember(dialogAkun) { Whatspett.akunTersimpan(ctxAman) },
                    onTutup = { dialogAkun = false },
                )
            }

            if (dialogSimpan) {
                // Dihitung sekali saat dialog dibuka, di luar main thread:
                // walkTopDown() ke folder media menyusuri ribuan berkas.
                val ukuran by produceState<List<Pair<String, Long>>?>(null) {
                    value = withContext(Dispatchers.IO) {
                        listOf(
                            "Basis data" to File(ctxAman.filesDir, "whatspett.db").length(),
                            "Media" to ukuranFolder(File(ctxAman.filesDir, "media")),
                            "Cadangan" to ukuranFolder(File(ctxAman.filesDir, "cadangan")),
                            "Cache" to ukuranFolder(ctxAman.cacheDir),
                        )
                    }
                }
                LaunchedEffect(Unit) { daftarCadangan = Whatspett.daftarCadangan() }
                AlertDialog(
                    onDismissRequest = { dialogSimpan = false },
                    title = { Text("Penyimpanan") },
                    text = {
                        Column(Modifier.heightIn(max = 460.dp).verticalScroll(rememberScrollState())) {
                            if (ukuran == null) {
                                Text("Menghitung…", style = MaterialTheme.typography.bodySmall, color = W_TeksKedua)
                            }
                            ukuran.orEmpty().forEach { (label, b) ->
                                Row(Modifier.fillMaxWidth().padding(vertical = 4.dp)) {
                                    Text(label, modifier = Modifier.weight(1f))
                                    Text(ukuranTeks(b), color = W_TeksKedua)
                                }
                            }
                            Spacer(Modifier.height(8.dp))
                            Text(
                                "Cache aman dihapus. Media dan cadangan adalah data pesan, jadi tidak dihapus dari sini.",
                                style = MaterialTheme.typography.bodySmall,
                                color = W_TeksKedua,
                            )

                            if (daftarCadangan.isNotEmpty()) {
                                Spacer(Modifier.height(14.dp))
                                Text("Pulihkan riwayat", style = MaterialTheme.typography.labelLarge, color = W_Teks)
                                Text(
                                    "Memilih salinan akan mengganti riwayat yang ada sekarang. Perlu tutup dan buka ulang aplikasi.",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = W_TeksKedua,
                                    modifier = Modifier.padding(bottom = 6.dp),
                                )
                                daftarCadangan.forEach { c ->
                                    Row(
                                        Modifier.fillMaxWidth().padding(vertical = 4.dp),
                                        verticalAlignment = Alignment.CenterVertically,
                                    ) {
                                        Column(Modifier.weight(1f)) {
                                            Text(c.nama, style = MaterialTheme.typography.bodySmall, color = W_Teks)
                                            Text(
                                                ukuranTeks(c.ukuran) + " · " + formatTanggalJam(c.waktu),
                                                style = MaterialTheme.typography.labelSmall,
                                                color = W_TeksKedua,
                                            )
                                        }
                                        TextButton(onClick = { pulihkanNama = c.nama }) { Text("Pulihkan") }
                                    }
                                }
                            }
                        }
                    },
                    confirmButton = {
                        TextButton(onClick = {
                            dialogSimpan = false
                            // Hapus rekursif cache bisa makan waktu; jangan di main thread.
                            skopSimpan.launch {
                                withContext(Dispatchers.IO) {
                                    ctxAman.cacheDir.listFiles()?.forEach { it.deleteRecursively() }
                                }
                                Toast.makeText(ctxAman, "Cache dihapus", Toast.LENGTH_SHORT).show()
                            }
                        }) { Text("Hapus cache") }
                    },
                    dismissButton = {
                        TextButton(onClick = { dialogSimpan = false }) { Text("Tutup") }
                    },
                )
            }

            if (dialogToken) {
                AlertDialog(
                    onDismissRequest = { dialogToken = false },
                    title = { Text("Token server lokal") },
                    text = {
                        Column {
                            Text(
                                "Server kecil di 127.0.0.1:8770 dipakai halaman QR di laptop. " +
                                    "Token ini setara kata sandi: siapa pun yang memilikinya bisa " +
                                    "membaca chat lewat server lokal. Jangan dibagikan.",
                                style = MaterialTheme.typography.bodySmall,
                                color = W_TeksKedua,
                            )
                            Spacer(Modifier.height(10.dp))
                            Text(
                                tokenServer.ifEmpty { "belum tersedia — tunggu mesin siap" },
                                style = MaterialTheme.typography.bodyMedium,
                                color = W_Teks,
                            )
                        }
                    },
                    confirmButton = {
                        TextButton(onClick = {
                            if (tokenServer.isNotEmpty()) {
                                val cm = ctxAman.getSystemService(android.content.Context.CLIPBOARD_SERVICE)
                                    as android.content.ClipboardManager
                                cm.setPrimaryClip(
                                    android.content.ClipData.newPlainText("Token server", tokenServer),
                                )
                                android.widget.Toast.makeText(ctxAman, "Token disalin", android.widget.Toast.LENGTH_SHORT)
                                    .show()
                            }
                        }) { Text("Salin") }
                    },
                    dismissButton = {
                        TextButton(onClick = { dialogToken = false }) { Text("Tutup") }
                    },
                )
            }

            pulihkanNama?.let { nama ->
                AlertDialog(
                    onDismissRequest = { pulihkanNama = null },
                    title = { Text("Pulihkan riwayat?") },
                    text = {
                        Text(
                            "Riwayat saat ini akan diganti dengan salinan \"$nama\". " +
                                "Tutup dan buka ulang aplikasi agar berlaku.",
                        )
                    },
                    confirmButton = {
                        TextButton(onClick = {
                            Whatspett.mintaPulihkan(nama)
                            pulihkanNama = null
                            dialogSimpan = false
                            android.widget.Toast.makeText(
                                ctxAman,
                                "Tutup lalu buka ulang WhatsPett",
                                android.widget.Toast.LENGTH_LONG,
                            ).show()
                        }) { Text("Pulihkan") }
                    },
                    dismissButton = {
                        TextButton(onClick = { pulihkanNama = null }) { Text("Batal") }
                    },
                )
            }

            when {
                // Pencarian pesan dan daftar bintang menimpa isi
                // tab: keduanya menampilkan pesan dari SEMUA
                // percakapan, jadi bukan bagian dari tab mana pun.
                modeBintang -> DaftarPesanLintas(
                    judul = "Pesan Berbintang",
                    pesan = k.berbintang,
                    kosong = "Belum ada pesan yang dibintangi. Tekan lama sebuah pesan lalu pilih Bintangi.",
                    namaChat = { jid ->
                        k.chats.firstOrNull { it.jid == jid }
                            ?.let { judulChat(it.jid, it.nama, it.nomor) }
                            .orEmpty()
                    },
                    onBuka = onBuka,
                    modifier = Modifier.weight(1f),
                    onTutup = { modeBintang = false },
                    fotoChat = k.fotoOrang,
                )

                modeCari -> DaftarPesanLintas(
                    judul = if (k.cariKueri.isEmpty()) "Cari pesan" else "Hasil untuk \"${k.cariKueri}\"",
                    pesan = k.hasilCari,
                    kosong = if (cari.trim().isEmpty()) {
                        "Ketik kata kunci untuk mencari di seluruh percakapan."
                    } else {
                        "Tidak ada pesan yang cocok. Pesan sekali lihat memang tidak pernah ikut dicari."
                    },
                    namaChat = { jid ->
                        k.chats.firstOrNull { it.jid == jid }
                            ?.let { judulChat(it.jid, it.nama, it.nomor) }
                            .orEmpty()
                    },
                    onBuka = onBuka,
                    modifier = Modifier.weight(1f),
                    saring = saringCari,
                    onSaring = { saringCari = it },
                )

                Tab.entries[tab] == Tab.KONTAK -> TabKontak(
                    k = k,
                    onSimpanKontak = onSimpanKontak,
                    onBlokir = onBlokir,
                    onSematkanKontak = onSematkanKontak,
                    onSetStatus = onSetStatus,
                    onUbahNama = onUbahNamaKontak,
                    onSetNamaSaya = onSetNamaSaya,
                    modifier = Modifier.weight(1f),
                )

                Tab.entries[tab] == Tab.SALURAN -> TabSaluran(
                    daftar = k.saluran,
                    galat = k.galatSaluran,
                    onIkuti = onIkutiSaluran,
                    onSegarkan = onMuatSaluran,
                    modifier = Modifier.weight(1f),
                )

                // Chat/Status/Panggilan digeser seperti WhatsApp: satu
                // pager, jadi pil tab dan geseran selalu sinkron.
                else -> HorizontalPager(
                    state = pager,
                    modifier = Modifier.weight(1f),
                    userScrollEnabled = !modeCari && !modeBintang && !pilih.aktif.value,
                ) { hal ->
                    when (PilTampil[hal]) {
                        Tab.CHAT -> DaftarChat(
                            chats = k.chats,
                            saring = saring,
                            onSaring = { saring = it },
                            pilih = pilih,
                            ketik = k.ketik,
                            foto = k.fotoOrang,
                            onMuatFoto = onMuatFotoOrang,
                            onBuka = onBuka,
                            onArsip = onArsip,
                            onBisu = onBisu,
                            onSematChat = onSematChat,
                            onHapusChat = onHapusChat,
                            onHapusChatBanyak = onHapusChatBanyak,
                            onSiarkan = onSiarkan,
                            onBersihkanChat = onBersihkanChat,
                            onBlokir = onBlokir,
                            onKeluarGrup = onKeluarGrup,
                            diblokir = k.kontak.filter { it.diblokir }
                                .map { tanpaPerangkat(it.jid) }.toSet(),
                            onInfo = { c ->
                                if (c.jid.endsWith("@g.us")) {
                                    onMuatInfoGrup(c.jid)
                                    onMuatMintaGabung(c.jid)
                                    infoGrupJid = c.jid
                                } else {
                                    onMuatMedia(c.jid)
                                    infoKontakJid = c.jid
                                }
                            },
                            modifier = Modifier.fillMaxSize(),
                        )

                        Tab.STATUS -> TabStatus(
                            k = k,
                            onMuatStatus = onMuatStatus,
                            onKirimStatusTeks = onKirimStatusTeks,
                            onKirimStatusMedia = onKirimStatusMedia,
                            onTandaiStatusDibaca = onTandaiStatusDibaca,
                            onBalasStatus = onBalasStatus,
                            onReaksiStatus = onReaksiStatus,
                            onHapusStatus = onHapusStatus,
                            onMuatPenontonStatus = onMuatPenontonStatus,
                            onTutupPenontonStatus = onTutupPenontonStatus,
                            onMuatPrivasi = onMuatPrivasi,
                            onSetPrivasi = onSetPrivasi,
                            onKirimTeks = onKirimTeks,
                            onMuatSaluran = onMuatSaluran,
                            onIkutiSaluran = onIkutiSaluran,
                            modifier = Modifier.fillMaxSize(),
                        )

                        else -> TabPanggilan(
                            daftar = k.panggilan,
                            fotoOrang = k.fotoOrang,
                            onBuka = onBuka,
                            onMuatPanggilan = onMuatPanggilan,
                            modifier = Modifier.fillMaxSize(),
                        )
                    }
                }
            }
        }

        if (Tab.entries[tab] == Tab.CHAT && !modeCari) {            // Satu tombol mengambang: percakapan baru.
            Column(
                modifier = Modifier.align(Alignment.BottomEnd).padding(end = 18.dp, bottom = 18.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp),
                horizontalAlignment = Alignment.End,
            ) {
                var menuBuat by remember { mutableStateOf(false) }
                var dialogBuat by remember { mutableStateOf(false) }
                var dialogGabung by remember { mutableStateOf(false) }
                var dialogChatBaru by remember { mutableStateOf(false) }

                Box {
                    Surface(
                        onClick = { menuBuat = true },
                        shape = RoundedCornerShape(18.dp),
                        color = W_KacaNaik,
                        shadowElevation = 8.dp,
                        modifier = Modifier.size(54.dp),
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Icon(Icons.Filled.Edit, contentDescription = "Percakapan baru", tint = W_Teks, modifier = Modifier.size(22.dp))
                        }
                    }
                    MenuTema(expanded = menuBuat, onDismissRequest = { menuBuat = false }) {
                        DropdownMenuItem(
                            text = { Text("Chat baru") },
                            onClick = { menuBuat = false; dialogChatBaru = true },
                        )
                        DropdownMenuItem(
                            text = { Text("Buat grup") },
                            onClick = { menuBuat = false; dialogBuat = true },
                        )
                        DropdownMenuItem(
                            text = { Text("Gabung lewat tautan") },
                            onClick = { menuBuat = false; dialogGabung = true },
                        )
                    }
                }

                if (dialogBuat) {
                    DialogBuatGrup(
                        onTutup = { dialogBuat = false },
                        onBuat = { nama, peserta -> dialogBuat = false; onBuatGrup(nama, peserta) },
                    )
                }
                if (dialogGabung) {
                    DialogTeks(
                        judul = "Gabung grup",
                        label = "Tautan undangan",
                        awal = "",
                        onTutup = { dialogGabung = false },
                        onSimpan = { dialogGabung = false; onGabungGrup(it) },
                    )
                }
                if (dialogChatBaru) {
                    DialogChatBaru(
                        hasil = k.hasilCek,
                        onTutup = { dialogChatBaru = false },
                        onCek = onCekNomor,
                        onBuka = { h ->
                            dialogChatBaru = false
                            // Judul memakai nama kalau dikenal; JID
                            // mentah hanya dipakai sebagai jalan
                            // terakhir supaya layar tidak kosong.
                            onBuka(h.jid, judulChat(h.jid, h.nama))
                        },
                    )
                }
            }
        }

        if (layarSetelan) {
            LayarSetelan(
                k = k,
                onTutup = { layarSetelan = false },
                onBintang = { layarSetelan = false; modeBintang = true; onMuatBerbintang() },
                onKontak = { layarSetelan = false; tab = Tab.KONTAK.ordinal },
                onSaluran = { layarSetelan = false; tab = Tab.SALURAN.ordinal },
                onKomunitas = { layarSetelan = false; Whatspett.muatKomunitas(); dialogKomunitas = true },
                onPrivasi = { layarSetelan = false; onMuatPrivasi(); dialogPrivasi = true },
                onSetNamaSaya = onSetNamaSaya,
                onSetStatus = onSetStatus,
                onSegarkan = onSegarkan,
                onKeluar = onKeluar,
                onAkun = { layarSetelan = false; dialogAkun = true },
                onPenyimpanan = { dialogSimpan = true },
                onTokenServer = { tokenServer = Whatspett.tokenServer(); dialogToken = true },
                notifAktif = notifAktif,
                onNotifikasi = {
                    Notifikasi.aturAktif(ctxAman, !notifAktif)
                    notifAktif = !notifAktif
                },
                blokirTangkap = blokirTangkap,
                onBlokirTangkap = { aturBlokirTangkap(it) },
                kunciAplikasi = kunciAplikasi,
                onKunciAplikasi = { aturKunciAplikasi(it) },
                onBersihkanGalat = onBersihkanGalat,
            )
        }

        // Info kontak dari avatar daftar chat (1:1).
        infoKontakJid?.let { j ->
            val cChat = k.chats.firstOrNull { it.jid == j }
            val orang = k.kontak.firstOrNull { it.jid == j }
            LembarInfoKontak(
                nama = cChat?.let { judulChat(it.jid, it.nama, it.nomor) } ?: judulChat(j, ""),
                jid = j,
                tentang = orang?.tentang ?: "",
                foto = cChat?.fotoBerkas ?: orang?.fotoBerkas ?: "",
                bisu = cChat?.dibisukan == true,
                arsip = cChat?.diarsip == true,
                diblokir = orang?.diblokir == true,
                media = k.mediaChat,
                memuatMedia = k.memuatMedia,
                onTutup = { infoKontakJid = null; onBersihkanMedia() },
                onBisu = { onBisu(j, it) },
                onArsip = { onArsip(j, it) },
                onBlokir = { onBlokir(j, it) },
                onHapus = { infoKontakJid = null; onHapusChat(j) },
                // Daftar chat tidak punya posisi pesan untuk dituju.
                onKeMedia = { infoKontakJid = null },
                balasOtomatis = k.balasOtomatis.contains(j),
                aiSiap = k.ai.kunciAktifTerpasang && k.ai.status.isNotBlank(),
                onBalasOtomatis = { on -> Whatspett.aturBalasOtomatis(j, on) },
            )
        }

        // Info grup dari avatar daftar chat (grup).
        infoGrupJid?.let { j ->
            val info = k.infoGrup
            if (info != null && info.jid == j) {
                LembarInfoGrup(
                    info = info,
                    onTutup = { infoGrupJid = null },
                    onUbah = { apa, nilai -> onUbahGrup(j, apa, nilai) },
                    onUbahPeserta = { aksi, peserta -> onUbahPeserta(j, aksi, peserta) },
                    onKeluar = { infoGrupJid = null; onKeluarGrup(j) },
                    mintaGabung = k.mintaGabung,
                    onPutuskanGabung = { peserta, setuju ->
                        onPutuskanGabung(j, peserta, setuju)
                    },
                    onBuatUlangTautan = { onBuatUlangTautan(j) },
                    foto = k.fotoOrang,
                    onMuatFoto = onMuatFotoOrang,
                    onBuka = { a, b -> infoGrupJid = null; onBuka(a, b) },
                    onCari = { infoGrupJid = null },
                )
            } else {
                ModalBottomSheet(
                    onDismissRequest = { infoGrupJid = null },
                    sheetState = rememberModalBottomSheetState(),
                ) {
                    Row(
                        Modifier.fillMaxWidth().padding(28.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text(
                            "Memuat info grup…",
                            style = MaterialTheme.typography.bodyMedium,
                            color = W_TeksKedua,
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun KepalaBeranda(
    modeCari: Boolean,
    onSetelan: () -> Unit,
    cari: String,
    onCari: (String) -> Unit,
    onMulaiCari: () -> Unit,
    onTutupCari: () -> Unit,
) {
    var menu by remember { mutableStateOf(false) }
    var konfirmasiHapusSemua by remember { mutableStateOf(false) }

    Row(
        modifier = Modifier.fillMaxWidth().height(64.dp).padding(horizontal = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (modeCari) {
            Surface(
                color = W_KacaNaik,
                shape = CircleShape,
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.weight(1f),
            ) {
                Box(Modifier.padding(horizontal = 16.dp, vertical = 10.dp)) {
                    if (cari.isEmpty()) {
                        Text("Cari chat", style = MaterialTheme.typography.bodyMedium, color = W_TeksRedup)
                    }
                    BasicTextField(
                        value = cari,
                        onValueChange = onCari,
                        singleLine = true,
                        textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                        cursorBrush = SolidColor(W_Langit),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }
            IconButton(onClick = onTutupCari) {
                Icon(Icons.Filled.Close, contentDescription = "Tutup pencarian", tint = W_OnLatar)
            }
        } else {
            Spacer(Modifier.width(4.dp))
            LogoWordmark()
            Spacer(Modifier.weight(1f))
            IconButton(onClick = onMulaiCari) {
                Icon(Icons.Filled.Search, contentDescription = "Cari chat", tint = W_OnLatar)
            }
            Box {
                IconButton(onClick = { menu = true }) {
                    Icon(Icons.Filled.MoreVert, contentDescription = "Menu", tint = W_OnLatar)
                }
                MenuTema(expanded = menu, onDismissRequest = { menu = false }) {
                    DropdownMenuItem(
                        text = { Text("Setelan") },
                        leadingIcon = { Icon(Icons.Filled.Settings, contentDescription = null) },
                        onClick = { menu = false; onSetelan() },
                    )
                    DropdownMenuItem(
                        text = { Text("Hapus semua chat", color = W_Bahaya) },
                        leadingIcon = { Icon(Icons.Filled.Delete, contentDescription = null, tint = W_Bahaya) },
                        onClick = { menu = false; konfirmasiHapusSemua = true },
                    )
                }
            }
        }
    }
    if (konfirmasiHapusSemua) {
        AlertDialog(
            onDismissRequest = { konfirmasiHapusSemua = false },
            title = { Text("Hapus semua chat?") },
            text = {
                Text(
                    "Semua pesan di setiap percakapan akan dihapus dari perangkat ini. " +
                        "Daftar chat dan kontaknya tetap ada, kosong. " +
                        "Percakapan di HP primer tidak terpengaruh.",
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    konfirmasiHapusSemua = false
                    Whatspett.bersihkanSemuaChat()
                }) { Text("Hapus", color = W_Bahaya) }
            },
            dismissButton = {
                TextButton(onClick = { konfirmasiHapusSemua = false }) { Text("Batal") }
            },
        )
    }
}

/** Jumlah ukuran semua berkas di dalam folder (0 kalau tidak ada). */
private fun ukuranFolder(f: File): Long =
    if (f.exists()) f.walkTopDown().filter { it.isFile }.sumOf { it.length() } else 0L

/** Ukuran dalam satuan yang mudah dibaca. */
private fun ukuranTeks(b: Long): String = when {
    b >= 1024L * 1024 * 1024 -> "%.1f GB".format(b / (1024.0 * 1024 * 1024))
    b >= 1024L * 1024 -> "%.1f MB".format(b / (1024.0 * 1024))
    b >= 1024L -> "%.0f KB".format(b / 1024.0)
    else -> "$b B"
}

@Composable
private fun PilTab(posisi: Float, onPilih: (Int) -> Unit) {
    val n = PilTampil.size
    val jarak = 8.dp
    val tinggi = 48.dp
    BoxWithConstraints(modifier = Modifier.fillMaxWidth().padding(horizontal = 14.dp)) {
        val lebar = (maxWidth - jarak * (n - 1)) / n
        // Pil penanda BERGESER mengikuti geseran pager (posisi pecahan
        // `currentPage + offset`), bukan melompat setelah halaman
        // selesai berganti.
        Box(
            Modifier
                .offset(x = (lebar + jarak) * posisi.coerceIn(0f, (n - 1).toFloat()))
                .width(lebar)
                .height(tinggi)
                // Rancangan memakai pil KAPSUL penuh, bukan sudut 14dp.
                .background(W_PilAktif, RoundedCornerShape(50)),
        )
        val dekat = kotlin.math.round(posisi).toInt().coerceIn(0, n - 1)
        Row(
            modifier = Modifier.fillMaxWidth().height(tinggi),
            horizontalArrangement = Arrangement.spacedBy(jarak),
        ) {
            PilTampil.forEachIndexed { i, t ->
                val hidup = i == dekat
                Surface(
                    onClick = { onPilih(t.ordinal) },
                    shape = RoundedCornerShape(50),
                    color = Color.Transparent,
                    contentColor = if (hidup) W_Teks else W_OnLatar,
                    border = null,
                    modifier = Modifier.weight(1f).fillMaxHeight(),
                ) {
                    Row(
                        modifier = Modifier.fillMaxSize(),
                        horizontalArrangement = Arrangement.Center,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        // Rancangan memakai IKON BERGARIS di atas lanskap,
                        // dan ikon pil aktif sewarna tulisannya (navy).
                        Icon(
                            when (t) {
                                Tab.CHAT -> IkonChatGaris
                                Tab.KONTAK -> Icons.Filled.Person
                                Tab.SALURAN -> Icons.Filled.Share
                                // Rancangan: lingkaran berisi centang jadi
                                // padat saat pilnya aktif, bergaris saat tidak.
                                Tab.STATUS -> if (hidup) Icons.Filled.CheckCircle else IkonCekGaris
                                Tab.PANGGL -> IkonTelepon
                            },
                            contentDescription = null,
                            tint = if (hidup) W_Teks else W_OnLatar,
                            modifier = Modifier.size(18.dp),
                        )
                        Spacer(Modifier.width(6.dp))
                        Text(
                            t.label,
                            style = MaterialTheme.typography.labelLarge.copy(fontSize = 15.5.sp),
                            fontWeight = FontWeight.SemiBold,
                            maxLines = 1,
                        )
                    }
                }
            }
        }
    }
}

/**
 * Ikon sekali lihat khas WhatsApp: lingkaran dengan angka "1" dan
 * panah melingkar di kiri. Digambar sebagai vektor (bukan aset
 * Google/Meta) supaya tidak membawa berkas berhak cipta.
 */
private val IkonSekali: ImageVector = ImageVector.Builder(
    name = "Sekali",
    defaultWidth = 24.dp,
    defaultHeight = 24.dp,
    viewportWidth = 24f,
    viewportHeight = 24f,
).apply {
    // Lingkaran tipis
    path(
        stroke = SolidColor(Color.Black),
        strokeLineWidth = 1.8f,
    ) {
        moveTo(12f, 3f)
        curveTo(16.97f, 3f, 21f, 7.03f, 21f, 12f)
        curveTo(21f, 16.97f, 16.97f, 21f, 12f, 21f)
        curveTo(7.03f, 21f, 3f, 16.97f, 3f, 12f)
        curveTo(3f, 7.03f, 7.03f, 3f, 12f, 3f)
        close()
    }
    // Panah melingkar setengah lingkaran di kiri bawah + mata panah
    path(
        stroke = SolidColor(Color.Black),
        strokeLineWidth = 1.8f,
        strokeLineCap = androidx.compose.ui.graphics.StrokeCap.Round,
    ) {
        moveTo(4.2f, 13.6f)
        curveTo(4.8f, 16.6f, 7.4f, 18.9f, 10.6f, 19.3f)
    }
    path(
        stroke = SolidColor(Color.Black),
        strokeLineWidth = 1.8f,
        strokeLineCap = androidx.compose.ui.graphics.StrokeCap.Round,
    ) {
        moveTo(4.5f, 10.6f)
        lineTo(4.2f, 13.7f)
        lineTo(7.2f, 14.4f)
    }
    // Angka "1"
    path(
        stroke = SolidColor(Color.Black),
        strokeLineWidth = 1.8f,
        strokeLineCap = androidx.compose.ui.graphics.StrokeCap.Round,
    ) {
        moveTo(10.4f, 8.4f)
        lineTo(12.4f, 7.2f)
        lineTo(12.4f, 16.2f)
    }
}.build()

/** Ikon "Arsipkan": kotak berpenutup dengan panah masuk (seperti WhatsApp). */
private val IkonArsip: ImageVector = ImageVector.Builder(
    name = "Arsip",
    defaultWidth = 24.dp,
    defaultHeight = 24.dp,
    viewportWidth = 24f,
    viewportHeight = 24f,
).apply {
    // Penutup.
    path(stroke = SolidColor(Color.Black), strokeLineWidth = 1.8f, strokeLineCap = StrokeCap.Round) {
        moveTo(3.5f, 4.5f)
        lineTo(20.5f, 4.5f)
    }
    // Badan kotak (mulut terbuka di atas).
    path(stroke = SolidColor(Color.Black), strokeLineWidth = 1.8f, strokeLineCap = StrokeCap.Round) {
        moveTo(5f, 7.5f)
        lineTo(5f, 19f)
        lineTo(19f, 19f)
        lineTo(19f, 7.5f)
    }
    // Panah masuk.
    path(stroke = SolidColor(Color.Black), strokeLineWidth = 1.8f, strokeLineCap = StrokeCap.Round) {
        moveTo(12f, 8f)
        lineTo(12f, 14.5f)
        moveTo(9f, 11.5f)
        lineTo(12f, 14.5f)
        lineTo(15f, 11.5f)
    }
}.build()

/** Ikon gelembung chat (tidak ada di material-icons-core). */
private val IkonChat: ImageVector = ImageVector.Builder(
    name = "Chat",
    defaultWidth = 24.dp,
    defaultHeight = 24.dp,
    viewportWidth = 24f,
    viewportHeight = 24f,
).apply {
    path(fill = SolidColor(Color.Black)) {
        moveTo(20f, 2f)
        lineTo(4f, 2f)
        curveTo(2.9f, 2f, 2.01f, 2.9f, 2.01f, 4f)
        lineTo(2f, 22f)
        lineTo(6f, 18f)
        lineTo(20f, 18f)
        curveTo(21.1f, 18f, 22f, 17.1f, 22f, 16f)
        lineTo(22f, 4f)
        curveTo(22f, 2.9f, 21.1f, 2f, 20f, 2f)
        close()
    }
}.build()

// ---------------- Hasil lintas percakapan (cari & bintang) ----------------

/** Bilah saring pada layar hasil pencarian. */
private enum class SaringCari(val label: String) {
    SEMUA("Semua"),
    MEDIA("Media"),
    TAUTAN("Tautan"),
    DOKUMEN("Dokumen"),
}

/**
 * Benar bila [p] cocok dengan saringan [saring] (indeks [SaringCari]).
 *
 * Penyaringan di sisi tampilan karena hasil pencarian dari Go sudah
 * dibatasi jumlahnya; memfilter ulang di SQL tidak menambah apa pun.
 */
internal fun cocokSaring(p: Pesan, saring: Int): Boolean = when (saring) {
    SaringCari.MEDIA.ordinal -> p.jenis == "gambar" || p.jenis == "video" ||
        p.jenis == "ptv" || p.jenis == "gif" || p.jenis == "stiker"
    SaringCari.TAUTAN.ordinal -> p.teks.contains("http://") ||
        p.teks.contains("https://") || p.teks.contains("www.")
    SaringCari.DOKUMEN.ordinal -> p.jenis == "dokumen"
    else -> true
}

/**
 * Daftar pesan dari SEMUA percakapan, dipakai oleh pencarian dan
 * daftar pesan berbintang.
 *
 * Menekan satu baris membuka percakapan asalnya. Isi pesan sekali
 * lihat tidak pernah sampai ke sini: Go tidak mengembalikannya
 * untuk pencarian, dan pesan berbintang sekali lihat tetap tampil
 * sebagai label, bukan isi.
 */
@Composable
private fun DaftarPesanLintas(
    judul: String,
    pesan: List<Pesan>,
    kosong: String,
    namaChat: (String) -> String,
    onBuka: (String, String) -> Unit,
    modifier: Modifier = Modifier,
    saring: Int = -1,
    onSaring: (Int) -> Unit = {},
    // Judul di kepala layar (rancangan layar 09) menggantikan kepala
    // beranda biasa, jadi halaman ini butuh jalan kembali.
    onTutup: (() -> Unit)? = null,
    // Foto profil per chat, supaya kartu berbintang memakai foto asli.
    fotoChat: Map<String, String> = emptyMap(),
) {
    // `saring < 0` berarti tanpa bilah saring (dipakai daftar bintang).
    val tampil = if (saring >= 0) pesan.filter { cocokSaring(it, saring) } else pesan
    Column(modifier.fillMaxSize()) {
        Row(
            Modifier.fillMaxWidth().padding(start = if (onTutup != null) 6.dp else 16.dp, end = 12.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            if (onTutup != null) {
                IconButton(onClick = onTutup) {
                    Icon(
                        Icons.AutoMirrored.Filled.ArrowBack,
                        contentDescription = "Kembali",
                        tint = W_OnLatar,
                    )
                }
            }
            Text(
                judul,
                style = if (onTutup != null) {
                    MaterialTheme.typography.titleLarge
                } else {
                    MaterialTheme.typography.titleSmall
                },
                color = W_OnLatar,
                modifier = Modifier.weight(1f).padding(vertical = 6.dp),
            )
        }

        if (saring >= 0) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState())
                    .padding(horizontal = 12.dp, vertical = 2.dp),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                SaringCari.entries.forEach { s ->
                    val hidup = s.ordinal == saring
                    Surface(
                        onClick = { onSaring(s.ordinal) },
                        shape = CircleShape,
                        color = if (hidup) W_PilAktif else Color.Transparent,
                        contentColor = if (hidup) W_Teks else W_OnLatar,
                        border = if (hidup) null else BorderStroke(1.dp, W_OnLatar.copy(alpha = 0.4f)),
                    ) {
                        Text(
                            s.label,
                            style = MaterialTheme.typography.labelMedium,
                            modifier = Modifier.padding(horizontal = 12.dp, vertical = 6.dp),
                        )
                    }
                }
            }
        }

        if (tampil.isEmpty()) {
            KosongKaca(judul = "Tidak ada hasil", isi = kosong)
        } else {
            LazyColumn(contentPadding = PaddingValues(top = 2.dp, bottom = 24.dp)) {
                items(tampil, key = { "${it.chatJid}|${it.id}" }) { p ->
                    val kartu = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 12.dp, vertical = 3.dp)
                    if (onTutup != null) {
                        // Rancangan layar 09: nama + jam di atas kartu,
                        // isi pesan dikutip di bawahnya, bintang di kanan.
                        Surface(
                            color = W_Kaca,
                            shape = RoundedCornerShape(16.dp),
                            border = BorderStroke(1.dp, W_KacaTepi),
                            modifier = kartu,
                        ) {
                            Column(
                                Modifier
                                    .fillMaxWidth()
                                    .combinedClickable(onClick = {
                                        onBuka(p.chatJid, namaChat(p.chatJid).ifEmpty { nomorRapi(p.chatJid) })
                                    })
                                    .padding(12.dp),
                            ) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Avatar(
                                        nama = namaChat(p.chatJid).ifEmpty { nomorRapi(p.chatJid) },
                                        jid = p.chatJid,
                                        ukuran = 38.dp,
                                        foto = fotoChat[tanpaPerangkat(p.chatJid)].orEmpty(),
                                    )
                                    Spacer(Modifier.width(10.dp))
                                    Text(
                                        namaChat(p.chatJid).ifEmpty { nomorRapi(p.chatJid) },
                                        style = MaterialTheme.typography.titleSmall,
                                        color = W_Teks,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                        modifier = Modifier.weight(1f),
                                    )
                                    Text(
                                        waktuRapi(p.waktu),
                                        style = MaterialTheme.typography.labelSmall,
                                        color = W_TeksRedup,
                                    )
                                }
                                Spacer(Modifier.height(8.dp))
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    // Isi pesan sebagai kartu kecil bertepi,
                                    // seperti rancangan.
                                    Surface(
                                        color = W_KacaNaik,
                                        shape = RoundedCornerShape(12.dp),
                                        border = BorderStroke(1.dp, W_KacaTepi),
                                        modifier = Modifier.weight(1f),
                                    ) {
                                        Row(
                                            Modifier.padding(horizontal = 10.dp, vertical = 8.dp),
                                            verticalAlignment = Alignment.CenterVertically,
                                        ) {
                                            if (p.jenis == "dokumen") {
                                                Box(
                                                    Modifier
                                                        .size(34.dp)
                                                        .clip(RoundedCornerShape(8.dp))
                                                        .background(Color(0xFFE2574C)),
                                                    contentAlignment = Alignment.Center,
                                                ) {
                                                    Text(
                                                        p.mediaNama.substringAfterLast('.', "DOC")
                                                            .uppercase().take(3).ifEmpty { "DOC" },
                                                        style = MaterialTheme.typography.labelSmall,
                                                        color = Color.White,
                                                        fontWeight = FontWeight.Bold,
                                                    )
                                                }
                                                Spacer(Modifier.width(8.dp))
                                                Column {
                                                    Text(
                                                        p.mediaNama.ifEmpty { "Dokumen" },
                                                        style = MaterialTheme.typography.bodyMedium,
                                                        color = W_Teks,
                                                        maxLines = 1,
                                                        overflow = TextOverflow.Ellipsis,
                                                    )
                                                    Text(
                                                        listOfNotNull(
                                                            ukuranRapi(p.mediaUkuran).ifEmpty { null },
                                                            p.mediaNama.substringAfterLast('.', "").uppercase().ifEmpty { null },
                                                        ).joinToString(" • "),
                                                        style = MaterialTheme.typography.labelSmall,
                                                        color = W_TeksRedup,
                                                    )
                                                }
                                            } else {
                                                Text(
                                                    p.teks.ifEmpty { "[" + labelJenis(p.jenis) + "]" },
                                                    style = MaterialTheme.typography.bodyMedium,
                                                    color = W_Teks,
                                                    maxLines = 3,
                                                    overflow = TextOverflow.Ellipsis,
                                                )
                                            }
                                        }
                                    }
                                    Spacer(Modifier.width(10.dp))
                                    Icon(
                                        Icons.Filled.Star,
                                        contentDescription = "Dibintangi",
                                        tint = Color(0xFFF2C14E),
                                        modifier = Modifier.size(20.dp),
                                    )
                                }
                            }
                        }
                    } else {
                    Surface(
                        color = W_KacaTipis,
                        shape = RoundedCornerShape(16.dp),
                        border = BorderStroke(1.dp, W_KacaTepi),
                        modifier = kartu,
                    ) {
                        Column(
                            Modifier
                                .fillMaxWidth()
                                .combinedClickable(onClick = {
                                    // Judul yang dibuka memakai nama
                                    // percakapan asalnya, bukan JID mentah.
                                    onBuka(p.chatJid, namaChat(p.chatJid).ifEmpty { nomorRapi(p.chatJid) })
                                })
                                .padding(10.dp),
                        ) {
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Avatar(
                                    nama = namaChat(p.chatJid).ifEmpty { nomorRapi(p.chatJid) },
                                    jid = p.chatJid,
                                    ukuran = 40.dp,
                                )
                                Spacer(Modifier.width(10.dp))
                                Column(Modifier.weight(1f)) {
                                    Text(
                                        namaChat(p.chatJid).ifEmpty { nomorRapi(p.chatJid) },
                                        style = MaterialTheme.typography.titleSmall,
                                        color = W_Teks,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                    Spacer(Modifier.height(2.dp))
                                    Row(verticalAlignment = Alignment.CenterVertically) {
                                        // Kutipan bergaris aksen, seperti
                                        // kutipan gelembung di rancangan.
                                        Box(
                                            Modifier
                                                .width(3.dp)
                                                .height(34.dp)
                                                .clip(RoundedCornerShape(2.dp))
                                                .background(W_Langit),
                                        )
                                        Spacer(Modifier.width(8.dp))
                                        Column(Modifier.weight(1f)) {
                                            Text(
                                                if (p.dariSaya) "Kamu" else p.nama.ifEmpty { nomorRapi(p.pengirim) },
                                                style = MaterialTheme.typography.labelMedium,
                                                color = W_Langit,
                                                maxLines = 1,
                                                overflow = TextOverflow.Ellipsis,
                                            )
                                            Text(
                                                // `teks` dari Go sudah berupa label untuk
                                                // pesan sekali lihat, jadi aman ditampilkan.
                                                p.teks.ifEmpty { "[" + labelJenis(p.jenis) + "]" },
                                                style = MaterialTheme.typography.bodyMedium,
                                                color = W_Teks,
                                                maxLines = 2,
                                                overflow = TextOverflow.Ellipsis,
                                            )
                                        }
                                    }
                                }
                                Spacer(Modifier.width(8.dp))
                                Column(horizontalAlignment = Alignment.End) {
                                    Text(
                                        waktuRapi(p.waktu),
                                        style = MaterialTheme.typography.labelSmall,
                                        color = W_TeksRedup,
                                    )
                                    if (p.bintang) {
                                        Spacer(Modifier.height(4.dp))
                                        Icon(
                                            Icons.Filled.Star,
                                            contentDescription = "Dibintangi",
                                            tint = Color(0xFFF2C14E),
                                            modifier = Modifier.size(16.dp),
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
}

// ---------------- Daftar chat ----------------

@Composable
private fun DaftarChat(
    chats: List<Chat>,
    saring: Int,
    onSaring: (Int) -> Unit,
    // Mode pilih dipegang [Beranda] supaya bilah atas aplikasi ikut
    // berganti saat memilih (lihat PilihDaftar).
    pilih: PilihDaftar,
    ketik: Map<String, String>,
    foto: Map<String, String> = emptyMap(),
    onMuatFoto: (String) -> Unit = {},
    onBuka: (String, String) -> Unit,
    onArsip: (String, Boolean) -> Unit,
    onBisu: (String, Boolean) -> Unit,
    onSematChat: (String, Boolean) -> Unit,
    onHapusChat: (String) -> Unit,
    onHapusChatBanyak: (List<String>) -> Unit,
    onSiarkan: (List<String>, String) -> Unit = { _, _ -> },
    onBersihkanChat: (String) -> Unit = {},
    onBlokir: (String, Boolean) -> Unit = { _, _ -> },
    onKeluarGrup: (String) -> Unit = {},
    // JID (tanpa perangkat) kontak yang diblokir, untuk menu 1:1.
    diblokir: Set<String> = emptySet(),
    // Ketuk avatar → info kontak / info grup.
    onInfo: (Chat) -> Unit = {},
    modifier: Modifier = Modifier,
) {
    var modePilih by pilih.aktif
    var terpilih by pilih.terpilih
    var konfirmasiHapus by remember { mutableStateOf(false) }
    var dialogSiaran by remember { mutableStateOf(false) }
    var labelUntuk by remember { mutableStateOf<String?>(null) }

    val ctxKunci = LocalContext.current

    // Label chat: penanda LOKAL per percakapan (mis. "keluarga",
    // "kerja"). WhatsApp menyimpannya di server lewat app-state, dan
    // whatsmeow belum bisa menyamakannya — jadi disimpan di sini.
    val prefLabel = remember {
        ctxKunci.getSharedPreferences("label_chat", android.content.Context.MODE_PRIVATE)
    }
    var labels by remember { mutableStateOf(bacaLabel(prefLabel)) }
    fun simpanLabel(j: String, t: String) {
        if (t.isBlank()) prefLabel.edit().remove(j).apply()
        else prefLabel.edit().putString(j, t).apply()
        labels = bacaLabel(prefLabel)
    }

    // Kunci chat: daftar JID yang dikunci, disimpan lokal. Membuka
    // chat terkunci (atau membuka kuncinya) minta PIN/pola perangkat.
    val kmKunci = remember {
        ctxKunci.getSystemService(android.content.Context.KEYGUARD_SERVICE)
            as? android.app.KeyguardManager
    }
    val prefKunci = remember {
        ctxKunci.getSharedPreferences("kunci_chat", android.content.Context.MODE_PRIVATE)
    }
    var terkunci by remember {
        mutableStateOf(prefKunci.getStringSet("jid", emptySet())?.toSet() ?: emptySet())
    }
    var menungguBuka by remember { mutableStateOf<Pair<String, String>?>(null) }
    var menungguLepas by remember { mutableStateOf<String?>(null) }

    // "Tandai belum dibaca": WhatsApp asli menandainya lewat app-state,
    // dan whatsmeow belum terbukti bisa menyamakannya ke HP primer.
    // Karena itu penanda ini LOKAL — disimpan di perangkat dan hilang
    // begitu chat dibuka, sama seperti batas yang didokumentasikan.
    val prefBelum = remember {
        ctxKunci.getSharedPreferences("belum_dibaca_lokal", android.content.Context.MODE_PRIVATE)
    }
    var belumLokal by remember {
        mutableStateOf(prefBelum.getStringSet("jid", emptySet())?.toSet() ?: emptySet())
    }
    fun tandaiBelum(j: String, on: Boolean) {
        val s = if (on) belumLokal + j else belumLokal - j
        prefBelum.edit().putStringSet("jid", s).apply()
        belumLokal = s
    }
    // Satu chat dihitung sekali: yang benar-benar belum dibaca di server
    // sudah masuk hitungan pertama, jadi yang lokal hanya yang belum ada.
    // Saluran tidak ikut daftar chat, jadi belum-dibacanya juga tidak
    // boleh menggelembungkan pil "Belum dibaca".
    val belumTotal = chats.filterNot { it.jid.endsWith("@newsletter") }
        .let { cs ->
            cs.sumOf { it.belumDibaca } + cs.count { it.belumDibaca == 0 && it.jid in belumLokal }
        }

    fun simpanKunci(s: Set<String>) {
        prefKunci.edit().putStringSet("jid", s).apply()
        terkunci = s
    }

    val mintaKunci = rememberLauncherForActivityResult(
        ActivityResultContracts.StartActivityForResult(),
    ) { hasil ->
        val ok = hasil.resultCode == android.app.Activity.RESULT_OK
        val buka = menungguBuka
        val lepas = menungguLepas
        menungguBuka = null
        menungguLepas = null
        if (ok) {
            buka?.let { onBuka(it.first, it.second) }
            lepas?.let { simpanKunci(terkunci - it) }
        }
    }

    fun mintaKonfirmasi(buka: Pair<String, String>? = null, lepas: String? = null) {
        val niat = if (kmKunci?.isDeviceSecure == true) {
            kmKunci.createConfirmDeviceCredentialIntent(
                "Chat terkunci",
                "Konfirmasi untuk melanjutkan",
            )
        } else {
            null
        }
        if (niat == null) {
            // Tanpa kunci layar tidak ada yang bisa memverifikasi.
            buka?.let { onBuka(it.first, it.second) }
            lepas?.let { simpanKunci(terkunci - it) }
            return
        }
        menungguBuka = buka
        menungguLepas = lepas
        mintaKunci.launch(niat)
    }

    fun bukaChat(j: String, t: String) {
        // Membuka chat otomatis mencabut penanda "belum dibaca" lokal.
        if (j in belumLokal) tandaiBelum(j, false)
        if (j in terkunci) mintaKonfirmasi(buka = j to t) else onBuka(j, t)
    }

    fun ubahKunci(j: String) {
        if (j in terkunci) {
            mintaKonfirmasi(lepas = j)
            return
        }
        if (kmKunci?.isDeviceSecure != true) {
            android.widget.Toast.makeText(
                ctxKunci,
                "Atur PIN atau pola layar lebih dulu",
                android.widget.Toast.LENGTH_LONG,
            ).show()
            return
        }
        simpanKunci(terkunci + j)
    }

    // Chat yang sudah tidak ada lagi tidak perlu ikut terpilih.
    LaunchedEffect(chats) {
        if (modePilih) {
            val ada = chats.map { it.jid }.toSet()
            terpilih = terpilih.intersect(ada)
        }
    }

    // Arsip: chat yang diarsipkan disembunyikan dari daftar utama dan
    // hanya muncul setelah baris "Diarsipkan" dibuka (seperti WhatsApp).
    var arsipTerbuka by remember { mutableStateOf(false) }
    val jmlArsip = chats.count { it.diarsip && !it.jid.endsWith("@newsletter") }

    val tampil = chats.filter { c ->
        val kanal = c.jid.endsWith("@newsletter")
        when {
            arsipTerbuka -> c.diarsip && !kanal
            c.diarsip -> false
            // Kanal tidak pernah muncul di daftar chat: namanya tidak
            // pernah diambil dari server, jadi barisnya dulu berangka.
            // Saluran dibuka lewat Setelan → Saluran.
            kanal -> false
            else -> when (Saring.entries[saring]) {
                Saring.SEMUA -> true
                Saring.BELUM -> c.belumDibaca > 0 || c.jid in belumLokal
                Saring.GRUP -> c.jid.endsWith("@g.us")
                Saring.FAVORIT -> c.disematkan
            }
        }
    }

    Column(modifier) {
        if (modePilih) {
            // Bilah aksi di ATAS, seperti WhatsApp: tekan lama langsung
            // membuka pilihan, bukan menu sembulan yang menutupi chat.
            var menuPilih by remember { mutableStateOf(false) }
            val dipilih = tampil.filter { it.jid in terpilih }
            val satu = dipilih.size == 1
            // Bilah aksi menggantikan kepala beranda (lihat Beranda):
            // tinggi 64 dp sama dengan KepalaBeranda supaya perpindahan
            // mode tidak menggeser daftar.
            Surface(color = W_PadatNaik, modifier = Modifier.fillMaxWidth()) {
                Row(
                    Modifier.fillMaxWidth().height(64.dp)
                        .padding(start = 4.dp, end = 8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    IconButton(onClick = { modePilih = false; terpilih = emptySet() }) {
                        Icon(
                            Icons.AutoMirrored.Filled.ArrowBack,
                            contentDescription = "Tutup pilihan",
                            tint = W_Teks,
                        )
                    }
                    Text(
                        "${terpilih.size} dipilih",
                        style = MaterialTheme.typography.titleSmall,
                        color = W_Teks,
                        modifier = Modifier.weight(1f),
                    )
                    IconButton(
                        enabled = terpilih.isNotEmpty(),
                        onClick = {
                            terpilih.forEach { j ->
                                val skrg = dipilih.firstOrNull { it.jid == j }
                                onArsip(j, skrg?.diarsip != true)
                            }
                            modePilih = false
                            terpilih = emptySet()
                        },
                    ) {
                        Icon(IkonArsip, contentDescription = "Arsipkan", tint = W_Langit)
                    }
                    IconButton(
                        enabled = terpilih.isNotEmpty(),
                        onClick = { konfirmasiHapus = true },
                    ) {
                        Icon(Icons.Filled.Delete, contentDescription = "Hapus", tint = W_Bahaya)
                    }
                    Box {
                        IconButton(onClick = { menuPilih = true }) {
                            Icon(Icons.Filled.MoreVert, contentDescription = "Lainnya", tint = W_Teks)
                        }
                        MenuTema(expanded = menuPilih, onDismissRequest = { menuPilih = false }) {
                            DropdownMenuItem(
                                text = { Text("Siarkan") },
                                leadingIcon = { Icon(Icons.AutoMirrored.Filled.Send, contentDescription = null) },
                                onClick = { menuPilih = false; dialogSiaran = true },
                            )
                            DropdownMenuItem(
                                text = { Text("Tandai belum dibaca") },
                                onClick = {
                                    menuPilih = false
                                    terpilih.forEach { j -> tandaiBelum(j, true) }
                                    modePilih = false
                                    terpilih = emptySet()
                                },
                            )
                            DropdownMenuItem(
                                text = { Text("Bisukan") },
                                onClick = {
                                    menuPilih = false
                                    terpilih.forEach { j ->
                                        val skrg = dipilih.firstOrNull { it.jid == j }
                                        onBisu(j, skrg?.dibisukan != true)
                                    }
                                    modePilih = false
                                    terpilih = emptySet()
                                },
                            )
                            if (satu) {
                                val jSatuSemat = terpilih.firstOrNull()
                                val sedangSemat = dipilih.firstOrNull { it.jid == jSatuSemat }?.disematkan == true
                                DropdownMenuItem(
                                    text = { Text(if (sedangSemat) "Lepas sematan" else "Sematkan chat") },
                                    leadingIcon = {
                                        Icon(Icons.Filled.Star, contentDescription = null)
                                    },
                                    onClick = {
                                        menuPilih = false
                                        jSatuSemat?.let { onSematChat(it, !sedangSemat) }
                                        modePilih = false
                                        terpilih = emptySet()
                                    },
                                )
                                DropdownMenuItem(
                                    text = { Text("Kunci chat") },
                                    leadingIcon = { Icon(Icons.Filled.Lock, contentDescription = null) },
                                    onClick = {
                                        menuPilih = false
                                        terpilih.firstOrNull()?.let { ubahKunci(it) }
                                        modePilih = false
                                        terpilih = emptySet()
                                    },
                                )
                                DropdownMenuItem(
                                    text = { Text("Beri label") },
                                    leadingIcon = { Icon(Icons.Filled.Edit, contentDescription = null) },
                                    onClick = {
                                        menuPilih = false
                                        labelUntuk = terpilih.firstOrNull()
                                    },
                                )
                                // Hapus label langsung dari menu, tanpa
                                // harus membuka dialog lalu mengosongkan
                                // kolomnya.
                                val jSatu = terpilih.firstOrNull()
                                if (jSatu != null && !labels[jSatu].isNullOrBlank()) {
                                    DropdownMenuItem(
                                        text = { Text("Hapus label", color = W_Bahaya) },
                                        leadingIcon = {
                                            Icon(Icons.Filled.Delete, contentDescription = null, tint = W_Bahaya)
                                        },
                                        onClick = {
                                            menuPilih = false
                                            simpanLabel(jSatu, "")
                                            modePilih = false
                                            terpilih = emptySet()
                                        },
                                    )
                                }
                                // Sisa aksi menu tekan-lama yang dulu berupa
                                // sembulan; kini di menu "Lainnya" bilah
                                // pilih supaya tidak ada fitur yang hilang.
                                DropdownMenuItem(
                                    text = { Text("Bersihkan chat") },
                                    leadingIcon = { Icon(Icons.Filled.Delete, contentDescription = null) },
                                    onClick = {
                                        menuPilih = false
                                        jSatu?.let { onBersihkanChat(it) }
                                        modePilih = false
                                        terpilih = emptySet()
                                    },
                                )
                                if (dipilih.first().jid.endsWith("@g.us")) {
                                    DropdownMenuItem(
                                        text = { Text("Keluar dari grup", color = W_Bahaya) },
                                        leadingIcon = {
                                            Icon(
                                                Icons.AutoMirrored.Filled.ExitToApp,
                                                contentDescription = null,
                                                tint = W_Bahaya,
                                            )
                                        },
                                        onClick = {
                                            menuPilih = false
                                            jSatu?.let { onKeluarGrup(it) }
                                            modePilih = false
                                            terpilih = emptySet()
                                        },
                                    )
                                } else {
                                    val terblokir = tanpaPerangkat(dipilih.first().jid) in diblokir
                                    DropdownMenuItem(
                                        text = {
                                            Text(
                                                if (terblokir) "Buka blokir" else "Blokir",
                                                color = W_Bahaya,
                                            )
                                        },
                                        leadingIcon = {
                                            Icon(
                                                Icons.Filled.Person,
                                                contentDescription = null,
                                                tint = W_Bahaya,
                                            )
                                        },
                                        onClick = {
                                            menuPilih = false
                                            jSatu?.let { onBlokir(it, !terblokir) }
                                            modePilih = false
                                            terpilih = emptySet()
                                        },
                                    )
                                }
                            }
                        }
                    }
                }
            }
        } else {
            // Baris "Diarsipkan", seperti WhatsApp: hanya muncul bila ada
            // chat terarsip. Mengetuknya membuka/menutup daftar arsip.
            if (jmlArsip > 0 || arsipTerbuka) {
                Surface(
                    onClick = { arsipTerbuka = !arsipTerbuka },
                    color = Color.Transparent,
                    shape = CircleShape,
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Row(
                        modifier = Modifier.fillMaxWidth()
                            .padding(horizontal = 18.dp, vertical = 12.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        if (arsipTerbuka) {
                            Icon(
                                Icons.AutoMirrored.Filled.ArrowBack,
                                contentDescription = "Kembali",
                                tint = W_OnLatar,
                                modifier = Modifier.size(20.dp),
                            )
                        } else {
                            // Ikon kotak arsip, seperti baris "Archived" WhatsApp.
                            Icon(
                                IkonArsip,
                                contentDescription = null,
                                tint = W_OnLatar,
                                modifier = Modifier.size(20.dp),
                            )
                        }
                        Spacer(Modifier.width(12.dp))
                        Text(
                            "Diarsipkan",
                            style = MaterialTheme.typography.bodyMedium,
                            color = W_OnLatar,
                            modifier = Modifier.weight(1f),
                        )
                        if (!arsipTerbuka) {
                            Text(
                                "$jmlArsip",
                                style = MaterialTheme.typography.labelMedium,
                                color = W_OnLatarRedup,
                            )
                        }
                    }
                }
            }
            if (!arsipTerbuka) {
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 2.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Saring.entries.forEachIndexed { i, s ->
                    val hidup = i == saring
                    // Rancangan 01: angka "belum dibaca" tampil sebagai
                    // bulatan putih bernomor, bukan di dalam teks pil.
                    val jumlah = if (s == Saring.BELUM && belumTotal > 0) belumTotal else 0
                    val label = when (s) {
                        Saring.FAVORIT -> "Favorit ★"
                        else -> s.label
                    }
                    Surface(
                        onClick = { onSaring(i) },
                        shape = CircleShape,
                        // Rancangan: pil non-aktif pun berisi kaca tipis,
                        // bukan hanya garis tepi.
                        color = if (hidup) W_PilAktif else W_OnLatar.copy(alpha = 0.16f),
                        contentColor = if (hidup) W_Teks else W_OnLatar,
                        border = if (hidup) null else BorderStroke(1.dp, W_OnLatar.copy(alpha = 0.4f)),
                    ) {
                        Row(
                            modifier = Modifier.padding(horizontal = 15.dp, vertical = 8.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                label,
                                style = MaterialTheme.typography.labelMedium.copy(fontSize = 13.sp),
                                fontWeight = FontWeight.Medium,
                                maxLines = 1,
                            )
                            if (jumlah > 0) {
                                Spacer(Modifier.width(6.dp))
                                // Lencana yang sama dengan baris chat: bulatan
                                // aksen + angka warna "di atas aksen". Versi
                                // lama memakai bulatan W_OnLatar + angka
                                // W_Teks — di tema gelap keduanya #F3F7FD
                                // sehingga angkanya tak terlihat.
                                Lencana(jumlah)
                            }
                        }
                    }
                }
            }
            }
        }

        if (tampil.isEmpty()) {
            KosongKaca(
                judul = "Belum ada percakapan",
                isi = "Pesan baru akan muncul di sini. Tarik tombol muat ulang kalau chat lama belum tampil.",
            )
        } else {
            LazyColumn(
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(top = 6.dp, bottom = 92.dp),
            ) {
                items(tampil, key = { it.jid }) { c ->
                    val j = c.jid
                    // Foto profil diunduh saat barisnya benar-benar
                    // tampil (LazyColumn), satu per satu — jadi membuka
                    // beranda tidak memicu puluhan unduhan sekaligus.
                    val jalur = foto[j] ?: c.fotoBerkas
                    if (c.fotoBerkas.isBlank() && !foto.containsKey(j)) {
                        LaunchedEffect(j) { onMuatFoto(j) }
                    }
                    BarisChat(
                        c = c,
                        mengetik = ketik[j],
                        foto = jalur,
                        onBuka = { a, b -> bukaChat(a, b) },
                        pilihAktif = modePilih,
                        terpilih = j in terpilih,
                        onPilih = {
                            if (modePilih) {
                                terpilih = if (j in terpilih) terpilih - j else terpilih + j
                            } else {
                                // Tekan lama: langsung masuk mode pilih dan
                                // pilih baris ini, bukan menu sembulan.
                                modePilih = true
                                terpilih = setOf(j)
                            }
                        },
                        terkunci = j in terkunci,
                        belumLokal = j in belumLokal,
                        label = labels[j].orEmpty(),
                        onInfo = onInfo,
                    )
                }
            }
        }
    }

    if (konfirmasiHapus) {
        val nama = chats.filter { it.jid in terpilih }.joinToString(", ") { judulChat(it.jid, it.nama, it.nomor) }
        AlertDialog(
            onDismissRequest = { konfirmasiHapus = false },
            title = { Text("Hapus ${terpilih.size} chat?") },
            text = {
                Text(
                    "$nama akan dihapus dari daftar chat perangkat ini, " +
                        "termasuk pesan dan medianya. Percakapan di HP primer tidak terpengaruh.",
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    konfirmasiHapus = false
                    modePilih = false
                    val jids = terpilih.toList()
                    terpilih = emptySet()
                    onHapusChatBanyak(jids)
                }) { Text("Hapus", color = W_Bahaya) }
            },
            dismissButton = {
                TextButton(onClick = { konfirmasiHapus = false }) { Text("Batal") }
            },
        )
    }

    if (dialogSiaran) {
        val jumlah = terpilih.size
        DialogTeks(
            judul = "Siarkan ke $jumlah chat",
            label = "Teks pesan",
            awal = "",
            onTutup = { dialogSiaran = false },
            onSimpan = { teks ->
                dialogSiaran = false
                if (teks.isNotBlank()) {
                    val jids = terpilih.toList()
                    modePilih = false
                    terpilih = emptySet()
                    onSiarkan(jids, teks)
                }
            },
        )
    }

    labelUntuk?.let { j ->
        DialogTeks(
            judul = "Label chat",
            label = "Nama label",
            awal = labels[j].orEmpty(),
            onTutup = { labelUntuk = null },
            onSimpan = { labelUntuk = null; simpanLabel(j, it) },
            // Dulu label hanya bisa dihapus dengan mengosongkan kolom,
            // dan tombol Simpan mati saat kolom kosong — jadi label
            // yang sudah dipasang tidak bisa dibuang.
            onHapus = if (labels[j].isNullOrBlank()) null else {
                { labelUntuk = null; simpanLabel(j, "") }
            },
        )
    }
}

/** Membaca seluruh label chat dari SharedPreferences. */
private fun bacaLabel(pref: android.content.SharedPreferences): Map<String, String> =
    pref.all.entries.mapNotNull { (k, v) -> (v as? String)?.let { k to it } }.toMap()

/**
 * Menu turun bertema aplikasi.
 *
 * `DropdownMenu` bawaan memakai `surfaceContainer` yang solid dan
 * gelap, sehingga mencuat dari tema kaca. Bungkus ini menyamakan
 * latar, sudut, dan garis tepinya dengan panel lain.
 */
/**
 * Layar setelan penuh: identitas akun di atas, pintasan ke halaman
 * lain (berbintang, kontak, saluran, komunitas, privasi), lalu aksi
 * segarkan dan keluar. Pintasan hanya menutup layar ini dan membuka
 * tujuan masing-masing; pemuatan datanya tetap di Beranda.
 */
@Composable
private fun LayarSetelan(
    k: Keadaan,
    onTutup: () -> Unit,
    onBintang: () -> Unit,
    onKontak: () -> Unit,
    onSaluran: () -> Unit,
    onKomunitas: () -> Unit,
    onPrivasi: () -> Unit,
    onSetNamaSaya: (String) -> Unit = {},
    onSetStatus: (String) -> Unit = {},
    onSegarkan: () -> Unit,
    onKeluar: () -> Unit,
    onAkun: () -> Unit = {},
    onPenyimpanan: () -> Unit = {},
    onTokenServer: () -> Unit = {},
    notifAktif: Boolean = false,
    onNotifikasi: () -> Unit = {},
    blokirTangkap: Boolean = false,
    onBlokirTangkap: (Boolean) -> Unit = {},
    kunciAplikasi: Boolean = false,
    onKunciAplikasi: (Boolean) -> Unit = {},
    onBersihkanGalat: () -> Unit = {},
) {
    var konfirmasiKeluar by remember { mutableStateOf(false) }
    var aturUnduh by remember { mutableStateOf(false) }
    var aturAI by remember { mutableStateOf(false) }
    var layarTampilan by remember { mutableStateOf(false) }
    var layarProfil by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { Whatspett.muatSetelanAI() }
    var ubahNamaSaya by remember { mutableStateOf(false) }
    var ubahTentang by remember { mutableStateOf(false) }
    BackHandler(enabled = true) { onTutup() }

    // Kaca, bukan bidang pekat: wallpaper tetap terlihat samar seperti
    // layar lain di aplikasi ini.
    Box(Modifier.fillMaxSize()) {
        Latar()
        Column(
            Modifier.fillMaxSize().windowInsetsPadding(
                WindowInsets.systemBars.union(WindowInsets.displayCutout),
            ),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconButton(onClick = onTutup) {
                    Icon(
                        Icons.AutoMirrored.Filled.ArrowBack,
                        contentDescription = "Kembali",
                        tint = W_OnLatar,
                    )
                }
                Text(
                    "Pengaturan",
                    style = MaterialTheme.typography.titleLarge,
                    color = W_OnLatar,
                    modifier = Modifier.padding(start = 4.dp),
                )
            }

            Column(Modifier.weight(1f).verticalScroll(rememberScrollState())) {
                k.galat?.let { BarisGalat(it, onBersihkanGalat) }
                val nama = k.profil?.nama?.takeIf { it.isNotBlank() }
                    // JID mentah pernah tampil sebagai nama saat profil
                    // belum termuat; nomor yang enak dibaca jadi cadangan.
                    ?: k.saya.takeIf { it.isNotBlank() }?.let(::nomorIndah)
                    ?: "Akun WhatsApp"
                val tentang = k.profil?.tentang.orEmpty().ifBlank { "Tersedia" }
                // Kartu profil ala WhatsApp: foto, nama, tentang; ketuk
                // kartu atau barisnya untuk menyunting.
                // Kepala profil di rancangan 05 duduk langsung di atas
                // lanskap (bukan di dalam kartu): foto bercincin putih,
                // nama & nomor putih. Kartu kaca baru mulai di daftar menu.
                Surface(
                    color = Color.Transparent,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 12.dp, vertical = 8.dp)
                        .clip(RoundedCornerShape(20.dp))
                        .clickable { layarProfil = true },
                ) {
                    Column(
                        modifier = Modifier.fillMaxWidth()
                            .padding(horizontal = 16.dp, vertical = 14.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        // A15: foto profil besar di tengah, nama dan nomor
                        // di bawahnya (bukan baris avatar kiri + teks kanan).
                        val fotoSaya = k.profil?.fotoBerkas.orEmpty()
                        val bmp = remember(fotoSaya) {
                            if (fotoSaya.isBlank()) null else muatGambar(fotoSaya, 384)
                        }
                        Box(
                            modifier = Modifier
                                .size(110.dp)
                                .clip(CircleShape)
                                .background(W_Langit)
                                .border(3.dp, W_OnLatar.copy(alpha = 0.55f), CircleShape),
                            contentAlignment = Alignment.Center,
                        ) {
                            if (bmp != null) {
                                Image(
                                    bitmap = bmp,
                                    contentDescription = "Foto profil",
                                    modifier = Modifier.fillMaxSize(),
                                    contentScale = ContentScale.Crop,
                                )
                            } else {
                                Text(
                                    nama.take(1).uppercase(),
                                    style = MaterialTheme.typography.headlineMedium,
                                    color = W_LangitTua,
                                )
                            }
                        }
                        Spacer(Modifier.height(12.dp))
                        Text(
                            nama,
                            style = MaterialTheme.typography.titleLarge,
                            color = W_OnLatar,
                            // Ketuk nama untuk menyunting (dulu ada ikon pensil).
                            modifier = Modifier.clickable { ubahNamaSaya = true },
                        )
                        Text(
                            // Nomor seperti rancangan 05; dulu baris
                            // ini menampilkan JID mentah (@s.whatsapp.net).
                            nomorIndah(k.saya),
                            style = MaterialTheme.typography.bodySmall,
                            color = W_OnLatarRedup,
                        )
                        HorizontalDivider(
                            color = W_OnLatar.copy(alpha = 0.25f),
                            modifier = Modifier.padding(vertical = 10.dp),
                        )
                        Column(
                            modifier = Modifier.fillMaxWidth()
                                .clip(RoundedCornerShape(12.dp))
                                .clickable { ubahTentang = true }
                                .padding(vertical = 6.dp),
                            horizontalAlignment = Alignment.CenterHorizontally,
                        ) {
                            Text("Tentang", style = MaterialTheme.typography.labelSmall, color = W_OnLatarRedup)
                            Text(tentang, style = MaterialTheme.typography.bodyMedium, color = W_OnLatar)
                        }
                        Text(
                            if (k.tersambung) "Tersambung" else "Belum tersambung",
                            style = MaterialTheme.typography.labelSmall,
                            color = W_OnLatarRedup,
                            modifier = Modifier.padding(top = 8.dp),
                        )
                    }
                }

                JudulSetelan("Akun")
                KartuSetelan {
                    // Rancangan 05 memakai ikon GARIS, bukan padat.
                    BarisSetelan(Icons.Outlined.Person, "Akun", onAkun, subjudul = "Privasi, keamanan, nomor")
                    BarisSetelan(Icons.Outlined.Person, "Kontak", onKontak, subjudul = "Buku telepon, tersimpan")
                    BarisSetelan(Icons.Outlined.Lock, "Privasi", onPrivasi, subjudul = "Blokir, laporan, grup")
                    BarisSetelan(Icons.Outlined.Star, "Pesan berbintang", onBintang, subjudul = "Pesan yang disimpan")
                }

                JudulSetelan("Obrolan")
                KartuSetelan {
                    BarisSetelan(Icons.Outlined.PlayArrow, "Saluran", onSaluran, subjudul = "Ikuti dan kelola")
                    BarisSetelan(Icons.Outlined.Share, "Komunitas", onKomunitas, subjudul = "Grup dan pengumuman")
                    BarisSetelan(Icons.Outlined.KeyboardArrowDown, "Unduh otomatis", subjudul = "Media yang masuk", onClick = {
                        Whatspett.muatUnduhOtomatis()
                        aturUnduh = true
                    })
                    RingkasAsistenAI(k.ai) {
                        // Dialog dibuka SEKETIKA, tidak menunggu antrean
                        // muatKontak (DaftarKontak bisa lambat menanyakan
                        // pasangan LID ke server). Setelan sudah dimuat saat
                        // layar ini dibuka; selama belum, tombol Simpan mati.
                        Whatspett.pindaiBukuTelepon()
                        Whatspett.muatKontak()
                        Whatspett.muatBalasOtomatis()
                        Whatspett.muatSetelanAI()
                        aturAI = true
                    }
                }

                JudulSetelan("Aplikasi")
                val ctx = LocalContext.current
                KartuSetelan {
                    BarisSetelan(IkonPalet, "Tampilan", subjudul = "Tema, warna, dan wallpaper", onClick = {
                        layarTampilan = true
                    })
                    BarisSetelan(Icons.Outlined.Notifications, "Notifikasi", subjudul = "Pesan, grup, panggilan", onClick = {
                        // Membuka setelan notifikasi sistem untuk WhatsPett.
                        runCatching {
                            ctx.startActivity(
                                android.content.Intent(
                                    android.provider.Settings.ACTION_APP_NOTIFICATION_SETTINGS,
                                ).apply {
                                    putExtra(
                                        android.provider.Settings.EXTRA_APP_PACKAGE,
                                        ctx.packageName,
                                    )
                                },
                            )
                        }
                    })
                    BarisSetelan(
                        Icons.Outlined.Notifications,
                        if (notifAktif) "Notifikasi pesan: aktif" else "Notifikasi pesan: nonaktif",
                        onClick = onNotifikasi,
                    )
                    BarisSetelan(
                        Icons.Outlined.Lock,
                        if (blokirTangkap) "Blokir tangkapan layar: aktif"
                        else "Blokir tangkapan layar: nonaktif",
                        onClick = { onBlokirTangkap(!blokirTangkap) },
                    )
                    BarisSetelan(
                        Icons.Outlined.Lock,
                        if (kunciAplikasi) "Kunci aplikasi: aktif" else "Kunci aplikasi: nonaktif",
                        onClick = { onKunciAplikasi(!kunciAplikasi) },
                    )
                    BarisSetelan(Icons.Outlined.Info, "Penyimpanan", onPenyimpanan, subjudul = "Penggunaan data, cadangan")
                    BarisSetelan(Icons.Outlined.Lock, "Token server lokal", onTokenServer, subjudul = "Asisten AI dan integrasi")
                    BarisSetelan(Icons.Outlined.Refresh, "Segarkan sekarang", subjudul = "Muat ulang percakapan", onClick = {
                        onSegarkan()
                        onTutup()
                    })
                    BarisSetelan(
                        Icons.AutoMirrored.Outlined.ExitToApp,
                        "Keluar",
                        onClick = { konfirmasiKeluar = true },
                        warna = W_Bahaya,
                    )
                }
            }
        }
    }

    if (layarProfil) {
        LayarProfilSaya(
            nama = k.profil?.nama.orEmpty().ifBlank { nomorIndah(k.saya) },
            nomor = k.saya,
            tentang = k.profil?.tentang.orEmpty(),
            foto = k.profil?.fotoBerkas.orEmpty(),
            onTutup = { layarProfil = false },
            onSetNama = onSetNamaSaya,
            onSetStatus = onSetStatus,
        )
    }

    if (layarTampilan) {
        LayarTampilan(onTutup = { layarTampilan = false })
    }

    if (konfirmasiKeluar) {
        AlertDialog(
            onDismissRequest = { konfirmasiKeluar = false },
            title = { Text("Keluar dari WhatsApp?") },
            text = { Text("Sesi akan dihapus dari perangkat ini. Kamu perlu memindai QR lagi untuk masuk.") },
            confirmButton = {
                TextButton(onClick = { konfirmasiKeluar = false; onKeluar() }) {
                    Text("Keluar", color = W_Bahaya)
                }
            },
            dismissButton = {
                TextButton(onClick = { konfirmasiKeluar = false }) { Text("Batal") }
            },
        )
    }

    if (aturUnduh) {
        val pilihan = listOf(
            "selalu" to "Selalu",
            "wifi" to "Hanya Wi-Fi",
            "tidak" to "Tidak pernah",
        )
        AlertDialog(
            onDismissRequest = { aturUnduh = false },
            title = { Text("Unduh otomatis") },
            text = {
                Column {
                    Text(
                        "Media yang masuk diunduh sendiri dengan pengaturan ini. Kamu tetap bisa mengunduh satu per satu dengan mengetuknya.",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksRedup,
                        modifier = Modifier.padding(bottom = 8.dp),
                    )
                    pilihan.forEach { (nilai, label) ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clickable { Whatspett.setUnduhOtomatis(nilai) }
                                .padding(vertical = 12.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(label, color = W_Teks, modifier = Modifier.weight(1f))
                            if (k.unduhOtomatis == nilai) {
                                Icon(Icons.Filled.Check, null, tint = W_Langit)
                            }
                        }
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { aturUnduh = false }) { Text("Tutup") }
            },
        )
    }
    if (aturAI) {
        DialogAsistenAI(
            ai = k.ai,
            onTutup = { aturAI = false },
            onSimpan = { url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini, modelOpenRouter, modelGroq, kunciGemini, kunciOpenRouter, kunciGroq ->
                Whatspett.simpanSetelanAI(
                    url, model, nama, gaya, status, kunci, pemilik, penyedia, modelGemini,
                    modelOpenRouter, modelGroq, kunciGemini, kunciOpenRouter, kunciGroq,
                )
            },
            kontak = k.kontak,
            chats = k.chats.filter { it.jid != "status@broadcast" && !it.jid.endsWith("@broadcast") },
            balasOtomatis = k.balasOtomatis,
            onBalasOtomatis = { jid, on -> Whatspett.aturBalasOtomatis(jid, on) },
            onBalasOtomatisBanyak = { jids, on -> Whatspett.aturBalasOtomatisBanyak(jids, on) },
            bolehSimpan = k.aiDimuat,
        )
    }
    if (ubahNamaSaya) {
        DialogTeks(
            judul = "Nama saya",
            label = "Nama tampilan",
            awal = k.profil?.nama ?: "",
            onTutup = { ubahNamaSaya = false },
            onSimpan = { ubahNamaSaya = false; onSetNamaSaya(it) },
        )
    }
    if (ubahTentang) {
        DialogTeks(
            judul = "Tentang",
            label = "Tentang saya",
            awal = k.profil?.tentang ?: "",
            onTutup = { ubahTentang = false },
            onSimpan = { ubahTentang = false; onSetStatus(it) },
        )
    }
}

/**
 * "Profil saya" penuh: foto besar, nama, nomor, dan tentang. Foto
 * profil belum bisa diganti dari bridge (tidak ada `SetFotoProfil`),
 * jadi lencana kamera menjelaskannya alih-alih diam.
 */
@Composable
private fun LayarProfilSaya(
    nama: String,
    nomor: String,
    tentang: String,
    foto: String,
    onTutup: () -> Unit,
    onSetNama: (String) -> Unit,
    onSetStatus: (String) -> Unit,
) {
    var ubahNama by remember { mutableStateOf(false) }
    var ubahTentang by remember { mutableStateOf(false) }
    var menuProfil by remember { mutableStateOf(false) }
    val ctx = LocalContext.current
    BackHandler(enabled = true) { onTutup() }

    Box(Modifier.fillMaxSize()) {
        Latar()
        Column(
            Modifier.fillMaxSize().windowInsetsPadding(
                WindowInsets.systemBars.union(WindowInsets.displayCutout),
            ),
        ) {
            Row(
                Modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconButton(onClick = onTutup) {
                    Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Kembali", tint = W_OnLatar)
                }
                Text("Profil saya", style = MaterialTheme.typography.titleLarge, color = W_OnLatar, modifier = Modifier.weight(1f))
                Box {
                    IconButton(onClick = { menuProfil = true }) {
                        Icon(Icons.Filled.MoreVert, contentDescription = "Opsi profil", tint = W_OnLatar)
                    }
                    MenuTema(expanded = menuProfil, onDismissRequest = { menuProfil = false }) {
                        DropdownMenuItem(
                            text = { Text("Ubah nama") },
                            leadingIcon = { Icon(Icons.Filled.Edit, contentDescription = null) },
                            onClick = { menuProfil = false; ubahNama = true },
                        )
                        DropdownMenuItem(
                            text = { Text("Ubah tentang") },
                            leadingIcon = { Icon(Icons.Filled.Info, contentDescription = null) },
                            onClick = { menuProfil = false; ubahTentang = true },
                        )
                    }
                }
            }

            Column(
                Modifier.weight(1f).fillMaxWidth().verticalScroll(rememberScrollState()),
            ) {
                Spacer(Modifier.height(24.dp))
                Box(Modifier.align(Alignment.CenterHorizontally)) {
                    Box(
                        Modifier.size(132.dp).clip(CircleShape).background(W_Langit),
                        contentAlignment = Alignment.Center,
                    ) {
                        val bmp = remember(foto) { if (foto.isBlank()) null else muatGambar(foto, 384) }
                        if (bmp != null) {
                            Image(bmp, contentDescription = "Foto profil", modifier = Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
                        } else {
                            Text(nama.take(1).uppercase(), style = MaterialTheme.typography.headlineSmall, color = W_LangitTua)
                        }
                    }
                    Box(
                        Modifier
                            .align(Alignment.BottomEnd)
                            .size(40.dp)
                            .clip(CircleShape)
                            .background(W_Langit)
                            .clickable { belumDidukung(ctx, "Ganti foto profil") },
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(IkonKamera, contentDescription = "Ganti foto profil", tint = W_LangitTua, modifier = Modifier.size(20.dp))
                    }
                }
                Spacer(Modifier.height(16.dp))
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(
                        nama.ifBlank { "Tanpa nama" },
                        style = MaterialTheme.typography.titleLarge,
                        color = W_OnLatar,
                    )
                    // Pensil di samping nama, seperti rancangan layar 06.
                    IconButton(onClick = { ubahNama = true }, modifier = Modifier.size(34.dp)) {
                        Icon(
                            Icons.Filled.Edit,
                            contentDescription = "Ubah nama",
                            tint = W_Langit,
                            modifier = Modifier.size(17.dp),
                        )
                    }
                }
                Text(
                    nomorIndah(nomor),
                    style = MaterialTheme.typography.bodyMedium,
                    color = W_OnLatarRedup,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.fillMaxWidth(),
                )
                // Chip "tentang" di bawah nama, seperti rancangan.
                Surface(
                    color = W_KacaNaik,
                    shape = CircleShape,
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier
                        .align(Alignment.CenterHorizontally)
                        .padding(top = 10.dp)
                        .clickable { ubahTentang = true },
                ) {
                    Text(
                        tentang.ifBlank { "Tulis tentang kamu" },
                        style = MaterialTheme.typography.bodySmall,
                        color = W_Teks,
                        modifier = Modifier.padding(horizontal = 14.dp, vertical = 7.dp),
                    )
                }

                Spacer(Modifier.height(20.dp))
                // Rancangan layar 06: satu kartu berisi tiga baris menu,
                // bukan daftar label-nilai. Nama & tentang tetap bisa
                // diubah (lewat pensil di atas dan baris "Info").
                KartuSetelan {
                    BarisMenuProfil(
                        ikon = { Icon(Icons.Filled.Info, contentDescription = null, tint = W_Langit, modifier = Modifier.size(20.dp)) },
                        judul = "Info",
                        subjudul = tentang.ifBlank { "tentang saya" },
                        onClick = { ubahTentang = true },
                    )
                    BarisMenuProfil(
                        ikon = { Icon(IkonTautan, contentDescription = null, tint = W_Langit, modifier = Modifier.size(20.dp)) },
                        judul = "Tautan",
                        subjudul = "Akun media sosial",
                        onClick = { belumDidukung(ctx, "Akun media sosial") },
                    )
                    BarisMenuProfil(
                        ikon = { Icon(IkonGambar, contentDescription = null, tint = W_Langit, modifier = Modifier.size(20.dp)) },
                        judul = "Foto profil",
                        subjudul = "Ubah foto profil",
                        onClick = { belumDidukung(ctx, "Ganti foto profil") },
                    )
                }
                Text(
                    "Nomor telepon tidak bisa diubah dari perangkat tertaut.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_OnLatarRedup,
                    modifier = Modifier.padding(horizontal = 20.dp, vertical = 12.dp),
                )
            }
        }
    }

    if (ubahNama) {
        DialogTeks(
            judul = "Nama saya",
            label = "Nama tampilan",
            awal = nama,
            onTutup = { ubahNama = false },
            onSimpan = { ubahNama = false; onSetNama(it) },
        )
    }
    if (ubahTentang) {
        DialogTeks(
            judul = "Tentang",
            label = "Tentang saya",
            awal = tentang,
            onTutup = { ubahTentang = false },
            onSimpan = { ubahTentang = false; onSetStatus(it) },
        )
    }
}

/** Satu baris menu di layar Profil: ikon, judul + subjudul, chevron. */
@Composable
private fun BarisMenuProfil(
    ikon: @Composable () -> Unit,
    judul: String,
    subjudul: String,
    onClick: () -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .clickable(onClick = onClick)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.size(28.dp), contentAlignment = Alignment.Center) { ikon() }
        Column(Modifier.weight(1f).padding(start = 14.dp)) {
            Text(judul, style = MaterialTheme.typography.bodyLarge, color = W_Teks, fontWeight = FontWeight.SemiBold)
            Text(subjudul, style = MaterialTheme.typography.bodySmall, color = W_TeksKedua)
        }
        Icon(
            Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            tint = W_TeksRedup,
            modifier = Modifier.size(20.dp),
        )
    }
}

/** Jujur ke pengguna: fitur ini memang belum ada di bridge. */
private fun belumDidukung(ctx: android.content.Context, fitur: String) {
    android.widget.Toast.makeText(ctx, "$fitur belum didukung", android.widget.Toast.LENGTH_SHORT).show()
}

/** Kepala seksi kecil di layar setelan, seperti WhatsApp. */
@Composable
private fun JudulSetelan(teks: String) {
    Text(
        teks,
        style = MaterialTheme.typography.labelLarge,
        color = W_OnLatar,
        modifier = Modifier.padding(start = 24.dp, top = 14.dp, bottom = 2.dp),
    )
}

@Composable
private fun BarisSetelan(
    ikon: androidx.compose.ui.graphics.vector.ImageVector,
    judul: String,
    onClick: () -> Unit,
    warna: Color = W_Teks,
    subjudul: String = "",
) {
    Surface(
        color = Color.Transparent,
        modifier = Modifier.fillMaxWidth().padding(vertical = 2.dp),
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .clip(RoundedCornerShape(16.dp))
                .clickable(onClick = onClick)
                .padding(horizontal = 16.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Icon(ikon, contentDescription = null, tint = warna)
            Column(Modifier.weight(1f).padding(start = 16.dp)) {
                Text(judul, style = MaterialTheme.typography.bodyLarge, color = warna)
                if (subjudul.isNotEmpty()) {
                    Text(subjudul, style = MaterialTheme.typography.bodySmall, color = W_TeksKedua)
                }
            }
            Icon(
                Icons.AutoMirrored.Filled.KeyboardArrowRight,
                contentDescription = null,
                tint = W_TeksRedup,
                modifier = Modifier.size(20.dp),
            )
        }
    }
}

/** Satu kartu berisi sekelompok baris setelan, seperti rancangan. */
@Composable
internal fun KartuSetelan(konten: @Composable androidx.compose.foundation.layout.ColumnScope.() -> Unit) {
    Surface(
        color = W_KacaTipis,
        shape = RoundedCornerShape(20.dp),
        border = BorderStroke(1.dp, W_KacaTepi),
        modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp),
    ) {
        Column(Modifier.padding(vertical = 6.dp), content = konten)
    }
}

@Composable
internal fun MenuTema(
    expanded: Boolean,
    onDismissRequest: () -> Unit,
    isi: @Composable androidx.compose.foundation.layout.ColumnScope.() -> Unit,
) {
    DropdownMenu(
        expanded = expanded,
        onDismissRequest = onDismissRequest,
        shape = RoundedCornerShape(18.dp),
        containerColor = W_PadatNaik,
        tonalElevation = 0.dp,
        shadowElevation = 10.dp,
        border = BorderStroke(1.dp, W_KacaTepi),
        content = isi,
    )
}

/** Satu pilihan di [MenuTema]; ikon/warna opsional supaya ringkas. */
@Composable
private fun ItemMenu(
    teks: String,
    ikon: ImageVector? = null,
    warna: Color = Color.Unspecified,
    onClick: () -> Unit,
) {
    DropdownMenuItem(
        text = { Text(teks, color = warna) },
        leadingIcon = ikon?.let { i -> { Icon(i, contentDescription = null, tint = warna) } },
        onClick = onClick,
    )
}

@Composable
private fun BarisChat(
    c: Chat,
    mengetik: String?,
    foto: String,
    onBuka: (String, String) -> Unit,
    pilihAktif: Boolean = false,
    terpilih: Boolean = false,
    onPilih: () -> Unit = {},
    terkunci: Boolean = false,
    belumLokal: Boolean = false,
    label: String = "",
    // Ketuk avatar: 1:1 → kartu profil; grup → info grup.
    onInfo: (Chat) -> Unit = {},
) {
    val judul = judulChat(c.jid, c.nama, c.nomor)
    val bentuk = RoundedCornerShape(22.dp)
    var profilBuka by remember { mutableStateOf(false) }

    Box(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 5.dp)) {
        Surface(
            color = if (terpilih) W_KacaNaik else W_KacaTipis,
            shape = bentuk,
            border = BorderStroke(
                1.dp,
                when {
                    terpilih -> W_Langit.copy(alpha = 0.75f)
                    c.disematkan -> W_Langit.copy(alpha = 0.45f)
                    else -> W_KacaTepi
                },
            ),
            modifier = Modifier
                .fillMaxWidth()
                .clip(bentuk)
                .combinedClickable(
                    onClick = { if (pilihAktif) onPilih() else onBuka(c.jid, judul) },
                    // Tekan lama = langsung masuk mode pilih (permintaan
                    // pengguna), bukan menu sembulan.
                    onLongClick = onPilih,
                ),
        ) {
            Row(
                modifier = Modifier.padding(horizontal = 12.dp, vertical = 12.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (pilihAktif) {
                    Box(
                        modifier = Modifier
                            .size(22.dp)
                            .border(
                                1.5.dp,
                                if (terpilih) W_Langit else W_TeksRedup,
                                CircleShape,
                            ),
                        contentAlignment = Alignment.Center,
                    ) {
                        if (terpilih) {
                            Icon(
                                Icons.Filled.Check,
                                contentDescription = "Terpilih",
                                tint = W_Langit,
                                modifier = Modifier.size(15.dp),
                            )
                        }
                    }
                    Spacer(Modifier.width(10.dp))
                }
                Avatar(
                    nama = judul,
                    jid = c.jid,
                    ukuran = 52.dp,
                    foto = foto,
                    onClick = {
                        if (c.jid.endsWith("@g.us")) onInfo(c) else profilBuka = true
                    },
                )
                Spacer(Modifier.width(13.dp))

                Column(Modifier.weight(1f)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        if (terkunci) {
                            Icon(
                                Icons.Filled.Lock,
                                contentDescription = "Terkunci",
                                tint = W_TeksRedup,
                                modifier = Modifier.size(13.dp),
                            )
                            Spacer(Modifier.width(4.dp))
                        }
                        if (c.disematkan) {
                            Icon(
                                Icons.Filled.Star,
                                contentDescription = "Disematkan",
                                tint = W_Langit,
                                modifier = Modifier.size(13.dp),
                            )
                            Spacer(Modifier.width(4.dp))
                        }
                        Text(
                            judul,
                            style = MaterialTheme.typography.titleMedium,
                            color = W_Teks,
                            fontWeight = FontWeight.Bold,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            modifier = Modifier.weight(1f, fill = false),
                        )
                        if (label.isNotEmpty()) {
                            Spacer(Modifier.width(6.dp))
                            Penanda(label)
                        }
                    }
                    Spacer(Modifier.height(2.dp))
                    if (mengetik != null) {
                        // Indikator mengetik menggantikan cuplikan:
                        // itulah yang dilakukan WhatsApp.
                        Text(
                            if (mengetik.isEmpty()) "sedang mengetik…" else "$mengetik sedang mengetik…",
                            style = MaterialTheme.typography.bodySmall,
                            color = W_Langit,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    } else {
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            IkonCuplikan(c.terakhir)
                            Text(
                                c.terakhir,
                                style = MaterialTheme.typography.bodySmall,
                                color = W_TeksKedua,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                                modifier = Modifier.weight(1f, fill = false),
                            )
                        }
                    }
                }

                Spacer(Modifier.width(8.dp))
                Column(horizontalAlignment = Alignment.End) {
                    Text(
                        waktuRapi(c.waktu),
                        style = MaterialTheme.typography.labelSmall,
                        color = if (c.belumDibaca > 0 || belumLokal) W_Langit else W_TeksKedua,
                    )
                    Spacer(Modifier.height(4.dp))
                    when {
                        c.belumDibaca > 0 -> Lencana(c.belumDibaca)
                        belumLokal -> Lencana(1)
                        c.diarsip || c.dibisukan -> Row(
                            horizontalArrangement = Arrangement.spacedBy(4.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            if (c.diarsip) Icon(
                                IkonArsip,
                                contentDescription = "Diarsipkan",
                                tint = W_TeksRedup,
                                modifier = Modifier.size(14.dp),
                            )
                            if (c.dibisukan) Penanda("bisu")
                        }
                        // Tanpa lencana, tinggi baris tetap sama di semua
                        // baris (jam + ruang lencana), seperti WhatsApp.
                        else -> Spacer(Modifier.height(16.dp))
                    }
                }
            }
        }

        // Kartu profil dari avatar (1:1) — dialog di tengah layar,
        // seperti WhatsApp; tidak langsung membuka percakapan.
        if (profilBuka) {
            KartuProfil(
                nama = judul,
                jid = c.jid,
                foto = foto,
                tentang = c.tentang,
                // Nomor hanya untuk 1:1 (bukan grup).
                nomor = c.nomor.ifEmpty { nomorRapi(c.jid) },
                onTutup = { profilBuka = false },
                onPesan = { profilBuka = false; onBuka(c.jid, judul) },
                onInfo = { profilBuka = false; onInfo(c) },
            )
        }
        }
}

/**
 * Isi kartu profil yang muncul saat avatar diketuk di daftar chat:
 * foto besar di tengah (bisa diketuk untuk layar penuh), nama,
 * nomor/tentang, lalu tombol Pesan / Telepon / Info.
 */
@Composable
private fun KartuProfil(
    nama: String,
    jid: String,
    foto: String,
    tentang: String,
    nomor: String,
    onTutup: () -> Unit,
    onPesan: () -> Unit,
    // Boleh null: pengirim di grup tidak punya layar Info kontak.
    onInfo: (() -> Unit)? = null,
) {
    val ctx = LocalContext.current
    var fotoPenuh by remember { mutableStateOf(false) }

    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Box(
            Modifier.fillMaxSize().padding(28.dp),
            contentAlignment = Alignment.Center,
        ) {
            Surface(
                color = W_PadatNaik,
                shape = RoundedCornerShape(24.dp),
                border = BorderStroke(1.dp, W_KacaTepi),
                shadowElevation = 0.dp,
            ) {
                Column(
                    Modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 26.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Avatar(
                        nama = nama,
                        jid = jid,
                        ukuran = 112.dp,
                        foto = foto,
                        onClick = if (foto.isNotEmpty()) ({ fotoPenuh = true }) else null,
                    )
                    Spacer(Modifier.height(14.dp))
                    Text(
                        nama,
                        style = MaterialTheme.typography.titleLarge,
                        color = W_Teks,
                        textAlign = TextAlign.Center,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Text(
                        tentang.ifBlank { nomor },
                        style = MaterialTheme.typography.bodyMedium,
                        color = W_TeksKedua,
                        textAlign = TextAlign.Center,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Spacer(Modifier.height(18.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                        AksiProfil("Pesan", Icons.AutoMirrored.Filled.Send, onPesan)
                        // WhatsApp memakai panggilan suara; di sini membuka dialer
                        // sistem dengan nomor kontak (tanpa VoIP, jujur apa adanya).
                        // Disembunyikan bila nomornya tidak diketahui — tombol
                        // yang tidak melakukan apa pun lebih membingungkan.
                        if (nomor.any { it.isDigit() }) {
                            AksiProfil("Telepon", Icons.Filled.Phone) {
                                val bersih = nomor.filter { it.isDigit() || it == '+' }
                                runCatching {
                                    ctx.startActivity(
                                        android.content.Intent(
                                            android.content.Intent.ACTION_DIAL,
                                            android.net.Uri.parse("tel:$bersih"),
                                        ),
                                    )
                                }
                            }
                        }
                        onInfo?.let { AksiProfil("Info", Icons.Filled.Info, it) }
                    }
                }
            }
        }
    }

    if (fotoPenuh) {
        Dialog(
            onDismissRequest = { fotoPenuh = false },
            properties = DialogProperties(usePlatformDefaultWidth = false),
        ) {
            Box(Modifier.fillMaxSize().background(Color.Black)) {
                GambarZoom(foto) { fotoPenuh = false }
                IconButton(
                    onClick = { fotoPenuh = false },
                    modifier = Modifier.align(Alignment.TopEnd).padding(12.dp),
                ) {
                    Icon(Icons.Filled.Close, contentDescription = "Tutup", tint = Color.White)
                }
            }
        }
    }
}

@Composable
private fun AksiProfil(teks: String, ikon: ImageVector, onClick: () -> Unit) {
    Column(
        modifier = Modifier
            .clip(RoundedCornerShape(14.dp))
            .clickable { onClick() }
            .padding(horizontal = 14.dp, vertical = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Icon(ikon, contentDescription = null, tint = W_Langit, modifier = Modifier.size(22.dp))
        Spacer(Modifier.height(3.dp))
        Text(teks, style = MaterialTheme.typography.labelSmall, color = W_Teks)
    }
}

/** Lencana jumlah pesan belum dibaca. */
@Composable
private fun Lencana(n: Int) {
    Box(
        Modifier
            .background(W_Langit, CircleShape)
            .padding(horizontal = 6.dp, vertical = 1.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            if (n > 99) "99+" else "$n",
            style = MaterialTheme.typography.labelSmall,
            color = W_LangitTua,
            fontWeight = FontWeight.Bold,
        )
    }
}

@Composable
private fun IkonCuplikan(cuplikan: String) {
    val ikon = when {
        cuplikan.startsWith("[sekali lihat]") -> IkonSekali
        cuplikan.startsWith("[video]") || cuplikan.startsWith("[suara]") -> Icons.Filled.PlayArrow
        else -> null
    }
    if (ikon == null) return
    Icon(
        ikon,
        contentDescription = null,
        modifier = Modifier.size(15.dp),
        tint = if (cuplikan.startsWith("[sekali lihat]")) W_Langit else W_TeksRedup,
    )
    Spacer(Modifier.width(4.dp))
}

@Composable
private fun Penanda(teks: String) {
    Text(
        teks,
        style = MaterialTheme.typography.labelSmall,
        color = W_LangitTua,
        modifier = Modifier
            .background(W_Pil, RoundedCornerShape(6.dp))
            .padding(horizontal = 6.dp, vertical = 1.dp),
    )
}

// ---------------- Tab Kontak ----------------

@Composable
private fun TabKontak(
    k: Keadaan,
    onSimpanKontak: (String, String) -> Unit,
    onBlokir: (String, Boolean) -> Unit,
    onSematkanKontak: (String, Boolean) -> Unit,
    onSetStatus: (String) -> Unit,
    onUbahNama: (String, String) -> Unit,
    onSetNamaSaya: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    var tambah by remember { mutableStateOf(false) }
    var ubahStatus by remember { mutableStateOf(false) }
    var ubahNamaSaya by remember { mutableStateOf(false) }
    var cari by remember { mutableStateOf("") }
    var ubahNama by remember { mutableStateOf<Kontak?>(null) }

    val tampil = k.kontak
        .filter {
            val q = cari.trim()
            q.isEmpty() || it.nama.contains(q, ignoreCase = true) || nomorRapi(it.jid).contains(q)
        }
        // Yang disematkan selalu di atas; urutan lain tidak berubah.
        .sortedByDescending { if (it.disematkan) 1 else 0 }

    Column(modifier.fillMaxSize()) {
        // Kartu profil sendiri.
        val profil = k.profil
        Surface(
            color = W_KacaTipis,
            shape = RoundedCornerShape(20.dp),
            border = BorderStroke(1.dp, W_KacaTepi),
            modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp),
        ) {
            Row(Modifier.padding(11.dp), verticalAlignment = Alignment.CenterVertically) {
                Avatar(
                    nama = profil?.nama?.ifEmpty { "Saya" } ?: "Saya",
                    jid = k.saya,
                    ukuran = 48.dp,
                    foto = profil?.fotoBerkas ?: "",
                )
                Spacer(Modifier.width(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        profil?.nama?.ifEmpty { "Saya" } ?: "Saya",
                        style = MaterialTheme.typography.titleMedium,
                        color = W_Teks,
                    )
                    Text(
                        profil?.tentang?.ifEmpty { "Ketuk untuk mengubah status" } ?: "…",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                IconButton(onClick = { ubahStatus = true }) {
                    Icon(Icons.Filled.Edit, contentDescription = "Ubah status", tint = W_Langit)
                }
                IconButton(onClick = { ubahNamaSaya = true }) {
                    Icon(Icons.Filled.Person, contentDescription = "Ubah nama", tint = W_Langit)
                }
            }
        }

        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 6.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Surface(
                color = W_KacaNaik,
                shape = CircleShape,
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.weight(1f),
            ) {
                Box(Modifier.padding(horizontal = 16.dp, vertical = 10.dp)) {
                    if (cari.isEmpty()) {
                        Text("Cari kontak", style = MaterialTheme.typography.bodyMedium, color = W_TeksRedup)
                    }
                    BasicTextField(
                        value = cari,
                        onValueChange = { cari = it },
                        singleLine = true,
                        textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                        cursorBrush = SolidColor(W_Langit),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
            }
            Surface(
                onClick = { tambah = true },
                color = W_Pil,
                contentColor = W_LangitTua,
                shape = CircleShape,
                modifier = Modifier.size(42.dp),
            ) {
                Box(contentAlignment = Alignment.Center) {
                    Icon(Icons.Filled.Add, contentDescription = "Tambah kontak", modifier = Modifier.size(20.dp))
                }
            }
        }

        if (tampil.isEmpty()) {
            KosongKaca(
                judul = "Belum ada kontak",
                isi = "Kontak muncul dari pesan masuk dan buku alamat yang kamu simpan sendiri.",
            )
        } else {
            LazyColumn(contentPadding = PaddingValues(top = 4.dp, bottom = 24.dp)) {
                items(tampil, key = { it.jid }) { c ->
                    var menu by remember { mutableStateOf(false) }
                    Box(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 3.dp)) {
                        Surface(
                            color = W_KacaTipis,
                            shape = RoundedCornerShape(18.dp),
                            border = BorderStroke(1.dp, W_KacaTepi),
                            modifier = Modifier
                                .fillMaxWidth()
                                .combinedClickable(onClick = { menu = true }, onLongClick = { menu = true }),
                        ) {
                            Row(Modifier.padding(10.dp), verticalAlignment = Alignment.CenterVertically) {
                                Avatar(
                                    nama = judulChat(c.jid, c.nama),
                                    jid = c.jid,
                                    ukuran = 42.dp,
                                    foto = c.fotoBerkas,
                                )
                                Spacer(Modifier.width(12.dp))
                                Column(Modifier.weight(1f)) {
                                    Row(verticalAlignment = Alignment.CenterVertically) {
                                        if (c.disematkan) {
                                            Icon(
                                                Icons.Filled.Star,
                                                contentDescription = "Disematkan",
                                                tint = W_Langit,
                                                modifier = Modifier.size(13.dp),
                                            )
                                            Spacer(Modifier.width(4.dp))
                                        }
                                        Text(
                                            judulChat(c.jid, c.nama),
                                            style = MaterialTheme.typography.titleSmall,
                                            color = W_Teks,
                                            maxLines = 1,
                                            overflow = TextOverflow.Ellipsis,
                                        )
                                    }
                                    Text(
                                        c.tentang.ifEmpty { nomorRapi(c.jid) },
                                        style = MaterialTheme.typography.bodySmall,
                                        color = W_TeksKedua,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                }
                                if (c.diblokir) Penanda("blokir")
                            }
                        }
                        MenuTema(expanded = menu, onDismissRequest = { menu = false }) {
                            DropdownMenuItem(
                                text = { Text(if (c.disematkan) "Batalkan sematkan" else "Sematkan kontak") },
                                leadingIcon = { Icon(Icons.Filled.Star, contentDescription = null) },
                                onClick = { menu = false; onSematkanKontak(c.jid, !c.disematkan) },
                            )
                            DropdownMenuItem(
                                text = { Text("Ganti nama") },
                                onClick = { menu = false; ubahNama = c },
                            )
                            DropdownMenuItem(
                                text = { Text(if (c.diblokir) "Buka blokir" else "Blokir") },
                                onClick = { menu = false; onBlokir(c.jid, !c.diblokir) },
                            )
                        }
                    }
                }
            }
        }
    }

    if (tambah) {
        DialogDuaTeks(
            judul = "Tambah kontak",
            label1 = "Nama",
            label2 = "Nomor WhatsApp",
            onTutup = { tambah = false },
            onSimpan = { nama, nomor -> tambah = false; onSimpanKontak(nama, nomor) },
        )
    }
    if (ubahStatus) {
        DialogTeks(
            judul = "Status saya",
            label = "Tentang",
            awal = k.profil?.tentang ?: "",
            onTutup = { ubahStatus = false },
            onSimpan = { ubahStatus = false; onSetStatus(it) },
        )
    }
    ubahNama?.let { c ->
        DialogTeks(
            judul = "Ganti nama kontak",
            label = "Nama",
            awal = c.nama,
            onTutup = { ubahNama = null },
            onSimpan = { ubahNama = null; onUbahNama(c.jid, it) },
        )
    }
    if (ubahNamaSaya) {
        DialogTeks(
            judul = "Nama saya",
            label = "Nama tampilan",
            awal = k.profil?.nama ?: "",
            onTutup = { ubahNamaSaya = false },
            onSimpan = { ubahNamaSaya = false; onSetNamaSaya(it) },
        )
    }
}

// ---------------- Tab Saluran ----------------

@Composable
private fun TabSaluran(
    daftar: List<Saluran>,
    galat: String,
    onIkuti: (String) -> Unit,
    onSegarkan: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var gabung by remember { mutableStateOf(false) }

    Column(modifier.fillMaxSize()) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 6.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Surface(
                onClick = onSegarkan,
                color = W_KacaNaik,
                contentColor = W_Teks,
                shape = CircleShape,
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.weight(1f),
            ) {
                Row(
                    Modifier.padding(vertical = 10.dp),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Icon(Icons.Filled.Refresh, contentDescription = null, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(6.dp))
                    Text("Muat ulang", style = MaterialTheme.typography.labelLarge)
                }
            }
            Surface(
                onClick = { gabung = true },
                color = W_Pil,
                contentColor = W_LangitTua,
                shape = CircleShape,
                modifier = Modifier.weight(1f),
            ) {
                Row(
                    Modifier.padding(vertical = 10.dp),
                    horizontalArrangement = Arrangement.Center,
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Icon(Icons.Filled.Add, contentDescription = null, modifier = Modifier.size(16.dp))
                    Spacer(Modifier.width(6.dp))
                    Text("Ikuti", style = MaterialTheme.typography.labelLarge)
                }
            }
        }

        if (galat.isNotEmpty()) {
            Surface(
                color = W_KacaNaik,
                shape = RoundedCornerShape(14.dp),
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 4.dp),
            ) {
                Column(Modifier.padding(12.dp)) {
                    Text(
                        "Saluran belum tersedia",
                        style = MaterialTheme.typography.titleSmall,
                        color = W_Teks,
                    )
                    Spacer(Modifier.height(4.dp))
                    Text(galat, style = MaterialTheme.typography.bodySmall, color = W_TeksKedua)
                }
            }
        }

        if (daftar.isEmpty()) {
            KosongKaca(
                judul = "Belum mengikuti saluran",
                isi = "Tempel tautan undangan saluran WhatsApp untuk mengikutinya. Pesan saluran hanya bisa dibaca, bukan dibalas.",
            )
        } else {
            LazyColumn(contentPadding = PaddingValues(top = 4.dp, bottom = 24.dp)) {
                items(daftar, key = { it.jid }) { s ->
                    Surface(
                        color = W_Kaca,
                        shape = RoundedCornerShape(18.dp),
                        border = BorderStroke(1.dp, W_KacaTepi),
                        modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 3.dp),
                    ) {
                        Row(Modifier.padding(10.dp), verticalAlignment = Alignment.CenterVertically) {
                            Avatar(nama = s.nama, jid = s.jid, ukuran = 42.dp)
                            Spacer(Modifier.width(12.dp))
                            Column(Modifier.weight(1f)) {
                                Text(
                                    s.nama.ifEmpty { "Saluran" },
                                    style = MaterialTheme.typography.titleSmall,
                                    color = W_Teks,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                Text(
                                    s.deskripsi.ifEmpty { "${s.pengikut} pengikut" },
                                    style = MaterialTheme.typography.bodySmall,
                                    color = W_TeksKedua,
                                    maxLines = 2,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }
                        }
                    }
                }
            }
        }
    }

    if (gabung) {
        DialogTeks(
            judul = "Ikuti saluran",
            label = "Tautan undangan saluran",
            awal = "",
            onTutup = { gabung = false },
            onSimpan = { gabung = false; onIkuti(it) },
        )
    }
}

// ---------------- Dialog bantu ----------------

/**
 * Daftar teks cepat: potongan pesan tersimpan yang bisa dipakai ulang.
 * Fitur khas Whatspett — WhatsApp tidak menyediakannya.
 */
@Composable
private fun LembarTeksCepat(
    daftar: List<String>,
    onTutup: () -> Unit,
    onPakai: (String) -> Unit,
    onHapus: (String) -> Unit,
    onTambah: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Teks cepat") },
        text = {
            if (daftar.isEmpty()) {
                Text(
                    "Belum ada teks cepat. Simpan kalimat yang sering dipakai " +
                        "supaya tidak perlu mengetik ulang.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = W_TeksKedua,
                )
            } else {
                LazyColumn(modifier = Modifier.heightIn(max = 320.dp)) {
                    items(daftar, key = { it }) { isi ->
                        Row(
                            verticalAlignment = Alignment.CenterVertically,
                            modifier = Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(10.dp))
                                .clickable { onPakai(isi) }
                                .padding(vertical = 10.dp, horizontal = 4.dp),
                        ) {
                            Text(
                                isi,
                                style = MaterialTheme.typography.bodyMedium,
                                color = W_Teks,
                                maxLines = 3,
                                overflow = TextOverflow.Ellipsis,
                                modifier = Modifier.weight(1f),
                            )
                            IconButton(onClick = { onHapus(isi) }) {
                                Icon(
                                    Icons.Filled.Close,
                                    contentDescription = "Hapus teks cepat",
                                    tint = W_TeksRedup,
                                    modifier = Modifier.size(18.dp),
                                )
                            }
                        }
                    }
                }
            }
        },
        confirmButton = { TextButton(onClick = onTambah) { Text("Tambah") } },
        dismissButton = { TextButton(onClick = onTutup) { Text("Tutup") } },
    )
}

@Composable
private fun DialogTeks(
    judul: String,
    label: String,
    awal: String,
    onTutup: () -> Unit,
    onSimpan: (String) -> Unit,
    onHapus: (() -> Unit)? = null,
) {
    var nilai by remember { mutableStateOf(awal) }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text(judul) },
        text = {
            Column {
                Text(label, style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                Spacer(Modifier.height(6.dp))
                Surface(
                    color = W_KacaNaik,
                    shape = RoundedCornerShape(12.dp),
                    border = BorderStroke(1.dp, W_KacaTepi),
                ) {
                    Box(Modifier.padding(horizontal = 12.dp, vertical = 10.dp)) {
                        BasicTextField(
                            value = nilai,
                            onValueChange = { nilai = it },
                            textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                            cursorBrush = SolidColor(W_Langit),
                            modifier = Modifier.fillMaxWidth(),
                        )
                    }
                }
            }
        },
        confirmButton = {
            TextButton(onClick = { if (nilai.isNotBlank()) onSimpan(nilai.trim()) }) { Text("Simpan") }
        },
        dismissButton = {
            Row {
                // Baris ini yang dipakai dialog label: tanpa tombol
                // Hapus, label yang sudah dipasang tak bisa dibuang.
                if (onHapus != null) {
                    TextButton(onClick = onHapus) { Text("Hapus", color = W_Bahaya) }
                }
                TextButton(onClick = onTutup) { Text("Batal") }
            }
        },
    )
}

/**
 * Akun (multi-nomor): satu folder data = satu sesi WhatsApp.
 *
 * Menukar akun mematikan mesin yang berjalan dan menyalakan ulang
 * dengan folder akun tujuan, jadi layar akan tampil seperti baru
 * dibuka (QR/beranda akun itu).
 */
@Composable
private fun DialogAkun(
    ctx: android.content.Context,
    akunAktif: String,
    daftar: List<String>,
    onTutup: () -> Unit,
) {
    var daftarKini by remember { mutableStateOf(daftar) }
    var hapus by remember { mutableStateOf<String?>(null) }

    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Akun") },
        text = {
            Column(Modifier.heightIn(max = 420.dp).verticalScroll(rememberScrollState())) {
                Text(
                    "Tiap akun punya data pesannya sendiri. Menukar akun memuat ulang aplikasi.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksKedua,
                    modifier = Modifier.padding(bottom = 8.dp),
                )
                BarisAkun(
                    nama = "Akun utama",
                    aktif = akunAktif.isEmpty(),
                    onPilih = { onTutup(); Whatspett.gantiAkunKe(ctx, "") },
                    onHapus = null,
                )
                daftarKini.forEach { nama ->
                    BarisAkun(
                        nama = nama,
                        aktif = akunAktif == nama,
                        onPilih = { onTutup(); Whatspett.gantiAkunKe(ctx, nama) },
                        onHapus = { hapus = nama },
                    )
                }
                Spacer(Modifier.height(6.dp))
                TextButton(onClick = {
                    Whatspett.tambahAkun(ctx)
                    daftarKini = Whatspett.akunTersimpan(ctx)
                    android.widget.Toast.makeText(
                        ctx,
                        "Akun dibuat. Tukar ke akun itu untuk menautkan nomornya.",
                        android.widget.Toast.LENGTH_LONG,
                    ).show()
                }) { Text("Tambah akun") }
            }
        },
        confirmButton = { TextButton(onClick = onTutup) { Text("Tutup") } },
    )

    hapus?.let { nama ->
        AlertDialog(
            onDismissRequest = { hapus = null },
            title = { Text("Hapus akun \"$nama\"?") },
            text = { Text("Seluruh data pesan akun itu ikut terhapus. Tindakan ini tidak bisa dibatalkan.") },
            confirmButton = {
                TextButton(onClick = {
                    Whatspett.hapusAkun(ctx, nama)
                    daftarKini = Whatspett.akunTersimpan(ctx)
                    hapus = null
                }) { Text("Hapus", color = W_Bahaya) }
            },
            dismissButton = { TextButton(onClick = { hapus = null }) { Text("Batal") } },
        )
    }
}

@Composable
private fun BarisAkun(
    nama: String,
    aktif: Boolean,
    onPilih: () -> Unit,
    onHapus: (() -> Unit)?,
) {
    Row(
        Modifier.fillMaxWidth().padding(vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(Modifier.weight(1f)) {
            Text(nama, style = MaterialTheme.typography.bodyMedium, color = W_Teks)
            if (aktif) Text("Sedang dipakai", style = MaterialTheme.typography.labelSmall, color = W_Langit)
        }
        if (!aktif) TextButton(onClick = onPilih) { Text("Pakai") }
        else Text("Aktif", style = MaterialTheme.typography.labelSmall, color = W_TeksKedua)
        if (onHapus != null) {
            TextButton(onClick = onHapus) { Text("Hapus", color = W_Bahaya) }
        }
    }
}

/**
 * Komunitas: hanya-baca. WhatsApp mengelompokkan subgrup di bawah
 * satu grup induk, tetapi whatsmeow belum bisa membuat/mengelola
 * komunitas — jadi di sini hanya ditampilkan strukturnya.
 */
@Composable
private fun DialogKomunitas(daftar: List<Komunitas>, onTutup: () -> Unit) {
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Komunitas") },
        text = {
            if (daftar.isEmpty()) {
                Text("Tidak ada komunitas yang diikuti.", color = W_TeksKedua)
            } else {
                Column(Modifier.heightIn(max = 420.dp).verticalScroll(rememberScrollState())) {
                    daftar.forEach { k ->
                        Text(k.nama.ifEmpty { k.jid }, style = MaterialTheme.typography.labelLarge, color = W_Teks)
                        if (k.deskripsi.isNotEmpty()) {
                            Text(k.deskripsi, style = MaterialTheme.typography.bodySmall, color = W_TeksKedua)
                        }
                        k.sub.forEach { s ->
                            Text(
                                "  • " + s.nama.ifEmpty { s.jid } + if (s.utama) " (utama)" else "",
                                style = MaterialTheme.typography.bodySmall,
                                color = W_TeksKedua,
                            )
                        }
                        Spacer(Modifier.height(10.dp))
                    }
                }
            }
        },
        confirmButton = { TextButton(onClick = onTutup) { Text("Tutup") } },
    )
}

/** Label Indonesia untuk nilai pengaturan privasi WhatsApp. */
private fun labelPrivasi(v: String): String = when (v) {
    "all" -> "Semua"
    "contacts" -> "Kontak saya"
    "contact_blacklist" -> "Semua kecuali…"
    "contact_allowlist" -> "Hanya kontak tertentu"
    "none" -> "Tidak ada"
    "match_last_seen" -> "Sama seperti terakhir dilihat"
    "known" -> "Nomor yang dikenal"
    "on_standard" -> "Standar"
    "off" -> "Mati"
    else -> v
}

/**
 * Dialog pengaturan privasi akun: setiap baris menampilkan pilihan
 * yang sah, dan pilihan yang sedang berlaku ditandai.
 */
@Composable
private fun DialogPrivasi(
    daftar: List<SetelanPrivasi>,
    onUbah: (String, String) -> Unit,
    onTutup: () -> Unit,
) {
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Privasi") },
        text = {
            if (daftar.isEmpty()) {
                Text("Memuat pengaturan privasi…", color = W_TeksKedua)
            } else {
                Column(
                    Modifier
                        .heightIn(max = 420.dp)
                        .verticalScroll(rememberScrollState()),
                ) {
                    daftar.forEach { s ->
                        Text(
                            s.judul,
                            style = MaterialTheme.typography.labelLarge,
                            color = W_Teks,
                        )
                        Spacer(Modifier.height(6.dp))
                        val bentuk = RoundedCornerShape(12.dp)
                        Column(
                            Modifier
                                .fillMaxWidth()
                                .clip(bentuk)
                                .border(1.dp, W_KacaTepi, bentuk),
                        ) {
                            s.pilihan.forEach { p ->
                                val hidup = p == s.nilai
                                Row(
                                    modifier = Modifier
                                        .fillMaxWidth()
                                        .clickable { onUbah(s.kunci, p) }
                                        .padding(horizontal = 12.dp, vertical = 10.dp),
                                    verticalAlignment = Alignment.CenterVertically,
                                ) {
                                    Box(
                                        modifier = Modifier
                                            .size(18.dp)
                                            .border(
                                                1.5.dp,
                                                if (hidup) W_Langit else W_TeksRedup,
                                                CircleShape,
                                            ),
                                        contentAlignment = Alignment.Center,
                                    ) {
                                        if (hidup) {
                                            Box(
                                                Modifier
                                                    .size(9.dp)
                                                    .clip(CircleShape)
                                                    .background(W_Langit),
                                            )
                                        }
                                    }
                                    Spacer(Modifier.width(10.dp))
                                    Text(
                                        labelPrivasi(p),
                                        style = MaterialTheme.typography.bodyMedium,
                                        color = if (hidup) W_Teks else W_TeksKedua,
                                    )
                                }
                            }
                        }
                        Spacer(Modifier.height(14.dp))
                    }
                }
            }
        },
        confirmButton = { TextButton(onClick = onTutup) { Text("Tutup") } },
    )
}

@Composable
private fun DialogDuaTeks(
    judul: String,
    label1: String,
    label2: String,
    onTutup: () -> Unit,
    onSimpan: (String, String) -> Unit,
) {
    var satu by remember { mutableStateOf("") }
    var dua by remember { mutableStateOf("") }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text(judul) },
        text = {
            Column {
                Text(label1, style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                Spacer(Modifier.height(6.dp))
                KotakIsian(satu) { satu = it }
                Spacer(Modifier.height(12.dp))
                Text(label2, style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                Spacer(Modifier.height(6.dp))
                KotakIsian(dua) { dua = it }
            }
        },
        confirmButton = {
            TextButton(onClick = {
                if (satu.isNotBlank() && dua.isNotBlank()) onSimpan(satu.trim(), dua.trim())
            }) { Text("Simpan") }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Batal") } },
    )
}

@Composable
private fun DialogChatBaru(
    hasil: List<HasilCekNomor>,
    onTutup: () -> Unit,
    onCek: (String) -> Unit,
    onBuka: (HasilCekNomor) -> Unit,
) {
    var nomor by remember { mutableStateOf("") }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Chat baru") },
        text = {
            Column {
                Text(
                    "Masukkan nomor WhatsApp. Nomor akan diperiksa dulu ke server supaya kamu tidak membuka percakapan kosong.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksKedua,
                )
                Spacer(Modifier.height(10.dp))
                KotakIsian(nomor) { nomor = it }
                if (hasil.isNotEmpty()) {
                    Spacer(Modifier.height(12.dp))
                    hasil.forEach { h ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .combinedClickable(
                                    onClick = { if (h.ada) onBuka(h) },
                                )
                                .padding(vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Column(Modifier.weight(1f)) {
                                Text(
                                    h.nama.ifBlank { nomorRapi(h.jid.ifEmpty { h.nomor }) },
                                    style = MaterialTheme.typography.titleSmall,
                                    color = if (h.ada) W_Teks else W_TeksRedup,
                                )
                                if (h.nama.isNotBlank()) {
                                    Text(
                                        nomorRapi(h.jid.ifEmpty { h.nomor }),
                                        style = MaterialTheme.typography.bodySmall,
                                        color = W_TeksRedup,
                                    )
                                }
                                Text(
                                    if (h.ada) "Ada di WhatsApp — ketuk untuk membuka" else "Nomor ini tidak terdaftar di WhatsApp",
                                    style = MaterialTheme.typography.bodySmall,
                                    color = W_TeksKedua,
                                )
                            }
                        }
                    }
                }
            }
        },
        confirmButton = {
            TextButton(onClick = { if (nomor.isNotBlank()) onCek(nomor.trim()) }) {
                Text("Periksa")
            }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Tutup") } },
    )
}

@Composable
private fun DialogBuatGrup(onTutup: () -> Unit, onBuat: (String, List<String>) -> Unit) {
    var nama by remember { mutableStateOf("") }
    var peserta by remember { mutableStateOf("") }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Buat grup") },
        text = {
            Column {
                Text("Nama grup", style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                Spacer(Modifier.height(6.dp))
                KotakIsian(nama) { nama = it }
                Spacer(Modifier.height(12.dp))
                Text(
                    "Nomor anggota (pisahkan dengan koma)",
                    style = MaterialTheme.typography.labelMedium,
                    color = W_TeksKedua,
                )
                Spacer(Modifier.height(6.dp))
                KotakIsian(peserta) { peserta = it }
            }
        },
        confirmButton = {
            TextButton(onClick = {
                val daftar = peserta.split(',', '\n').map { it.trim() }.filter { it.isNotEmpty() }
                if (nama.isNotBlank() && daftar.isNotEmpty()) onBuat(nama.trim(), daftar)
            }) { Text("Buat") }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Batal") } },
    )
}

@Composable
private fun KotakIsian(nilai: String, onUbah: (String) -> Unit) {
    Surface(
        color = W_KacaNaik,
        shape = RoundedCornerShape(12.dp),
        border = BorderStroke(1.dp, W_KacaTepi),
    ) {
        Box(Modifier.padding(horizontal = 12.dp, vertical = 10.dp)) {
            BasicTextField(
                value = nilai,
                onValueChange = onUbah,
                textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                cursorBrush = SolidColor(W_Langit),
                modifier = Modifier.fillMaxWidth(),
            )
        }
    }
}

// ---------------- Tab Status & Panggilan ----------------

@Composable
private fun TabPanggilan(
    daftar: List<Panggilan>,
    fotoOrang: Map<String, String>,
    onBuka: (String, String) -> Unit,
    onMuatPanggilan: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var hanyaTerlewat by remember { mutableStateOf(false) }
    val tampil = remember(daftar, hanyaTerlewat) {
        if (hanyaTerlewat) daftar.filter { it.status == "terlewat" } else daftar
    }

    Column(modifier.fillMaxSize()) {
        // Rancangan layar 04: baris "Buat panggilan" paling atas. VoIP belum
        // ada di bridge, jadi ketukan menjelaskan itu alih-alih diam.
        val ctx = LocalContext.current
        Surface(
            color = W_KacaTipis,
            shape = RoundedCornerShape(18.dp),
            border = BorderStroke(1.dp, W_KacaTepi),
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 12.dp, vertical = 8.dp)
                .clickable { belumDidukung(ctx, "Menelepon") },
        ) {
            Row(
                Modifier.padding(horizontal = 12.dp, vertical = 12.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(
                    Modifier.size(44.dp).clip(CircleShape).background(W_Langit),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(IkonTeleponTambah, contentDescription = null, tint = W_LangitTua, modifier = Modifier.size(22.dp))
                }
                Column(Modifier.weight(1f).padding(start = 12.dp)) {
                    Text(
                        "Buat panggilan",
                        style = MaterialTheme.typography.bodyLarge,
                        color = W_Teks,
                        fontWeight = FontWeight.SemiBold,
                    )
                    Text(
                        "Pilih kontak untuk menelepon",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                    )
                }
            }
        }

        Row(
            Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, top = 4.dp, bottom = 2.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            PilihanPil("Semua", !hanyaTerlewat) { hanyaTerlewat = false }
            PilihanPil("Terlewat", hanyaTerlewat) { hanyaTerlewat = true }
            Spacer(Modifier.weight(1f))
            Box(
                Modifier.size(40.dp).clip(CircleShape).clickable(onClick = onMuatPanggilan),
                contentAlignment = Alignment.Center,
            ) {
                Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang panggilan", tint = W_OnLatar, modifier = Modifier.size(20.dp))
            }
        }

        Text(
            "Panggilan terkini",
            style = MaterialTheme.typography.titleMedium,
            color = W_OnLatar,
            modifier = Modifier.padding(start = 18.dp, top = 10.dp, bottom = 2.dp),
        )
        Text(
            "Panggilan hanya bisa diangkat dari HP utama. Perangkat tertaut ini menampilkan riwayatnya.",
            style = MaterialTheme.typography.bodySmall,
            color = W_OnLatarRedup,
            modifier = Modifier.padding(horizontal = 18.dp, vertical = 4.dp),
        )

        if (tampil.isEmpty()) {
            KosongKaca(
                judul = if (hanyaTerlewat) "Tidak ada panggilan terlewat" else "Belum ada panggilan",
                isi = "Riwayat panggilan akun ini akan muncul di sini, termasuk panggilan suara dan video yang masuk saat aplikasi tersambung.",
                modifier = Modifier.weight(1f),
            )
        } else {
            LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 24.dp)) {
                items(tampil.distinctBy { it.id }, key = { it.id }) { p ->
                    BarisPanggilan(
                        p = p,
                        foto = fotoOrang[tanpaPerangkat(p.jid)].orEmpty(),
                        onBuka = { onBuka(p.jid, p.nama) },
                    )
                }
            }
        }
    }
}

@Composable
internal fun PilihanPil(label: String, aktif: Boolean, onPilih: () -> Unit) {
    Surface(
        color = if (aktif) W_PilAktif else Color.Transparent,
        contentColor = if (aktif) W_Teks else W_OnLatar,
        shape = CircleShape,
        border = if (aktif) null else BorderStroke(1.dp, W_OnLatar.copy(alpha = 0.4f)),
        modifier = Modifier.clip(CircleShape).clickable(onClick = onPilih),
    ) {
        Text(
            label,
            style = MaterialTheme.typography.labelMedium,
            modifier = Modifier.padding(horizontal = 14.dp, vertical = 7.dp),
        )
    }
}

@Composable
private fun BarisPanggilan(p: Panggilan, foto: String, onBuka: () -> Unit) {
    val terlewat = p.status == "terlewat"
    val warna = when {
        terlewat -> W_Bahaya
        p.arah == "keluar" -> W_OnLatarRedup
        else -> W_OnLatar
    }
    val status = when (p.status) {
        "terlewat" -> if (p.arah == "keluar") "Tidak dijawab" else "Terlewat"
        "diterima" -> if (p.durasi > 0) "Diterima · ${durasiPanggilan(p.durasi)}" else "Diterima"
        "ditolak" -> "Ditolak"
        "dibatalkan" -> "Dibatalkan"
        "berdering" -> "Berdering"
        else -> p.status
    }
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.clip(CircleShape).clickable(onClick = onBuka)) {
            Avatar(nama = p.nama.ifEmpty { nomorRapi(p.jid) }, jid = p.jid, ukuran = 46.dp, foto = foto)
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f).clickable(onClick = onBuka)) {
            Text(
                p.nama.ifEmpty { nomorRapi(p.jid) },
                style = MaterialTheme.typography.bodyLarge,
                color = if (terlewat) W_Bahaya else W_OnLatar,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(Modifier.height(2.dp))
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(5.dp)) {
                Icon(Icons.Filled.Phone, contentDescription = null, tint = warna, modifier = Modifier.size(14.dp))
                Text(
                    status,
                    style = MaterialTheme.typography.bodySmall,
                    color = warna,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text("· ${waktuRapi(p.waktu)}", style = MaterialTheme.typography.bodySmall, color = W_OnLatarRedup)
            }
        }
        Spacer(Modifier.width(8.dp))
        // Tombol bulat jenis panggilan di kanan, seperti rancangan.
        Surface(
            onClick = onBuka,
            shape = CircleShape,
            color = W_KacaNaik,
            contentColor = W_Langit,
            border = BorderStroke(1.dp, W_KacaTepi),
            modifier = Modifier.size(40.dp),
        ) {
            Box(contentAlignment = Alignment.Center) {
                Icon(
                    if (p.media == "video") IkonVideo else Icons.Filled.Phone,
                    contentDescription = if (p.media == "video") "Panggilan video" else "Panggilan suara",
                    modifier = Modifier.size(19.dp),
                )
            }
        }
    }
}

private fun durasiPanggilan(ms: Long): String {
    val detik = (ms / 1000).coerceAtLeast(0)
    val menit = detik / 60
    return if (menit > 0) "$menit mnt" else "$detik dtk"
}

@Composable
private fun KosongKaca(judul: String, isi: String, modifier: Modifier = Modifier) {
    Box(modifier.fillMaxSize().padding(24.dp), contentAlignment = Alignment.Center) {
        Surface(
            color = W_Kaca,
            shape = RoundedCornerShape(22.dp),
            border = BorderStroke(1.dp, W_KacaTepi),
        ) {
            Column(
                Modifier.padding(horizontal = 22.dp, vertical = 20.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Text(judul, style = MaterialTheme.typography.titleMedium, color = W_Teks, textAlign = TextAlign.Center)
                Spacer(Modifier.height(6.dp))
                Text(
                    isi,
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksKedua,
                    textAlign = TextAlign.Center,
                )
            }
        }
    }
}

// ---------------- Percakapan ----------------

@Composable
private fun Percakapan(
    k: Keadaan,
    onTutup: () -> Unit,
    onBuka: (String, String) -> Unit,
    onKirim: (String, String, Pesan?, Pesan?) -> Unit,
    onKirimMedia: (String, String, String, String, Pesan?, Boolean, Boolean) -> Unit,
    onKirimLokasi: (String, Double, Double, String) -> Unit,
    onKirimKontak: (String, String, String) -> Unit,
    onTeruskan: (Pesan, String) -> Unit,
    onHapusSemua: (String, String) -> Unit,
    onKetik: (String, Boolean) -> Unit,
    onBuatPoll: (String, String, List<String>, Boolean) -> Unit,
    onPilihPoll: (String, String, List<Int>) -> Unit,
    onBukaSekali: (String, String) -> Unit,
    onBintang: (String, String, Boolean) -> Unit,
    onReaksi: (String, String, String) -> Unit,
    onBuang: (String, String) -> Unit,
    onArsip: (String, Boolean) -> Unit,
    onBisu: (String, Boolean) -> Unit,
    onBersihkanGalat: () -> Unit,
    onMuatInfoGrup: (String) -> Unit,
    onMuatTagGrup: (String) -> Unit,
    onUbahGrup: (String, String, String) -> Unit,
    onUbahPeserta: (String, String, List<String>) -> Unit,
    onKeluarGrup: (String) -> Unit,
    onMuatMintaGabung: (String) -> Unit,
    onPutuskanGabung: (String, List<String>, Boolean) -> Unit,
    onBuatUlangTautan: (String) -> Unit,
    onMintaRiwayat: (String) -> Unit,
    onUbahNamaKontak: (String, String) -> Unit,
    onMuatFotoOrang: (String) -> Unit,
    onMuatLama: (String) -> Unit,
    onGalat: (String) -> Unit,
    onUnduhMedia: (String, String) -> Unit,
    onMuatInfoPesan: (String, String) -> Unit,
    onTutupInfoPesan: () -> Unit,
    onSematkan: (String, String, Boolean) -> Unit,
    onEksporChat: (String) -> Unit,
    onMuatMedia: (String) -> Unit,
    onBersihkanMedia: () -> Unit,
    onBlokirKontak: (String, Boolean) -> Unit,
    onHapusChat: (String) -> Unit,
    onBersihkanChat: (String) -> Unit = {},
) {
    val jid = k.terbuka ?: return
    val ctx = LocalContext.current
    // Draf per percakapan: disimpan sambil mengetik, dimuat lagi saat
    // chat dibuka. `remember(jid)` memastikan draf tidak berpindah
    // saat berganti percakapan.
    val draf = remember(ctx) {
        ctx.getSharedPreferences("draf_pesan", android.content.Context.MODE_PRIVATE)
    }
    val listState = rememberLazyListState()
    LaunchedEffect(Unit) {
        Whatspett.muatBalasOtomatis()
        Whatspett.muatSetelanAI()
    }
    // Tombol "ke bawah" hanya bergantung pada satu boolean. Membaca
    // `listState.canScrollForward` langsung di komposisi membuat
    // SELURUH percakapan ikut digambar ulang tiap frame gulir
    // (posisi daftar berubah tiap saat) — itu yang membuat gulir
    // tersendat. derivedStateOf memisahkannya: pembacaan berubah
    // hanya ketika nilainya benar-benar berubah.
    val bisaKeBawah by remember(listState) { derivedStateOf { listState.canScrollForward } }
    // Muat riwayat yang lebih lama saat daftar digulir sampai paling
    // atas. Dulu hanya 300 pesan terakhir yang bisa dibaca; sekarang
    // sisanya diambil bertahap. Penjaga di sisi mesin mencegah
    // permintaan berulang saat posisi tetap di atas.
    LaunchedEffect(jid, listState) {
        var pernahGulir = false
        snapshotFlow { listState.firstVisibleItemIndex to listState.isScrollInProgress }
            .distinctUntilChanged()
            .collect { (indeks, menggulir) ->
                if (indeks > 4) pernahGulir = true
                if (pernahGulir && indeks == 0 && menggulir) onMuatLama(jid)
            }
    }
    var teks by remember(jid) { mutableStateOf(draf.getString(jid, "") ?: "") }
    var balas by remember(jid) { mutableStateOf<Pesan?>(null) }
    var edit by remember(jid) { mutableStateOf<Pesan?>(null) }

    fun simpanDraf(isi: String) {
        draf.edit().let { e ->
            if (isi.isEmpty()) e.remove(jid) else e.putString(jid, isi)
        }.apply()
    }
    var infoGrup by remember { mutableStateOf(false) }
    var infoKontak by remember { mutableStateOf(false) }
    var kosongkanChat by remember(jid) { mutableStateOf(false) }
    // Pencarian di dalam percakapan ini ("" = kotak terbuka, null = tutup).
    var cariChat by remember(jid) { mutableStateOf<String?>(null) }
    // Ubin media yang diketuk dari info kontak: tutup lembar lalu
    // gulir ke pesannya di percakapan.
    var kePesan by remember { mutableStateOf<String?>(null) }
    var teruskanPilih by remember { mutableStateOf<Pesan?>(null) }
    var menuLampiran by remember { mutableStateOf(false) }
    var dialogPoll by remember { mutableStateOf(false) }
    var dialogLokasi by remember { mutableStateOf(false) }
    var dialogKontak by remember { mutableStateOf(false) }
    var dialogNama by remember { mutableStateOf(false) }
    var dialogJadwal by remember { mutableStateOf(false) }
    // Teks cepat: potongan pesan yang disimpan pengguna (fitur khas
    // Whatspett, tidak ada di WhatsApp).
    var teksCepatBuka by remember { mutableStateOf(false) }
    var teksCepatSimpan by remember { mutableStateOf(false) }
    val teksCepat = remember(ctx) {
        ctx.getSharedPreferences("teks_cepat", android.content.Context.MODE_PRIVATE)
    }
    var daftarTeksCepat by remember {
        mutableStateOf(teksCepat.getStringSet("daftar", emptySet())?.sorted().orEmpty())
    }
    fun simpanTeksCepat(isi: String) {
        val baru = (daftarTeksCepat + isi.trim()).filter { it.isNotBlank() }.distinct().sorted()
        teksCepat.edit().putStringSet("daftar", baru.toSet()).apply()
        daftarTeksCepat = baru
    }
    fun hapusTeksCepat(isi: String) {
        val baru = daftarTeksCepat - isi
        teksCepat.edit().putStringSet("daftar", baru.toSet()).apply()
        daftarTeksCepat = baru
    }
    var penuh by remember { mutableStateOf<Pesan?>(null) }
    // Orang yang di-tag dan baru diketuk: lembar info kontaknya.
    var sebutanTerbuka by remember(jid) { mutableStateOf<Sebutan?>(null) }
    var emojiTerbuka by remember { mutableStateOf(false) }
    var modePilih by remember { mutableStateOf(false) }
    var terpilih by remember { mutableStateOf(setOf<String>()) }
    var teruskanBanyak by remember { mutableStateOf(false) }
    var merekam by remember { mutableStateOf(false) }
    // Rekaman mikrofon yang dikunci dengan geser ke atas: jari boleh
    // dilepas, rekaman tetap jalan sampai ditekan kirim/batal.
    var suaraTerkunci by remember { mutableStateOf(false) }
    var perekam by remember { mutableStateOf<MediaRecorder?>(null) }
    var berkasSuara by remember { mutableStateOf<File?>(null) }
    var lanjutRekam by remember { mutableStateOf(false) }
    var dicobaFoto by remember { mutableStateOf(setOf<String>()) }
    var stikerTersimpan by remember { mutableStateOf(emptyList<File>()) }
    var stikerMenu by remember { mutableStateOf<Pesan?>(null) }
    // Paket `.wastickers` yang baru dibaca: menunggu tombol "Tambah ke
    // Whatspett". Berkasnya masih di folder sementara.
    var paketImpor by remember { mutableStateOf<Pair<HasilImpor, File>?>(null) }
    // Favorit stiker: nama berkas di filesDir/stiker. WhatsApp memakai
    // favorit sebagai saringan di panel stiker; sama di sini.
    val prefStiker = remember {
        ctx.getSharedPreferences("stiker", android.content.Context.MODE_PRIVATE)
    }
    var stikerFavorit by remember {
        mutableStateOf(prefStiker.getStringSet("favorit", emptySet())?.toSet() ?: emptySet())
    }
    fun simpanFavorit(s: Set<String>) {
        prefStiker.edit().putStringSet("favorit", s).apply()
        stikerFavorit = s
    }
    // Daftar ulang isi folder stiker (dipakai setelah simpan/buat/impor).
    // Hanya berkas gambar: berkas audio damping bersuara ikut tersimpan
    // di folder yang sama dan tidak boleh tampil sebagai stiker rusak.
    fun segarkanStiker() {
        stikerTersimpan = runCatching {
            File(ctx.filesDir, "stiker").listFiles()
                ?.filter { it.length() > 0 && it.extension.lowercase() in setOf("webp", "webm", "mp4") }
                ?: emptyList()
        }.getOrDefault(emptyList())
    }
    // Pesan yang sedang disorot sesaat setelah lompat dari kutipan.
    var sorot by remember { mutableStateOf<String?>(null) }
    // Spanduk semat menampilkan satu pesan saja; ini indeks yang
    // sedang tampil saat sematannya lebih dari satu.
    var sematAktif by remember(jid) { mutableStateOf(0) }

    // Sorotan hilang sendiri, seperti WhatsApp.
    LaunchedEffect(sorot) {
        if (sorot != null) {
            delay(1200)
            sorot = null
        }
    }

    val skop = rememberCoroutineScope()

    val chat = k.chats.firstOrNull { it.jid == jid }
    val grup = chat?.grup == true || jid.endsWith("@g.us")
    val baris = remember(k.pesan) { susunBaris(k.pesan) }

    // Dari ubin media di info kontak: gulir ke pesan yang diketuk.
    LaunchedEffect(kePesan) {
        val id = kePesan ?: return@LaunchedEffect
        val idx = baris.indexOfFirst { it is Baris.Isi && it.p.id == id }
        if (idx >= 0) {
            sorot = id
            listState.animateScrollToItem(idx)
        }
        kePesan = null
    }
    // Titik "pesan belum dibaca" pertama (indeks di [baris]).
    val indeksBelum = remember(baris, k.belumDibacaAwal) {
        indeksBelumDibaca(baris, k.belumDibacaAwal)
    }
    // Peta pesan per id, untuk mengambil media pesan yang dikutip.
    val petaPesan = remember(k.pesan) { k.pesan.associateBy { it.id } }
    // Nama pengirim pesan yang dikutip (balasan), dari chat/kontak/pesan yang ada.
    // Kunci selalu dibuang akhiran perangkatnya (":97"). Pesan grup
    // datang sebagai "100000000000010:97@lid" di pengirim, tetapi
    // kutipan menyimpan "100000000000010@lid" TANPA akhiran itu —
    // tanpa penyamaan ini nama pengirim yang dikutip jatuh ke deretan
    // angka ("nomorRapi"), dan foto pengirimnya pun tak ketemu.
    val namaJid = remember(k.chats, k.kontak, baris) {
        buildMap {
            k.chats.forEach { if (it.nama.isNotBlank()) put(tanpaPerangkat(it.jid), it.nama) }
            k.kontak.forEach { if (it.nama.isNotBlank()) put(tanpaPerangkat(it.jid), it.nama) }
            for (b in baris) if (b is Baris.Isi && b.p.nama.isNotBlank()) {
                put(tanpaPerangkat(b.p.pengirim), b.p.nama)
            }
        }
    }

    // Foto pengirim grup: pakai yang sudah ada di daftar chat/kontak,
    // lalu unduh sisanya satu per satu.
    val fotoOrang = remember(k.chats, k.kontak, k.fotoOrang) {
        buildMap {
            k.chats.forEach { if (it.fotoBerkas.isNotEmpty()) put(tanpaPerangkat(it.jid), it.fotoBerkas) }
            k.kontak.forEach { if (it.fotoBerkas.isNotEmpty()) put(tanpaPerangkat(it.jid), it.fotoBerkas) }
            k.fotoOrang.forEach { (j, f) -> if (f.isNotEmpty()) put(tanpaPerangkat(j), f) }
        }
    }
    // Cadangan: cari foto lewat NAMA, karena JID pengirim lama bisa
    // tidak ada di peta. Dulu ini `firstOrNull` linier atas SELURUH
    // kontak untuk SETIAP gelembung, tiap kali digambar — di grup
    // besar itu ribuan perbandingan teks per frame gulir. Sekali
    // disusun jadi peta, pencariannya O(1).
    val fotoNama = remember(k.kontak) {
        buildMap {
            k.kontak.forEach {
                if (it.fotoBerkas.isNotEmpty() && it.nama.isNotBlank()) put(it.nama, it.fotoBerkas)
            }
        }
    }
    fun fotoUntuk(p: Pesan): String =
        fotoOrang[tanpaPerangkat(p.pengirim)] ?: fotoNama[p.nama].orEmpty()

    LaunchedEffect(grup, k.pesan) {
        if (!grup) return@LaunchedEffect
        for (p in k.pesan) {
            val j = p.pengirim
            if (p.dariSaya || j.isEmpty() ||
                fotoOrang[tanpaPerangkat(j)] != null || dicobaFoto.contains(j)
            ) continue
            dicobaFoto = dicobaFoto + j
            onMuatFotoOrang(j)
        }
    }

    LaunchedEffect(menuLampiran, emojiTerbuka) {
        if (menuLampiran || emojiTerbuka) {
            stikerTersimpan = runCatching {
                File(ctx.filesDir, "stiker").listFiles()?.filter { it.length() > 0 } ?: emptyList()
            }.getOrDefault(emptyList())
        }
    }

    // Izin rekam diminta sekali; hasilnya baru memulai perekaman.
    val izinRekam = rememberLauncherForActivityResult(
        ActivityResultContracts.RequestPermission(),
    ) { boleh -> if (boleh) lanjutRekam = true }

    fun mulaiRekam() {
        if (ContextCompat.checkSelfPermission(ctx, android.Manifest.permission.RECORD_AUDIO) !=
            android.content.pm.PackageManager.PERMISSION_GRANTED
        ) {
            izinRekam.launch(android.Manifest.permission.RECORD_AUDIO)
            return
        }
        // Jangan menumpuk perekam: menekan mikrofon dua kali cepat
        // bisa memanggil fungsi ini saat rekaman pertama masih jalan,
        // dan perekam lama jadi bocor (mikrofon tetap terbuka).
        if (perekam != null) return

        // Pesan suara WhatsApp memakai Opus di dalam OGG; penerima
        // tidak bisa memutar PTT dengan kodek lain. Kalau perangkat
        // tidak punya encoder Opus, jatuh ke MPEG-4/AAC — dikirim
        // sebagai audio biasa supaya tetap bisa diputar.
        for (ogg in listOf(true, false)) {
            val f = File(ctx.cacheDir, "suara_${System.currentTimeMillis()}." + if (ogg) "ogg" else "m4a")
            var dibuat: MediaRecorder? = null
            val r = runCatching {
                // Konstruktor tanpa konteks usang sejak API 31.
                val rekaman = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                    MediaRecorder(ctx)
                } else {
                    @Suppress("DEPRECATION")
                    MediaRecorder()
                }
                rekaman.apply {
                    dibuat = this
                    setAudioSource(MediaRecorder.AudioSource.MIC)
                    if (ogg) {
                        setOutputFormat(MediaRecorder.OutputFormat.OGG)
                        setAudioEncoder(MediaRecorder.AudioEncoder.OPUS)
                        setAudioEncodingBitRate(32_000)
                        setAudioSamplingRate(48_000)
                    } else {
                        setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
                        setAudioEncoder(MediaRecorder.AudioEncoder.AAC)
                        setAudioEncodingBitRate(64_000)
                        setAudioSamplingRate(44_100)
                    }
                    setOutputFile(f.absolutePath)
                    prepare()
                    start()
                }
            }
            if (r.isSuccess) {
                perekam = r.getOrNull()
                berkasSuara = f
                merekam = true
                return
            }
            // Percobaan gagal: perekam setengah jadi WAJIB dilepas,
            // kalau tidak mikrofon tetap dipegang sampai app ditutup.
            runCatching { dibuat?.release() }
            f.delete()
        }
        // Kedua format ditolak perangkat: beri tahu pengguna, jangan
        // diam saja seolah tombolnya tidak berfungsi.
        onGalat("Perangkat ini tidak bisa merekam pesan suara")
    }

    fun hentikanRekam(kirim: Boolean) {
        val r = perekam
        perekam = null
        merekam = false
        suaraTerkunci = false
        val f = berkasSuara
        berkasSuara = null
        // stop() MELEMPAR kalau rekaman terlalu pendek atau berkasnya
        // rusak. Dulu hasilnya diabaikan: berkas setengah jadi tetap
        // dikirim sebagai pesan suara dan penerima melihat "terjadi
        // kesalahan di file audio".
        val jadi = runCatching { r?.stop() }.isSuccess
        runCatching { r?.release() }
        if (kirim && jadi && f != null && f.length() > 0) {
            onKirimMedia(jid, "suara", f.absolutePath, "", balas, false, false)
            balas = null
            // Berkas sengaja TIDAK dihapus di sini: pengiriman jalan
            // di korutin lain dan masih perlu membacanya. Cache
            // dibersihkan sistem nanti.
        } else {
            f?.delete()
        }
    }

    // Perekam WAJIB dilepas saat layar chat ditinggalkan. Tanpa ini,
    // menekan kembali saat merekam meninggalkan MediaRecorder hidup:
    // mikrofon tetap terbuka (indikator rekam menyala) dan berkas
    // rekaman menggantung di cache.
    DisposableEffect(Unit) {
        onDispose {
            runCatching { perekam?.stop() }
            runCatching { perekam?.release() }
            perekam = null
            berkasSuara?.delete()
            berkasSuara = null
        }
    }

    LaunchedEffect(lanjutRekam) {
        if (lanjutRekam) {
            lanjutRekam = false
            mulaiRekam()
        }
    }

    // Kamera dalam-aplikasi: ketuk ikon kamera (foto/video), tahan =
    // rekam video bulat. Dulu yang terbuka adalah aplikasi kamera lain,
    // sehingga strip galeri dan tahan-untuk-rekam tidak mungkin ada.
    var kameraCepat by remember { mutableStateOf(false) }
    var rekamBulat by remember { mutableStateOf(false) }

    if (kameraCepat) {
        KameraCepat(
            onTutup = { kameraCepat = false },
            // Bisa dipanggil beberapa kali saat mengirim banyak gambar;
            // layar ditutup lewat onTutup, bukan di sini.
            onKirim = { jenis, berkas, _durasi, keterangan, hd, sekaliLihat ->
                onKirimMedia(jid, jenis, berkas, keterangan, balas, hd, sekaliLihat)
                if (keterangan.isNotEmpty()) {
                    teks = ""
                    simpanDraf("")
                }
                balas = null
            },
        )
    }

    if (rekamBulat) {
        PerekamBulat(
            onTutup = { rekamBulat = false },
            onKirim = { berkas, _ ->
                rekamBulat = false
                onKirimMedia(jid, "ptv", berkas, "", balas, false, false)
                balas = null
            },
        )
    }

    /**
     * Menyalin berkas stiker ke folder stiker lokal supaya bisa
     * dipakai lagi. Ekstensi aslinya dipertahankan: stiker animasi
     * (`.webm`/`.mp4`) tidak boleh berubah nama jadi `.webp`, kalau
     * tidak StikerMedia memperlakukannya sebagai gambar diam.
     *
     * Stiker bersuara: audionya berkas terpisah, jadi ikut disalin
     * dengan nama dasar yang sama. Tanpa ini stiker yang disimpan
     * kembali menjadi stiker diam.
     *
     * @return nama berkas di folder stiker, atau `null` bila gagal.
     */
    suspend fun simpanStiker(p: Pesan): String? {
        val src = File(p.mediaBerkas)
        if (!src.exists()) return null
        return runCatching {
            val dir = File(ctx.filesDir, "stiker").apply { mkdirs() }
            val nama = p.id + "." + src.extension.ifEmpty { "webp" }
            src.copyTo(File(dir, nama), overwrite = true)
            if (p.audioMime.isNotEmpty()) {
                val jalur = p.audioStiker.ifEmpty { Whatspett.unduhSuaraStiker(p.chatJid, p.id) }
                val audio = File(jalur)
                if (jalur.isNotEmpty() && audio.exists() && audio.length() > 0) {
                    audio.copyTo(File(dir, p.id + "." + audio.extension.ifEmpty { "ogg" }), overwrite = true)
                }
            }
            nama
        }.getOrNull()
    }

    fun togel(id: String) {
        val baru = if (terpilih.contains(id)) terpilih - id else terpilih + id
        terpilih = baru
        if (baru.isEmpty()) modePilih = false
    }

    fun keluarPilih() {
        modePilih = false
        terpilih = emptySet()
    }

    // Tombol kembali mengakhiri Mode Pilih dulu, baru menutup chat.
    // Saat merekam, kembali membatalkan rekaman (bukan menutup chat).
    BackHandler(enabled = merekam) { hentikanRekam(false) }
    BackHandler(enabled = modePilih) { keluarPilih() }

    // Gulir ke pesan terbaru HANYA saat pesan terakhir berganti.
    // Dulu kuncinya `k.pesan.size`: memuat pesan lama menambah jumlah
    // pesan, jadi pengguna yang sedang membaca riwayat di atas malah
    // terlempar ke dasar percakapan setiap kali "Muat pesan lama".
    val idTerakhir = k.pesan.lastOrNull()?.id
    // Sekali per percakapan: kalau ada pesan belum dibaca, mulai dari
    // pembatasnya (seperti WhatsApp), bukan dari dasar.
    var sudahGulir by remember(jid) { mutableStateOf(false) }
    LaunchedEffect(idTerakhir, indeksBelum) {
        if (k.pesan.isEmpty()) return@LaunchedEffect
        if (!sudahGulir) {
            // Tunggu LazyColumn selesai mengukur daftar ini SEBELUM
            // menggulir. Saat pesan baru tiba, baris yang tadinya
            // menampilkan "Memuat pesan…" baru saja berubah menjadi
            // LazyColumn; scrollToItem yang dipanggil sebelum itemnya
            // terukur mendarat meleset sehingga pembatas belum-dibaca
            // tidak sampai ke layar.
            snapshotFlow { listState.layoutInfo.totalItemsCount }
                .first { it >= baris.size }
            sudahGulir = true
            val b = indeksBelum
            if (b != null) {
                listState.scrollToItem(b.coerceAtMost(baris.lastIndex))
            } else {
                // Tidak ada yang belum dibaca: mendarat di dasar.
                // scrollToItem menaruh item terakhir di ATAS; untuk chat
                // panjang ia mentok di dasar. scrollBy menyusulkan
                // supaya pesan terakhir tidak terpotong di tepi bawah.
                listState.scrollToItem(baris.lastIndex)
                listState.scrollBy(100_000f)
            }
            return@LaunchedEffect
        }
        // Pesan berikutnya hanya menggulir kalau pengguna memang berada
        // di dekat dasar. Tanpa ini, pesan baru yang datang saat ia
        // membaca riwayat di atas melemparkan layarnya ke dasar —
        // posisi baca hilang.
        val terlihatTerakhir = listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0
        if (terlihatTerakhir < baris.lastIndex - 1) return@LaunchedEffect
        listState.scrollToItem(baris.lastIndex)
        listState.scrollBy(100_000f)
    }

    // Pemilih berkas: hasilnya langsung dikirim sesuai jenis yang
    // dipilih. `jenisMedia` diisi tombol lampiran sebelum peluncur
    // dibuka.
    var jenisMedia by remember { mutableStateOf("gambar") }
    val pemilihBerkas = rememberLauncherForActivityResult(
        ActivityResultContracts.GetContent(),
    ) { uri ->
        if (uri != null) onKirimMedia(jid, jenisMedia, uri.toString(), teks.trim(), balas, false, false)
        teks = ""
        simpanDraf("")
        balas = null
    }

    // Impor paket stiker `.wastickers` (ZIP berisi berkas *.webp).
    // Dibaca dulu ke folder sementara supaya paketnya bisa dipratinjau
    // (nama + penulis dari manifest.json) sebelum benar-benar dipasang.
    val pemilihWastickers = rememberLauncherForActivityResult(
        ActivityResultContracts.GetContent(),
    ) { uri ->
        if (uri != null) {
            skop.launch {
                val hasil = withContext(Dispatchers.IO) {
                    runCatching {
                        val tmp = File(ctx.cacheDir, "paket_${System.currentTimeMillis()}")
                            .apply { mkdirs() }
                        val h = ctx.contentResolver.openInputStream(uri)
                            ?.use { inp -> imporWastickers(inp, tmp) }
                            ?: HasilImpor()
                        h to tmp
                    }.getOrNull()
                }
                if (hasil == null || hasil.first.jumlah == 0) {
                    hasil?.second?.deleteRecursively()
                    android.widget.Toast.makeText(
                        ctx,
                        "Paket stiker kosong atau tidak valid.",
                        android.widget.Toast.LENGTH_SHORT,
                    ).show()
                } else {
                    paketImpor = hasil
                }
            }
        }
    }

    // Buat satu stiker dari gambar biasa (potong persegi, 512x512 WebP).
    val pemilihBuatStiker = rememberLauncherForActivityResult(
        ActivityResultContracts.GetContent(),
    ) { uri ->
        if (uri != null) {
            skop.launch {
                val ok = withContext(Dispatchers.IO) {
                    runCatching {
                        val dir = File(ctx.filesDir, "stiker").apply { mkdirs() }
                        val f = File(dir, "buat_${System.currentTimeMillis()}.webp")
                        ctx.contentResolver.openInputStream(uri)?.use { inp ->
                            buatStikerWebp(inp, f)
                        } ?: false
                    }.getOrDefault(false)
                }
                segarkanStiker()
                android.widget.Toast.makeText(
                    ctx,
                    if (ok) "Stiker dibuat." else "Gambar tidak bisa dijadikan stiker.",
                    android.widget.Toast.LENGTH_SHORT,
                ).show()
            }
        }
    }

    Column(Modifier.fillMaxSize()) {
        if (modePilih) {
            // Mode Pilih: bilah simbol di ATAS menggantikan kepala
            // percakapan, persis seperti WhatsApp.
            val satu = k.pesan.firstOrNull { terpilih.contains(it.id) }
            BarisPilih(
                jumlah = terpilih.size,
                onTutup = { keluarPilih() },
                onReaksi = { e -> satu?.let { onReaksi(jid, it.id, e) }; keluarPilih() },
                onBalas = {
                    satu?.let { balas = it; edit = null }
                    keluarPilih()
                },
                onBintang = {
                    k.pesan.filter { terpilih.contains(it.id) }
                        .forEach { onBintang(jid, it.id, !it.bintang) }
                    keluarPilih()
                },
                onTeruskan = { teruskanBanyak = true },
                onHapus = {
                    terpilih.forEach { onBuang(jid, it) }
                    keluarPilih()
                },
                bisaSunting = satu != null && satu.dariSaya && satu.jenis == "teks" &&
                    !satu.sekaliLihat && !satu.dihapus && !satu.ditahan,
                onSunting = {
                    satu?.let { edit = it; teks = it.teks; balas = null }
                    keluarPilih()
                },
                bisaHapusSemua = satu != null && satu.dariSaya && !satu.sekaliLihat && !satu.dihapus,
                onHapusSemua = {
                    satu?.let { onHapusSemua(jid, it.id) }
                    keluarPilih()
                },
                bisaInfo = satu != null && satu.dariSaya && grup,
                onInfo = {
                    satu?.let { onMuatInfoPesan(jid, it.id) }
                    keluarPilih()
                },
                bisaSemat = satu != null && !satu.sekaliLihat && !satu.dihapus && !satu.ditahan,
                sudahSemat = satu != null && k.semat.any { it.id == satu.id },
                onSemat = {
                    satu?.let { p ->
                        onSematkan(jid, p.id, k.semat.none { it.id == p.id })
                    }
                    keluarPilih()
                },
                bisaSalin = k.pesan.any { terpilih.contains(it.id) && it.teks.isNotBlank() },
                onSalin = {
                    val isi = k.pesan.filter { terpilih.contains(it.id) }
                        .sortedBy { it.waktu }
                        .map { it.teks }
                        .filter { it.isNotBlank() }
                    if (isi.isNotEmpty()) {
                        val papan = ctx.getSystemService(android.content.Context.CLIPBOARD_SERVICE)
                            as android.content.ClipboardManager
                        papan.setPrimaryClip(
                            android.content.ClipData.newPlainText("pesan", isi.joinToString("\n")),
                        )
                        android.widget.Toast.makeText(
                            ctx, "Disalin ke papan klip", android.widget.Toast.LENGTH_SHORT,
                        ).show()
                    }
                    keluarPilih()
                },
            )
        } else {
            KepalaPercakapan(
                judul = chat?.nama?.ifEmpty { k.judulTerbuka } ?: k.judulTerbuka,
                jid = jid,
                foto = chat?.fotoBerkas
                    ?: k.kontak.firstOrNull { it.jid == jid }?.fotoBerkas
                    ?: "",
                arsip = chat?.diarsip == true,
                bisu = chat?.dibisukan == true,
                grup = grup,
                mengetik = k.ketik[jid],
                online = k.online.contains(jid),
                onTutup = onTutup,
                onArsip = { onArsip(jid, it) },
                onBisu = { onBisu(jid, it) },
                onUbahNama = if (!grup) ({ dialogNama = true }) else null,
                onInfo = {
                    if (grup) {
                        onMuatInfoGrup(jid)
                        onMuatMintaGabung(jid)
                        infoGrup = true
                    } else {
                        onMuatMedia(jid)
                        infoKontak = true
                    }
                },
                onMuatRiwayat = { onMintaRiwayat(jid) },
                onEkspor = { onEksporChat(jid) },
                onJadwalkan = { dialogJadwal = true },
                onTeksCepat = { teksCepatBuka = true },
                onCari = { cariChat = if (cariChat == null) "" else null },
                onKosongkan = { kosongkanChat = true },
            )
        }

        k.galat?.let { BarisGalat(it, onBersihkanGalat) }

        // Spanduk pesan tersemat: SATU baris saja seperti WhatsApp.
        // Kalau lebih dari satu, ketukan berpindah ke sematan berikutnya
        // dan lencana kecil menunjukkan jumlahnya.
        if (k.semat.isNotEmpty()) {
            val aktif = (sematAktif % k.semat.size + k.semat.size) % k.semat.size
            val s = k.semat[aktif]
            SpandukSemat(
                p = s,
                jumlah = k.semat.size,
                nomor = aktif + 1,
                onKetuk = {
                    val idx = baris.indexOfFirst { it is Baris.Isi && it.p.id == s.id }
                    if (idx >= 0) {
                        sorot = s.id
                        skop.launch { listState.animateScrollToItem(idx) }
                    }
                    if (k.semat.size > 1) sematAktif = (aktif + 1) % k.semat.size
                },
                onLepas = {
                    sematAktif = 0
                    onSematkan(jid, s.id, false)
                },
            )
        }

        // Cari pesan di dalam percakapan ini. Dulu pencarian hanya ada
        // di Beranda (lintas chat), jadi untuk menemukan satu kalimat
        // di chat yang sedang dibuka orang harus keluar dulu.
        // Memakai `cariChat` milik fungsi ini; dulu ada deklarasi kedua
        // di sini yang membayangi, sehingga kotak cari tak pernah muncul.
        if (cariChat != null) {
            val kueri = cariChat.orEmpty()
            val hasil = remember(kueri, baris) {
                if (kueri.isBlank()) emptyList()
                else baris.filterIsInstance<Baris.Isi>()
                    .filter { it.p.teks.contains(kueri, ignoreCase = true) }
            }
            androidx.compose.foundation.layout.Column(
                Modifier
                    .fillMaxWidth()
                    .background(W_Kaca)
                    .padding(horizontal = 12.dp, vertical = 6.dp),
            ) {
                androidx.compose.foundation.text.BasicTextField(
                    value = kueri,
                    onValueChange = { cariChat = it },
                    singleLine = true,
                    textStyle = MaterialTheme.typography.bodyMedium.copy(color = com.whatspett.ui.theme.W_Teks),
                    cursorBrush = androidx.compose.ui.graphics.SolidColor(W_Langit),
                    modifier = Modifier
                        .fillMaxWidth()
                        .background(com.whatspett.ui.theme.W_KacaNaik, androidx.compose.foundation.shape.RoundedCornerShape(20.dp))
                        .padding(horizontal = 14.dp, vertical = 9.dp),
                    decorationBox = { dalam ->
                        if (kueri.isEmpty()) {
                            Text(
                                "Cari di percakapan ini",
                                style = MaterialTheme.typography.bodyMedium,
                                color = W_TeksRedup,
                            )
                        }
                        dalam()
                    },
                )
                Row(
                    Modifier.fillMaxWidth().padding(top = 4.dp),
                    verticalAlignment = androidx.compose.ui.Alignment.CenterVertically,
                ) {
                    Text(
                        if (kueri.isBlank()) "" else "${hasil.size} pesan cocok",
                        style = MaterialTheme.typography.labelSmall,
                        color = W_TeksKedua,
                        modifier = Modifier.weight(1f),
                    )
                    Text(
                        "Tutup",
                        style = MaterialTheme.typography.labelLarge,
                        color = W_Langit,
                        modifier = Modifier
                            .clickable { cariChat = null }
                            .padding(6.dp),
                    )
                }
                if (kueri.isNotBlank()) {
                    hasil.take(30).forEach { b ->
                        Row(
                            Modifier
                                .fillMaxWidth()
                                .clickable {
                                    val idx = baris.indexOfFirst { it is Baris.Isi && it.p.id == b.p.id }
                                    if (idx >= 0) {
                                        sorot = b.p.id
                                        skop.launch { listState.animateScrollToItem(idx) }
                                    }
                                    cariChat = null
                                }
                                .padding(vertical = 8.dp),
                            verticalAlignment = androidx.compose.ui.Alignment.CenterVertically,
                        ) {
                            Column(Modifier.weight(1f)) {
                                Text(
                                    b.p.teks.replace('\n', ' '),
                                    style = MaterialTheme.typography.bodySmall,
                                    color = com.whatspett.ui.theme.W_Teks,
                                    maxLines = 2,
                                    overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                                )
                                Text(
                                    "${b.p.nama.ifEmpty { if (b.p.dariSaya) "Kamu" else nomorRapi(b.p.pengirim) }} · ${waktuRapi(b.p.waktu)}",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = W_TeksRedup,
                                )
                            }
                        }
                    }
                }
            }
        }

        Box(Modifier.weight(1f).fillMaxWidth()) {
            if (baris.isEmpty()) {
                // "Sedang memuat" berbeda dari "memang belum ada
                // pesan". Dulu keduanya tampil sama, sehingga chat
                // yang isinya masih dalam perjalanan terlihat kosong.
                if (k.memuatPesan) {
                    KosongKaca(judul = "Memuat pesan…", isi = "Sebentar, isi percakapan sedang dibaca.")
                } else {
                    KosongKaca(judul = "Belum ada pesan", isi = "Tulis pesan pertama di percakapan ini.")
                }
            } else {
                LazyColumn(
                    state = listState,
                    modifier = Modifier.fillMaxSize(),
                    contentPadding = PaddingValues(top = 8.dp, bottom = 10.dp),
                ) {
                    itemsIndexed(
                        items = baris,
                        key = { _, b -> when (b) { is Baris.Hari -> "h:${b.label}"; is Baris.Isi -> "${b.p.chatJid}|${b.p.id}" } },
                        // Pemisah hari dan gelembung isinya beda jauh.
                        // Tanpa ini Compose mencoba memakai ulang slot
                        // yang sama untuk keduanya saat menggulir.
                        contentType = { _, b -> if (b is Baris.Hari) "hari" else "isi" },
                    ) { i, b ->
                        when (b) {
                            is Baris.Hari -> PemisahHari(b.label)
                            is Baris.Isi -> Column {
                            // Pembatas "belum dibaca" di atas pesan pertama
                            // yang belum dibaca.
                            if (i == indeksBelum) PemisahBelumDibaca()
                            // Media pesan yang dikutip (kalau ada & filenya ada).
                            // Video bulat/video ikut: kutipannya harus menampilkan
                            // pratinjau, bukan hanya tulisan "Video bulat".
                            val bq = if (b.p.balasId.isNotEmpty()) petaPesan[b.p.balasId] else null
                            val med = if (bq != null && (bq.jenis == "gambar" || bq.jenis == "stiker" ||
                                    bq.jenis == "ptv" || bq.jenis == "video") &&
                                bq.mediaBerkas.isNotEmpty() && File(bq.mediaBerkas).exists()
                            ) bq.mediaBerkas else ""
                            Gelembung(
                                p = b.p,
                                tampilkanNama = b.nama,
                                // Ekor hanya untuk pesan MASUK, dan hanya di
                                // AWAL rentetan: ujungnya menunjuk foto
                                // profil pengirim di kiri-atas. Pesan keluar
                                // polos, seperti di rancangan.
                                ekorRentetan = !b.p.dariSaya && b.awal,
                                saya = k.saya,
                                grup = grup,
                                foto = if (grup && !b.p.dariSaya) fotoUntuk(b.p) else "",
                                modePilih = modePilih,
                                terpilih = terpilih.contains(b.p.id),
                                sorot = sorot == b.p.id,
                                onBukaSekali = { onBukaSekali(jid, b.p.id) },
                                onKetukSebutan = { sebutanTerbuka = it },
                                onPilih = {
                                    // Tekan lama = mulai Mode Pilih (seperti
                                    // WhatsApp), bukan panel bawah.
                                    if (modePilih) {
                                        togel(b.p.id)
                                    } else {
                                        modePilih = true
                                        terpilih = setOf(b.p.id)
                                    }
                                },
                                onKetuk = {
                                    when {
                                        modePilih -> togel(b.p.id)
                                        // Stiker (diterima maupun dikirim
                                        // sendiri): sekali ketuk membuka
                                        // lembar stiker, bukan tekan lama.
                                        b.p.jenis == "stiker" && b.p.mediaBerkas.isNotEmpty() ->
                                            stikerMenu = b.p
                                        (b.p.jenis == "gambar" || b.p.jenis == "video" ||
                                            b.p.jenis == "ptv" || b.p.jenis == "gif") &&
                                            !b.p.sekaliLihat ->
                                            penuh = b.p
                                    }
                                },
                                onBalasCepat = {
                                    // Saluran satu arah: tidak ada balasan.
                                    if (!b.p.sekaliLihat && !b.p.dihapus && !jid.endsWith("@newsletter")) {
                                        balas = b.p
                                        edit = null
                                    }
                                },
                                onUnduhMedia = { onUnduhMedia(jid, b.p.id) },
                                sedangUnduh = k.unduhMedia.contains(b.p.id),
                                onBukaChat = onBuka,
                                onPilihPoll = { idx -> onPilihPoll(jid, b.p.id, idx) },
                                namaJid = { namaJid[tanpaPerangkat(it)].orEmpty() },
                                onKetukKutipan = { id ->
                                    val idx = baris.indexOfFirst { it is Baris.Isi && it.p.id == id }
                                    if (idx >= 0) {
                                        sorot = id
                                        skop.launch { listState.animateScrollToItem(idx) }
                                    }
                                },
                                balasMedia = med,
                                balasJenis = bq?.jenis.orEmpty(),
                            )
                            }
                        }
                    }
                }
                // Tombol gulir ke bawah muncul saat riwayat digeser ke atas.
                if (bisaKeBawah) {
                    Surface(
                        color = W_KacaNaik,
                        shape = CircleShape,
                        border = BorderStroke(1.dp, W_KacaTepi),
                        modifier = Modifier
                            .align(Alignment.BottomEnd)
                            .padding(end = 14.dp, bottom = 14.dp)
                            .size(40.dp)
                            .clickable {
                                skop.launch {
                                    listState.animateScrollToItem(baris.lastIndex)
                                    listState.scrollBy(100_000f)
                                }
                            },
                    ) {
                        Box(contentAlignment = Alignment.Center) {
                            Icon(
                                Icons.Filled.KeyboardArrowDown,
                                contentDescription = "Ke pesan terbaru",
                                tint = W_Teks,
                                modifier = Modifier.size(24.dp),
                            )
                        }
                    }
                }
            }
        }

        // Sedang merekam pesan suara.
        if (merekam) {
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(
                    Modifier.size(9.dp).clip(CircleShape).background(W_Bahaya),
                )
                Spacer(Modifier.width(8.dp))
                Text(
                    if (suaraTerkunci) {
                        "Rekaman terkunci — ketuk Kirim untuk mengakhiri"
                    } else {
                        "Merekam pesan suara… geser ke atas untuk kunci, ke kiri untuk batal"
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = W_Bahaya,
                    modifier = Modifier.weight(1f),
                )
                if (suaraTerkunci) {
                    TextButton(onClick = { hentikanRekam(true) }) { Text("Kirim") }
                }
                TextButton(onClick = { hentikanRekam(false) }) { Text("Batal") }
            }
        }

        // Pratinjau balasan / suntingan di atas komposer.
        (balas ?: edit)?.let { p ->
            Row(
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box(
                    Modifier
                        .size(width = 3.dp, height = 34.dp)
                        .background(W_Langit),
                )
                Spacer(Modifier.width(8.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        if (edit != null) "Menyunting pesan" else "Membalas ${p.nama.ifEmpty { nomorRapi(p.pengirim) }}",
                        style = MaterialTheme.typography.labelMedium,
                        color = W_Langit,
                    )
                    Text(
                        p.teks.ifEmpty { labelJenis(p.jenis) },
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
                IconButton(onClick = { balas = null; edit = null }) {
                    Icon(Icons.Filled.Close, contentDescription = "Batal", tint = W_TeksRedup)
                }
            }
        }

        // ---- Saran @sebutan (tag grup) ----
        // Hanya token di UJUNG teks yang disarankan: itulah yang sedang
        // diketik. Kursor di tengah teks menuntut TextFieldValue; belum
        // perlu. ponytail: cukup ujung teks, tambah TextFieldValue kalau
        // pengguna mengeluh soal itu.
        val tokenTag = teks.takeLastWhile { !it.isWhitespace() }.takeIf { it.startsWith("@") }.orEmpty()
        val anggotaTag = if (grup) k.anggotaTag else emptyList()
        LaunchedEffect(jid, tokenTag) {
            // Dibaca dari basis data; kalau kosong, Go menariknya sekali
            // dari server. Hanya diminta selama daftarnya masih kosong,
            // jadi tidak membanjiri setiap ketikan.
            if (tokenTag.isNotEmpty() && anggotaTag.isEmpty()) onMuatTagGrup(jid)
        }
        val q = tokenTag.drop(1)
        val saranTag = if (tokenTag.isEmpty()) {
            emptyList()
        } else {
            anggotaTag.filter {
                it.nama.contains(q, true) || it.jid.substringBefore("@").contains(q)
            }.take(6)
        }
        if (saranTag.isNotEmpty()) {
            Surface(
                color = W_KacaNaik,
                shape = RoundedCornerShape(14.dp),
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.fillMaxWidth().padding(horizontal = 10.dp),
            ) {
                Column {
                    saranTag.forEach { a ->
                        val label = a.nama.ifEmpty { a.jid.substringBefore("@") }
                        Row(
                            modifier = Modifier.fillMaxWidth()
                                .clickable {
                                    // Ganti token "@..." yang sedang diketik
                                    // dengan nama lengkapnya; Go yang mengubahnya
                                    // jadi nomor + mentionedJID saat dikirim.
                                    teks = teks.dropLast(tokenTag.length) + "@" + label + " "
                                }
                                .padding(horizontal = 14.dp, vertical = 10.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                label,
                                style = MaterialTheme.typography.bodyMedium,
                                color = W_Teks,
                            )
                            if (a.admin) {
                                Spacer(Modifier.width(6.dp))
                                Text(
                                    "admin",
                                    style = MaterialTheme.typography.labelSmall,
                                    color = W_TeksRedup,
                                )
                            }
                        }
                    }
                }
            }
        }

        Komposer(
            nilai = teks,
            onUbah = {
                teks = it
                // Simpan draf saat mengetik (kecuali saat menyunting pesan).
                if (edit == null) simpanDraf(it)
                // Indikator mengetik, sama seperti WhatsApp.
                onKetik(jid, it.isNotEmpty())
            },
            onKirim = {
                val isi = teks.trim()
                if (isi.isNotEmpty()) {
                    onKirim(jid, isi, balas, edit)
                    teks = ""
                    simpanDraf("")
                    balas = null
                    edit = null
                    onKetik(jid, false)
                }
            },
            onLampiran = { menuLampiran = true },
            onKamera = { kameraCepat = true },
            onKameraBulat = { rekamBulat = true },
            onEmoji = { emojiTerbuka = !emojiTerbuka },
            onSuara = { if (merekam) hentikanRekam(true) else mulaiRekam() },
            onSuaraTahan = {
                // Tahan mikrofon = langsung merekam. Kalau rekaman bebas
                // (ketuk sekali) sudah jalan, biarkan saja.
                if (perekam == null) mulaiRekam()
            },
            // Lepas setelah menahan = kirim. Ketukan singkat tidak
            // sampai sini (lihat gestur di Komposer): rekaman lanjut
            // mode bebas seperti sebelumnya.
            onSuaraLepas = { if (perekam != null) hentikanRekam(true) },
            onSuaraBatal = { if (perekam != null || merekam) hentikanRekam(false) },
            onSuaraKunci = { suaraTerkunci = true },
            terkunci = suaraTerkunci,
            merekam = merekam,
            panelEmoji = emojiTerbuka,
            bacaSaja = jid.endsWith("@newsletter"),
        )

        // Panel ekspresi berada DI BAWAH kotak ketik (bukan menutupi
        // layar). Saat terbuka, papan ketik disembunyikan — lihat
        // Komposer — sehingga panel mengisi bagian bawah seperti
        // WhatsApp: papan ketik "berubah" menjadi papan emoji/stiker.
        if (emojiTerbuka) {
            Surface(
                color = W_Padat.copy(alpha = 0.78f),
                shape = RoundedCornerShape(topStart = 16.dp, topEnd = 16.dp),
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier
                    .fillMaxWidth()
                    .height(300.dp),
            ) {
                PanelEkspresi(
                    stiker = stikerTersimpan,
                    favorit = stikerFavorit,
                    onPilihStiker = { f ->
                        emojiTerbuka = false
                        onKirimMedia(jid, "stiker", f.absolutePath, "", null, false, false)
                    },
                    onImporStiker = {
                        emojiTerbuka = false
                        pemilihWastickers.launch("*/*")
                    },
                    onBuatStiker = {
                        emojiTerbuka = false
                        pemilihBuatStiker.launch("image/*")
                    },
                    onEmoji = { e ->
                        teks += e
                        onKetik(jid, true)
                    },
                    onGif = { jalur ->
                        emojiTerbuka = false
                        onKirimMedia(jid, "gif", jalur, "", null, false, false)
                    },
                    onHapus = { teks = teks.dropLast(1) },
                    onPilihGif = {
                        emojiTerbuka = false
                        jenisMedia = "gif"
                        pemilihBerkas.launch("video/*")
                    },
                )
            }
        }
    }

    if (menuLampiran) {
        Lampiran(
            stiker = stikerTersimpan,
            onPilihStiker = { f ->
                menuLampiran = false
                onKirimMedia(jid, "stiker", f.absolutePath, "", null, false, false)
            },
            onImporStiker = {
                menuLampiran = false
                pemilihWastickers.launch("*/*")
            },
            onBuatStiker = {
                menuLampiran = false
                pemilihBuatStiker.launch("image/*")
            },
            onTutup = { menuLampiran = false },
            onPilih = { jenis ->
                menuLampiran = false
                when (jenis) {
                    "lokasi" -> dialogLokasi = true
                    "kontak" -> dialogKontak = true
                    "poll" -> dialogPoll = true
                    else -> {
                        jenisMedia = jenis
                        // "stiker/*" bukan MIME yang dikenal, jadi pakai */* untuk stiker.
                        // Video bulat dan GIF tetap berkas video.
                        val mime = when (jenis) {
                            "dokumen", "stiker" -> "*/*"
                            "ptv", "gif" -> "video/*"
                            else -> "$jenis/*"
                        }
                        pemilihBerkas.launch(mime)
                    }
                }
            },
        )
    }

    if (dialogPoll) {
        DialogPoll(
            onTutup = { dialogPoll = false },
            onBuat = { tanya, pilihan, banyak ->
                dialogPoll = false
                onBuatPoll(jid, tanya, pilihan, banyak)
            },
        )
    }
    if (dialogLokasi) {
        DialogDuaTeks(
            judul = "Kirim lokasi",
            label1 = "Lintang (contoh -6.2)",
            label2 = "Bujur (contoh 106.8)",
            onTutup = { dialogLokasi = false },
            onSimpan = { a, b ->
                val la = a.toDoubleOrNull()
                val bu = b.toDoubleOrNull()
                if (la != null && bu != null) {
                    dialogLokasi = false
                    onKirimLokasi(jid, la, bu, "")
                }
            },
        )
    }
    if (dialogKontak) {
        DialogDuaTeks(
            judul = "Kirim kartu kontak",
            label1 = "Nama",
            label2 = "Nomor WhatsApp",
            onTutup = { dialogKontak = false },
            onSimpan = { nama, nomor ->
                dialogKontak = false
                onKirimKontak(jid, nama, nomor)
            },
        )
    }

    stikerMenu?.let { p ->
        LembarStiker(
            p = p,
            favorit = (p.id + "." + File(p.mediaBerkas).extension.ifEmpty { "webp" }) in stikerFavorit,
            onTambahPaket = {
                stikerMenu = null
                skop.launch {
                    if (simpanStiker(p) != null) {
                        segarkanStiker()
                        android.widget.Toast.makeText(
                            ctx, "Stiker ditambahkan.", android.widget.Toast.LENGTH_SHORT,
                        ).show()
                    }
                }
            },
            onEdit = {
                stikerMenu = null
                pemilihBuatStiker.launch("image/*")
            },
            onFavorit = { mau ->
                stikerMenu = null
                skop.launch {
                    val nama = simpanStiker(p)
                    if (nama != null) {
                        simpanFavorit(if (mau) stikerFavorit + nama else stikerFavorit - nama)
                        segarkanStiker()
                    }
                }
            },
            onTutup = { stikerMenu = null },
        )
    }

    // Pratinjau paket stiker setelah `.wastickers` dibaca: nama paket,
    // penulis, dan sedikit contoh stiker. Baru dipasang kalau pengguna
    // menekan "Tambah ke Whatspett".
    paketImpor?.let { (hasil, tmp) ->
        val pratinjau = remember(tmp) {
            tmp.listFiles()?.filter { it.length() > 0 }?.sortedBy { it.name } ?: emptyList()
        }
        AlertDialog(
            onDismissRequest = { tmp.deleteRecursively(); paketImpor = null },
            title = { Text(hasil.nama.ifBlank { "Paket stiker" }) },
            text = {
                Column {
                    if (hasil.penulis.isNotBlank()) {
                        Text(
                            "oleh ${hasil.penulis}",
                            style = MaterialTheme.typography.bodySmall,
                            color = W_TeksKedua,
                        )
                    }
                    Text(
                        "${hasil.jumlah} stiker",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                    )
                    Spacer(Modifier.height(10.dp))
                    Column(Modifier.verticalScroll(rememberScrollState())) {
                        pratinjau.chunked(4).forEach { baris ->
                            Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                                baris.forEach { f ->
                                    StikerMedia(f.absolutePath, maksLebar = 56.dp, maksTinggi = 56.dp)
                                }
                            }
                        }
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = {
                    val dir = File(ctx.filesDir, "stiker").apply { mkdirs() }
                    pratinjau.forEach {
                        runCatching { it.copyTo(File(dir, it.name), overwrite = true) }
                    }
                    tmp.deleteRecursively()
                    paketImpor = null
                    segarkanStiker()
                    android.widget.Toast.makeText(
                        ctx, "Paket stiker ditambahkan.", android.widget.Toast.LENGTH_SHORT,
                    ).show()
                }) { Text("Tambah ke Whatspett") }
            },
            dismissButton = {
                TextButton(onClick = { tmp.deleteRecursively(); paketImpor = null }) { Text("Batal") }
            },
        )
    }

    if (k.infoPesanId.isNotEmpty()) {
        val sudah = k.infoPesan.filter { it.status >= 3 }
        AlertDialog(
            onDismissRequest = onTutupInfoPesan,
            title = { Text("Info pesan") },
            text = {
                if (sudah.isEmpty()) {
                    Text("Belum ada anggota yang membaca pesan ini.")
                } else {
                    Column(
                        Modifier
                            .heightIn(max = 360.dp)
                            .verticalScroll(rememberScrollState()),
                    ) {
                        Text(
                            "Dibaca oleh ${sudah.size} orang",
                            style = MaterialTheme.typography.labelMedium,
                            color = W_TeksKedua,
                        )
                        Spacer(Modifier.height(6.dp))
                        sudah.forEach { t ->
                            Row(
                                Modifier.fillMaxWidth().padding(vertical = 6.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Icon(
                                    Icons.Filled.CheckCircle,
                                    contentDescription = null,
                                    tint = W_Langit,
                                    modifier = Modifier.size(16.dp),
                                )
                                Spacer(Modifier.width(8.dp))
                                Text(
                                    t.nama.ifEmpty { nomorRapi(t.jid) },
                                    color = W_Teks,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                            }
                        }
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = onTutupInfoPesan) { Text("Tutup") }
            },
        )
    }

    // Pemilih tujuan teruskan: daftar percakapan yang sudah ada.
    teruskanPilih?.let { p ->
        PilihTujuan(
            chats = k.chats.filter { it.jid != jid },
            kontak = k.kontak,
            onTutup = { teruskanPilih = null },
            onPilih = { tujuan -> onTeruskan(p, tujuan); teruskanPilih = null },
        )
    }

    if (kosongkanChat) {
        AlertDialog(
            onDismissRequest = { kosongkanChat = false },
            title = { Text("Kosongkan chat ini?") },
            text = {
                Text(
                    "Semua pesan dan media di percakapan ini akan dihapus dari perangkat ini. " +
                        "Chat tetap ada di daftar. Percakapan di HP primer tidak terpengaruh.",
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    kosongkanChat = false
                    onBersihkanChat(jid)
                }) { Text("Kosongkan", color = W_Bahaya) }
            },
            dismissButton = {
                TextButton(onClick = { kosongkanChat = false }) { Text("Batal") }
            },
        )
    }

    if (infoKontak) {
        val orang = k.kontak.firstOrNull { it.jid == jid }
        LembarInfoKontak(
            nama = chat?.nama ?: k.judulTerbuka,
            jid = jid,
            tentang = orang?.tentang ?: "",
            foto = chat?.fotoBerkas ?: orang?.fotoBerkas ?: "",
            bisu = chat?.dibisukan == true,
            arsip = chat?.diarsip == true,
            diblokir = orang?.diblokir == true,
            media = k.mediaChat,
            memuatMedia = k.memuatMedia,
            onTutup = { infoKontak = false; onBersihkanMedia() },
            onBisu = { onBisu(jid, it) },
            onArsip = { onArsip(jid, it) },
            onBlokir = { onBlokirKontak(jid, it) },
            onHapus = { infoKontak = false; onHapusChat(jid) },
            onKeMedia = { p -> infoKontak = false; kePesan = p.id },
            balasOtomatis = k.balasOtomatis.contains(jid),
            aiSiap = k.ai.kunciAktifTerpasang && k.ai.status.isNotBlank(),
            onBalasOtomatis = { on -> Whatspett.aturBalasOtomatis(jid, on) },
        )
    }

    if (infoGrup) {
        val info = k.infoGrup
        if (info != null && info.jid == jid) {
            LembarInfoGrup(
                info = info,
                onTutup = { infoGrup = false },
                onUbah = { apa, nilai -> onUbahGrup(jid, apa, nilai) },
                onUbahPeserta = { aksi, peserta -> onUbahPeserta(jid, aksi, peserta) },
                onKeluar = { infoGrup = false; onKeluarGrup(jid) },
                mintaGabung = k.mintaGabung,
                onPutuskanGabung = { peserta, setuju -> onPutuskanGabung(jid, peserta, setuju) },
                onBuatUlangTautan = { onBuatUlangTautan(jid) },
                foto = fotoOrang,
                onMuatFoto = onMuatFotoOrang,
                onBuka = { j, n -> infoGrup = false; onBuka(j, n) },
                onCari = { infoGrup = false; cariChat = "" },
            )
        } else {
            // Masih memuat dari server. Jangan tutupi percakapan:
            // cukup lembar kecil supaya pengguna tahu apa yang
            // sedang ditunggu.
            ModalBottomSheet(
                onDismissRequest = { infoGrup = false },
                sheetState = rememberModalBottomSheetState(),
            ) {
                Row(
                    Modifier.fillMaxWidth().padding(28.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Text(
                        "Memuat info grup…",
                        style = MaterialTheme.typography.bodyMedium,
                        color = W_TeksKedua,
                    )
                }
            }
        }
    }

    // Orang yang di-tag dan baru diketuk: lembar kecil berisi kontaknya.
    sebutanTerbuka?.let { s ->
        LembarSebutan(
            jid = s.jid,
            nama = s.nama,
            foto = fotoOrang[s.jid].orEmpty(),
            onBukaChat = { sebutanTerbuka = null; onBuka(s.jid, s.nama) },
            onTutup = { sebutanTerbuka = null },
        )
    }

    if (dialogNama) {
        DialogNama(
            awal = chat?.nama ?: k.judulTerbuka,
            onTutup = { dialogNama = false },
            onSimpan = { nama -> dialogNama = false; onUbahNamaKontak(jid, nama) },
        )
    }

    if (dialogJadwal) {
        DialogDuaTeks(
            judul = "Jadwalkan pesan",
            label1 = "Teks pesan",
            label2 = "Dalam berapa menit",
            onTutup = { dialogJadwal = false },
            onSimpan = { pesan, menit ->
                dialogJadwal = false
                val m = menit.toIntOrNull()
                if (m == null || m <= 0) {
                    android.widget.Toast.makeText(
                        ctx,
                        "Isi menit dengan angka lebih dari 0",
                        android.widget.Toast.LENGTH_SHORT,
                    ).show()
                } else {
                    Whatspett.jadwalkan(jid, pesan, System.currentTimeMillis() + m * 60_000L)
                    android.widget.Toast.makeText(
                        ctx,
                        "Pesan dijadwalkan $m menit lagi",
                        android.widget.Toast.LENGTH_SHORT,
                    ).show()
                }
            },
        )
    }

    // Teks cepat: pilih potongan pesan tersimpan, atau simpan yang
    // sedang diketik. Fitur khas Whatspett — WhatsApp tidak punya ini.
    if (teksCepatBuka) {
        LembarTeksCepat(
            daftar = daftarTeksCepat,
            onTutup = { teksCepatBuka = false },
            onPakai = { isi ->
                teksCepatBuka = false
                teks = isi
                simpanDraf(isi)
                onKetik(jid, true)
            },
            onHapus = ::hapusTeksCepat,
            onTambah = {
                teksCepatBuka = false
                teksCepatSimpan = true
            },
        )
    }
    if (teksCepatSimpan) {
        DialogTeks(
            judul = "Simpan teks cepat",
            label = "Teks",
            awal = teks,
            onTutup = { teksCepatSimpan = false },
            onSimpan = {
                teksCepatSimpan = false
                if (it.isNotBlank()) {
                    simpanTeksCepat(it)
                    android.widget.Toast.makeText(
                        ctx,
                        "Teks cepat tersimpan",
                        android.widget.Toast.LENGTH_SHORT,
                    ).show()
                }
            },
        )
    }

    penuh?.let { awal ->
        // Pesan bisa berubah selagi dialog terbuka (mis. unduhan baru
        // selesai); ambil versi terbaru dari daftar supaya berkasnya
        // ikut muncul tanpa perlu ditutup-buka.
        val p = k.pesan.firstOrNull { it.id == awal.id } ?: awal
        MediaPenuh(
            p,
            sedangUnduh = k.unduhMedia.contains(p.id),
            onUnduh = { onUnduhMedia(jid, p.id) },
            onTeruskan = { teruskanPilih = p; penuh = null },
        ) { penuh = null }
    }

    if (teruskanBanyak) {
        val dipilihPesan = k.pesan.filter { terpilih.contains(it.id) }
        PilihTujuan(
            chats = k.chats.filter { it.jid != jid },
            kontak = k.kontak,
            onTutup = { teruskanBanyak = false },
            onPilih = { tujuan ->
                dipilihPesan
                    .filter { !it.sekaliLihat && !it.dihapus && !it.ditahan }
                    .forEach { onTeruskan(it, tujuan) }
                teruskanBanyak = false
                modePilih = false
                terpilih = emptySet()
            },
        )
    }
}

@Composable
private fun SpandukSemat(
    p: Pesan,
    onKetuk: () -> Unit,
    onLepas: () -> Unit,
    jumlah: Int = 1,
    nomor: Int = 1,
) {
    val ringkas = when {
        p.teks.isNotBlank() -> p.teks
        p.jenis == "gambar" -> "Foto"
        p.jenis == "video" -> "Video"
        p.jenis == "audio" -> "Pesan suara"
        p.jenis == "stiker" -> "Stiker"
        p.jenis == "dokumen" -> "Dokumen"
        p.jenis == "lokasi" -> "Lokasi"
        p.jenis == "kontak" -> "Kontak"
        else -> "Pesan"
    }
    Row(
        Modifier.fillMaxWidth()
            .background(W_KacaNaik)
            .clickable(onClick = onKetuk)
            .padding(horizontal = 12.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(
            IkonSemat,
            contentDescription = null,
            tint = W_Langit,
            modifier = Modifier.size(18.dp),
        )
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text("Pesan tersemat", style = MaterialTheme.typography.labelSmall, color = W_Langit)
                if (jumlah > 1) {
                    Spacer(Modifier.width(6.dp))
                    Box(
                        Modifier
                            .clip(CircleShape)
                            .background(W_Langit.copy(alpha = 0.18f))
                            .padding(horizontal = 6.dp, vertical = 1.dp),
                    ) {
                        Text(
                            "$nomor/$jumlah",
                            style = MaterialTheme.typography.labelSmall,
                            color = W_Langit,
                        )
                    }
                }
            }
            Text(
                ringkas,
                style = MaterialTheme.typography.bodySmall,
                color = W_Teks,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        IconButton(onClick = onLepas) {
            Icon(
                Icons.Filled.Close,
                contentDescription = "Lepas sematan",
                tint = W_TeksKedua,
                modifier = Modifier.size(18.dp),
            )
        }
    }
}

@Composable
private fun KepalaPercakapan(
    judul: String,
    jid: String,
    foto: String = "",
    arsip: Boolean,
    bisu: Boolean,
    grup: Boolean,
    mengetik: String?,
    online: Boolean,
    onTutup: () -> Unit,
    onArsip: (Boolean) -> Unit,
    onBisu: (Boolean) -> Unit,
    onUbahNama: (() -> Unit)? = null,
    onInfo: () -> Unit,
    onMuatRiwayat: () -> Unit,
    onEkspor: () -> Unit,
    onJadwalkan: () -> Unit,
    // Fitur khas Whatspett: teks siap pakai yang disimpan pengguna.
    onTeksCepat: (() -> Unit)? = null,
    onCari: () -> Unit = {},
    onKosongkan: () -> Unit = {},
) {
    var menu by remember { mutableStateOf(false) }

    Row(
        modifier = Modifier.fillMaxWidth().height(64.dp).padding(start = 2.dp, end = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconButton(onClick = onTutup) {
            Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Kembali", tint = W_OnLatar)
        }
        Box(Modifier.clickable(onClick = onInfo)) {
            Avatar(nama = judul, jid = jid, ukuran = 40.dp, foto = foto)
            // Titik "online" di sudut avatar, seperti rancangan layar 02.
            if (online && mengetik == null) {
                Box(
                    Modifier
                        .align(Alignment.BottomEnd)
                        .size(11.dp)
                        .clip(CircleShape)
                        .background(W_OnLine)
                        .border(2.dp, W_KacaNaik, CircleShape),
                )
            }
        }
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f).clickable(onClick = onInfo)) {
            Text(
                judul,
                style = MaterialTheme.typography.titleMedium,
                color = W_OnLatar,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Row(verticalAlignment = Alignment.CenterVertically) {
                if (arsip) Penanda("arsip")
                if (bisu) {
                    if (arsip) Spacer(Modifier.width(4.dp))
                    Penanda("bisu")
                }
                if (arsip || bisu) Spacer(Modifier.width(6.dp))
                // Baris status di bawah judul. Untuk chat perorangan
                // TIDAK ada teks pengganti: label "tersimpan lokal"
                // dulu muncul di sini dan menyesatkan — seolah
                // percakapannya bukan dengan orang sungguhan.
                // WhatsApp asli menampilkan "online" atau
                // "terakhir dilihat …"; kita hanya tahu yang pertama.
                val status = when {
                    mengetik != null -> if (mengetik.isEmpty()) "sedang mengetik…" else "$mengetik sedang mengetik…"
                    online -> "Online"
                    grup -> "grup"
                    else -> ""
                }
                if (status.isNotEmpty()) {
                    Text(
                        status,
                        style = MaterialTheme.typography.labelSmall,
                        color = when {
                            mengetik != null -> W_OnLatar
                            online -> W_OnLatar
                            else -> W_OnLatarRedup
                        },
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
        }
        IconButton(onClick = onCari) {
            Icon(Icons.Filled.Search, contentDescription = "Cari di percakapan", tint = W_OnLatar)
        }
        Box {
            IconButton(onClick = { menu = true }) {
                Icon(Icons.Filled.MoreVert, contentDescription = "Opsi percakapan", tint = W_OnLatar)
            }
            MenuTema(expanded = menu, onDismissRequest = { menu = false }) {
                if (onUbahNama != null) {
                    DropdownMenuItem(
                        text = { Text("Ubah nama kontak") },
                        leadingIcon = { Icon(Icons.Filled.Edit, contentDescription = null) },
                        onClick = { menu = false; onUbahNama() },
                    )
                }
                DropdownMenuItem(
                    text = { Text(if (grup) "Info grup" else "Info kontak") },
                    leadingIcon = { Icon(Icons.Filled.Info, contentDescription = null) },
                    onClick = { menu = false; onInfo() },
                )
                DropdownMenuItem(
                    text = { Text("Kosongkan chat", color = W_Bahaya) },
                    leadingIcon = { Icon(Icons.Filled.Delete, contentDescription = null, tint = W_Bahaya) },
                    onClick = { menu = false; onKosongkan() },
                )
                DropdownMenuItem(
                    text = { Text(if (arsip) "Keluarkan dari arsip" else "Arsipkan") },
                    onClick = { menu = false; onArsip(!arsip) },
                )
                DropdownMenuItem(
                    text = { Text(if (bisu) "Bunyikan" else "Bisukan") },
                    onClick = { menu = false; onBisu(!bisu) },
                )
                DropdownMenuItem(
                    text = { Text("Muat pesan lama") },
                    leadingIcon = { Icon(Icons.Filled.Refresh, contentDescription = null) },
                    onClick = { menu = false; onMuatRiwayat() },
                )
                DropdownMenuItem(
                    text = { Text("Ekspor chat") },
                    leadingIcon = { Icon(Icons.Filled.Share, contentDescription = null) },
                    onClick = { menu = false; onEkspor() },
                )
                DropdownMenuItem(
                    text = { Text("Jadwalkan pesan") },
                    leadingIcon = { Icon(Icons.Filled.Check, contentDescription = null) },
                    onClick = { menu = false; onJadwalkan() },
                )
                if (onTeksCepat != null) {
                    DropdownMenuItem(
                        text = { Text("Teks cepat") },
                        leadingIcon = { Icon(Icons.Filled.Edit, contentDescription = null) },
                        onClick = { menu = false; onTeksCepat() },
                    )
                }
            }
        }
    }
}

/** Bilah simbol Mode Pilih di atas: menggantikan kepala percakapan. */
@Composable
private fun BarisPilih(
    jumlah: Int,
    onTutup: () -> Unit,
    onReaksi: (String) -> Unit,
    onBalas: () -> Unit,
    onBintang: () -> Unit,
    onTeruskan: () -> Unit,
    onHapus: () -> Unit,
    bisaSunting: Boolean = false,
    onSunting: () -> Unit = {},
    bisaHapusSemua: Boolean = false,
    onHapusSemua: () -> Unit = {},
    bisaInfo: Boolean = false,
    onInfo: () -> Unit = {},
    bisaSemat: Boolean = false,
    sudahSemat: Boolean = false,
    onSemat: () -> Unit = {},
    bisaSalin: Boolean = false,
    onSalin: () -> Unit = {},
) {
    val emoji = listOf("?", "??", "😂", "😮", "😢", "?")
    var menu by remember { mutableStateOf(false) }
    Column(
        Modifier.fillMaxWidth()
            .background(W_Kaca)
            .padding(start = 4.dp, end = 4.dp, bottom = if (jumlah == 1) 6.dp else 4.dp),
    ) {
        Row(Modifier.fillMaxWidth().height(56.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onTutup) {
                Icon(Icons.Filled.Close, contentDescription = "Batal pilih", tint = W_Teks)
            }
            Text(
                "$jumlah",
                style = MaterialTheme.typography.titleMedium,
                color = W_Teks,
                modifier = Modifier.padding(start = 6.dp),
            )
            Spacer(Modifier.weight(1f))
            IconButton(onClick = onBalas) {
                Icon(Icons.Filled.Share, contentDescription = "Balas", tint = W_Teks)
            }
            IconButton(onClick = onBintang) {
                Icon(Icons.Filled.Star, contentDescription = "Bintangi", tint = W_Teks)
            }
            IconButton(onClick = onTeruskan) {
                Icon(Icons.AutoMirrored.Filled.Send, contentDescription = "Teruskan", tint = W_Teks)
            }
            IconButton(onClick = onHapus) {
                Icon(Icons.Filled.Delete, contentDescription = "Hapus", tint = W_Bahaya)
            }
            Box {
                IconButton(onClick = { menu = true }) {
                    Icon(Icons.Filled.MoreVert, contentDescription = "Lainnya", tint = W_Teks)
                }
                MenuTema(expanded = menu, onDismissRequest = { menu = false }) {
                    if (bisaSalin) {
                        DropdownMenuItem(
                            text = { Text("Salin") },
                            leadingIcon = { Icon(IkonSalin, contentDescription = null) },
                            onClick = { menu = false; onSalin() },
                        )
                    }
                    if (bisaSunting) {
                        DropdownMenuItem(
                            text = { Text("Sunting") },
                            leadingIcon = { Icon(Icons.Filled.Edit, contentDescription = null) },
                            onClick = { menu = false; onSunting() },
                        )
                    }
                    if (bisaHapusSemua) {
                        DropdownMenuItem(
                            text = { Text("Hapus untuk semua") },
                            leadingIcon = { Icon(Icons.Filled.Delete, contentDescription = null) },
                            onClick = { menu = false; onHapusSemua() },
                        )
                    }
                    if (bisaInfo) {
                        DropdownMenuItem(
                            text = { Text("Info pesan") },
                            leadingIcon = { Icon(Icons.Filled.Info, contentDescription = null) },
                            onClick = { menu = false; onInfo() },
                        )
                    }
                    if (bisaSemat) {
                        DropdownMenuItem(
                            text = { Text(if (sudahSemat) "Lepas sematan" else "Sematkan") },
                            leadingIcon = { Icon(Icons.Filled.Lock, contentDescription = null) },
                            onClick = { menu = false; onSemat() },
                        )
                    }
                }
            }
        }
        if (jumlah == 1) {
            Row(
                Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceEvenly,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                emoji.forEach { e ->
                    Surface(
                        onClick = { onReaksi(e) },
                        color = Color.Transparent,
                        shape = CircleShape,
                        modifier = Modifier.size(40.dp),
                    ) {
                        Box(contentAlignment = Alignment.Center) { Text(e, fontSize = 20.sp) }
                    }
                }
            }
        }
    }
}

internal sealed interface Baris {
    data class Hari(val label: String) : Baris
    data class Isi(
        val p: Pesan,
        val nama: Boolean,
        /** Pesan pertama satu rentetan (pengirim & waktu sama). */
        val awal: Boolean = false,
    ) : Baris
}

/**
 * Indeks baris tempat pembatas "belum dibaca" harus digambar.
 *
 * `jumlah` adalah banyaknya pesan MASUK yang belum dibaca. Pembatas
 * diletakkan tepat di atas pesan masuk ke-`jumlah` dari belakang,
 * yaitu pesan belum-dibaca yang paling awal. Mengembalikan `null`
 * bila tidak ada pesan belum dibaca yang bisa ditandai.
 */
internal fun indeksBelumDibaca(baris: List<Baris>, jumlah: Int): Int? {
    if (jumlah <= 0) return null
    var sisa = jumlah
    for (i in baris.indices.reversed()) {
        val b = baris[i]
        if (b is Baris.Isi && !b.p.dariSaya) {
            sisa--
            if (sisa == 0) return i
        }
    }
    return null
}

/**
 * Penanda voice note yang sedang berbunyi.
 *
 * Setiap gelembung punya `MediaPlayer` sendiri, jadi tanpa penanda
 * bersama dua voice note bisa berbunyi bersamaan. Objek ini sengaja
 * global (bukan state Compose) supaya bisa dibaca dari `LaunchedEffect`
 * tanpa memaksa seluruh daftar pesan ikut recompose.
 */
private object SuaraSedang {
    var id by mutableStateOf<String?>(null)
}

private fun susunBaris(ps: List<Pesan>): List<Baris> {
    val hasil = ArrayList<Baris>(ps.size + 8)
    var hariLalu = ""
    ps.forEachIndexed { i, p ->
        val label = labelHari(p.waktu)
        if (label.isNotEmpty() && label != hariLalu) {
            hasil += Baris.Hari(label)
            hariLalu = label
        }
        val sebelum = ps.getOrNull(i - 1)
        // Rentetan = pesan berurutan dari pengirim yang sama dalam 5
        // menit. Hanya pesan PERTAMA rentetan yang diberi nama/avatar
        // dan ekor, jadi keduanya memakai penanda `awal` yang sama.
        val awal = sebelum == null || sebelum.pengirim != p.pengirim ||
            p.waktu - sebelum.waktu > 5 * 60_000
        val nama = !p.dariSaya && awal
        hasil += Baris.Isi(p, nama, awal)
    }
    return hasil
}

@Composable
private fun PemisahHari(label: String) {
    Box(Modifier.fillMaxWidth().padding(vertical = 8.dp), contentAlignment = Alignment.Center) {
        Surface(
            color = W_OnLatar.copy(alpha = 0.14f),
            shape = CircleShape,
            border = BorderStroke(1.dp, W_OnLatar.copy(alpha = 0.35f)),
        ) {
            Text(
                label,
                style = MaterialTheme.typography.labelSmall,
                color = W_OnLatar,
                modifier = Modifier.padding(horizontal = 12.dp, vertical = 4.dp),
            )
        }
    }
}

/** Garis pemisah "Pesan belum dibaca", seperti di WhatsApp. */
@Composable
private fun PemisahBelumDibaca() {
    Box(Modifier.fillMaxWidth().padding(vertical = 6.dp), contentAlignment = Alignment.Center) {
        Surface(
            color = W_OnLatar.copy(alpha = 0.14f),
            shape = CircleShape,
            border = BorderStroke(1.dp, W_OnLatar.copy(alpha = 0.35f)),
        ) {
            Text(
                "Pesan belum dibaca",
                style = MaterialTheme.typography.labelSmall,
                color = W_OnLatar,
                modifier = Modifier.padding(horizontal = 12.dp, vertical = 4.dp),
            )
        }
    }
}

/**
 * Inset badan gelembung di sisi ekor (dp).
 *
 * Dipakai oleh gelembung berekor MAUPUN tanpa ekor supaya tepi kiri
 * (atau kanan, untuk pesan keluar) isi rentetan rata. Sebelum ini
 * gelembung tanpa ekor mulai di 0 sedangkan yang berekor di 9 dp,
 * sehingga isi rentetan bergeser.
 */
internal fun insetEkorDp(): Dp = 9.dp

/**
 * Bentuk gelembung mengikuti rancangan di folder `design`:
 * - pesan masuk dengan [ekor]: ekor di sudut kiri-ATAS, ujungnya menunjuk
 *   ke foto profil pengirim yang duduk di kiri-atas baris (bukan menukik
 *   ke bawah, dan bukan tonjolan di badannya);
 * - pesan keluar dan pesan lanjutan satu rentetan ([ekor] = false):
 *   polos, semua sudut membulat — di rancangan gelembung keluar memang
 *   tanpa ekor.
 *
 * Ekornya keris: sisi luarnya tegak menempel tepi, sisi dalamnya cekung
 * nyaris lurus, jadi bilahnya menyempit ke ujung dan tidak menggembol
 * seperti batu.
 */
private class BentukGelembung(
    private val masuk: Boolean,
    private val ekor: Boolean = true,
) : Shape {
    override fun createOutline(
        size: Size,
        layoutDirection: LayoutDirection,
        density: Density,
    ): Outline {
        val w = size.width
        val h = size.height
        if (w <= 0f || h <= 0f) return Outline.Rectangle(size.toRect())

        val r = with(density) { if (masuk) 16.dp.toPx() else 18.dp.toPx() }
        if (!ekor) {
            // Sisi ekor: badan mulai di inset yang SAMA dengan gelembung
            // berekor supaya tepi isi rentetan rata (pesan pertama
            // berekor, lanjutannya tidak). Pesan keluar dibiarkan mulai
            // di 0: ia memang tak pernah berekor, jadi rapat ke tepi.
            val tl = with(density) { insetEkorDp().toPx() }.coerceAtMost(w * 0.25f)
            val kiri = if (masuk) tl else 0f
            val rr = r.coerceAtMost(minOf((w - kiri) / 2f, h / 2f))
            val p = Path()
            p.addRoundRect(RoundRect(kiri, 0f, w, h, CornerRadius(rr, rr)))
            return Outline.Generic(p)
        }

        // Sisi luar ekor tegak dari pangkal di `tp` sampai ujung di y = 0,
        // jadi ujungnya berada di sudut ATAS dan mengarah ke avatar.
        val tp = with(density) { 12.dp.toPx() }.coerceAtMost(h * 0.35f)
        val tl = with(density) { insetEkorDp().toPx() }.coerceAtMost(w * 0.25f)
        val rr = r.coerceAtMost(
            minOf((w - tl) / 2f, (h - tp) / 2f),
        ).coerceAtLeast(1f)

        // Cermin mendatar: bentuk keluar = bentuk masuk dicerminkan pada
        // sumbu tegak, sehingga ekornya ada di kanan-atas.
        fun x(v: Float) = if (masuk) v else w - v

        val p = Path()
        // Pangkal sisi luar → ujung di sudut atas.
        p.moveTo(x(0f), tp)
        p.lineTo(x(0f), 0f)
        // Tepi atas badan.
        p.lineTo(x(w - rr), 0f)
        p.quadraticTo(x(w), 0f, x(w), rr)
        p.lineTo(x(w), h - rr)
        p.quadraticTo(x(w), h, x(w - rr), h)
        p.lineTo(x(tl + rr), h)
        p.quadraticTo(x(tl), h, x(tl), h - rr)
        // Sisi dalam ekor: naik dari tepi badan ke ujung atas. Kendali
        // kedua tepat DI ATAS titik akhir, jadi garisnya menyambung lurus
        // ke ujung dan sisi dalamnya tetap cekung — itulah bentuk keris.
        p.lineTo(x(tl), tp * 0.78f)
        p.cubicTo(
            x(tl), tp * 0.50f,
            x(tl * 0.42f), tp * 0.10f,
            x(0f), 0f,
        )
        p.close()
        return Outline.Generic(p)
    }
}

@Composable
private fun Gelembung(
    p: Pesan,
    tampilkanNama: Boolean,
    ekorRentetan: Boolean = true,
    saya: String,
    grup: Boolean,
    foto: String,
    modePilih: Boolean,
    terpilih: Boolean,
    sorot: Boolean = false,
    onBukaSekali: () -> Unit,
    onKetukSebutan: (Sebutan) -> Unit,
    onPilih: () -> Unit,
    onKetuk: () -> Unit,
    onBalasCepat: () -> Unit,
    onPilihPoll: (List<Int>) -> Unit,
    namaJid: (String) -> String,
    onKetukKutipan: (String) -> Unit,
    balasMedia: String = "",
    balasJenis: String = "",
    onUnduhMedia: () -> Unit = {},
    sedangUnduh: Boolean = false,
    // Membuka percakapan dengan JID ini (dipakai kartu profil pengirim
    // di grup, supaya bisa langsung di-chat seperti di daftar chat).
    onBukaChat: (String, String) -> Unit = { _, _ -> },
) {
    val g = LocalGelembung.current
    val sendiri = p.dariSaya
    // Pesan sistem grup (anggota masuk/keluar, admin): bukan
    // gelembung, cukup pil kecil di tengah pita.
    if (p.jenis == "sistem") {
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 24.dp, vertical = 6.dp),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                p.teks,
                style = MaterialTheme.typography.labelSmall,
                color = W_TeksKedua,
                textAlign = TextAlign.Center,
                modifier = Modifier
                    .clip(RoundedCornerShape(8.dp))
                    .background(W_KacaNaik)
                    .padding(horizontal = 10.dp, vertical = 5.dp),
            )
        }
        return
    }
    // Grup: tiap pengirim diberi rona sendiri. Rona gelap itu dirancang
    // untuk tema malam; di tema terang ia jadi kecokelatan dan
    // menghilangkan kesan kaca putih rancangan, jadi hanya dipakai
    // saat gelap (nama pengirim tetap berwarna sebagai pembeda).
    val warnaMasuk = if (grup && !sendiri && com.whatspett.ui.theme.Tampilan.gelap) {
        warnaGelembung(p.pengirim)
    } else {
        g.masuk
    }
    // Warna teks isi pesan. Dipakai juga oleh keterangan foto, yang
    // digambar di sini (bukan di dalam IsiPesan) supaya lebarnya
    // mengikuti gambar.
    val warnaTeks = if (sendiri) g.onKeluar else g.onMasuk
    // Warna nama/pengirim yang dikutip, seperti WhatsApp: warna si
    // pengirim (grup), abu-abu netral untuk pesan sendiri.
    val warnaKutipan = when {
        p.balasPengirim.isEmpty() -> if (sendiri) g.metaKeluar else W_Langit
        p.balasPengirim == saya -> if (sendiri) g.metaKeluar else g.metaMasuk
        grup -> warnaNama(p.balasPengirim)
        else -> W_Langit
    }
    var geser by remember(p.id) { mutableStateOf(0f) }
    // Getaran sekali saat geseran melewati ambang balas: tanda bahwa
    // melepas jari sekarang akan membalas pesan ini.
    var sudahGetar by remember(p.id) { mutableStateOf(false) }
    // Kartu profil pengirim (grup): bentuknya sama dengan yang muncul
    // saat avatar ditekan di daftar chat, jadi orangnya bisa langsung
    // di-chat dari sini.
    var profilBuka by remember(p.id) { mutableStateOf(false) }
    val haptik = LocalHapticFeedback.current
    // Sorotan sesaat setelah lompat dari kutipan: muncul langsung,
    // lalu memudar.
    val alfaSorot by animateFloatAsState(
        targetValue = if (sorot) 0.22f else 0f,
        animationSpec = tween(durationMillis = if (sorot) 0 else 900),
    )
    // Stiker: tanpa gelembung (menyatu latar), seperti WhatsApp —
    // termasuk saat berkasnya belum terunduh, supaya tidak jadi
    // gelembung kosong berisi jam saja.
    val stiker = p.jenis == "stiker"
    // Video bulat juga TANPA gelembung, persis WhatsApp: hanya
    // lingkarannya yang tampak di atas latar, bukan kartu terang.
    val tanpaGelembung = stiker || p.jenis == "ptv"
    // Semua media bergambar (foto, video, video bulat, GIF) yang
    // berkasnya sudah ada digambar sebagai BINGKAI: gelembung rapat
    // mengelilingi medianya, bukan baris teks. Dulu hanya foto yang
    // masuk ke sini; video/ptv/gif jatuh ke cabang "sisanya" dan
    // tampil sebagai baris teks — akar keluhan "video bulat kok
    // bentuknya file".
    // Berkasnya bisa SUDAH TIDAK ADA walau namanya masih tercatat:
    // cadangan (VACUUM INTO) hanya menyimpan basis data, sedangkan
    // folder media tidak ikut. Tanpa pemeriksaan ini, gelembungnya
    // digambar sebagai bingkai kosong dan tombol unduh tidak pernah
    // ditawarkan — padahal kunci unduhannya ikut tersimpan.
    val adaBerkas = remember(p.mediaBerkas) {
        p.mediaBerkas.isNotEmpty() && File(p.mediaBerkas).exists()
    }
    val tampilMedia = !stiker && p.poll == null &&
        (p.jenis == "gambar" || p.jenis == "video" || p.jenis == "ptv" || p.jenis == "gif") &&
        adaBerkas

    // Kutipan di dalam gelembung berteks dibuat selebar gelembungnya,
    // seperti WhatsApp. Untuk media/stiker/poll lebarnya mengikuti isi,
    // jadi penanda ini tidak dipakai di sana.
    val kutipanLebar = (p.balasId.isNotEmpty() || p.balasTeks.isNotEmpty()) &&
        !stiker && !tampilMedia && p.poll == null

    // Ekor di AWAL rentetan pesan masuk, ujungnya menunjuk ke avatar
    // pengirim di kiri-atas. Hanya stiker & video bulat yang tidak
    // berekor karena keduanya memang tanpa gelembung. Foto/video/GIF
    // ikut berekor: isinya diberi jarak `insetEkorDp() + 3 dp` dari
    // tepi, jadi ekornya tidak memotong bingkainya.
    val ekorIni = ekorRentetan && !tanpaGelembung
    val bentuk = remember(sendiri, ekorIni) {
        BentukGelembung(masuk = !sendiri, ekor = ekorIni)
    }

    Row(
        modifier = Modifier
            .fillMaxWidth()
            // Latar pita hanya digambar saat memang perlu (terpilih
            // atau baru disorot). Dulu selalu ada, walau alfa 0: satu
            // persegi selebar layar untuk SETIAP gelembung, tiap frame.
            .then(
                when {
                    terpilih -> Modifier.background(W_Langit.copy(alpha = 0.14f))
                    alfaSorot > 0f -> Modifier.background(W_Langit.copy(alpha = alfaSorot))
                    else -> Modifier
                }
            )
            .padding(horizontal = 10.dp, vertical = 2.dp)
            .offset { IntOffset(geser.roundToInt(), 0) }
            // Tekan lama TIDAK harus tepat di gelembung: seluruh pita
            // mendatar sejajar gelembung menerima tekan lama juga.
            .pointerInput(p.id, modePilih) {
                detectTapGestures(onLongPress = { onPilih() })
            }
            .pointerInput(p.id, modePilih) {
                if (modePilih) return@pointerInput
                detectHorizontalDragGestures(
                    onDragEnd = {
                        if (geser > 60.dp.toPx()) onBalasCepat()
                        geser = 0f
                        sudahGetar = false
                    },
                    onDragCancel = {
                        geser = 0f
                        sudahGetar = false
                    },
                ) { _, d ->
                    geser = (geser + d).coerceIn(0f, 96.dp.toPx())
                    val lewat = geser > 60.dp.toPx()
                    if (lewat && !sudahGetar) {
                        haptik.performHapticFeedback(HapticFeedbackType.LongPress)
                    }
                    sudahGetar = lewat
                }
            },
        horizontalArrangement = if (sendiri) Arrangement.End else Arrangement.Start,
        verticalAlignment = Alignment.Top,
    ) {
        // Panah balas muncul dan menguat seiring geseran, seperti
        // WhatsApp. Tanpa ini geseran tidak memberi umpan balik apa
        // pun sampai jari dilepas.
        if (geser > 0f) {
            Icon(
                IkonBalas,
                contentDescription = null,
                tint = W_Langit.copy(alpha = (geser / 220f).coerceIn(0f, 1f)),
                modifier = Modifier
                    .padding(top = 10.dp, start = 6.dp)
                    .size(18.dp),
            )
        }
        if (grup && !sendiri) {
            // Avatar hanya pada pesan pertama satu rentetan, seperti
            // WhatsApp. Pesan lanjutan tetap diberi ruang agar rata.
            if (tampilkanNama) {
                Avatar(
                    nama = p.nama.ifEmpty { nomorRapi(p.pengirim) },
                    jid = p.pengirim,
                    ukuran = 30.dp,
                    foto = foto,
                    onClick = { profilBuka = true },
                )
            } else {
                Spacer(Modifier.width(30.dp))
            }
            Spacer(Modifier.width(6.dp))
        }
        Column(horizontalAlignment = if (sendiri) Alignment.End else Alignment.Start) {
            Surface(
                color = if (tanpaGelembung) Color.Transparent else if (sendiri) g.keluar else warnaMasuk,
                shape = bentuk,
                border = if (tanpaGelembung) null else BorderStroke(
                    if (terpilih) 2.dp else 1.dp,
                    if (terpilih) W_Langit else if (sendiri) Color(0x33FFFFFF) else Color(0x1FFFFFFF),
                ),
                // Bayangan dibuang: WhatsApp menggambar gelembung rata
                // (hanya warna + tepi), dan lapisan bayangan per gelembung
                // adalah beban tersendiri saat menggulir di perangkat
                // kelas bawah.
                shadowElevation = 0.dp,
                modifier = Modifier
                    .widthIn(max = 300.dp)
                    .combinedClickable(
                        onClick = { if (modePilih) onPilih() else onKetuk() },
                        // Tekan lama di GELEMBUNG sendiri juga harus memilih:
                        // tanpa ini, klik gelembung menelan tekan lama dan
                        // pengguna harus menekan pita kosong di sampingnya.
                        onLongClick = onPilih,
                    ),
            ) {
                Column(
                    Modifier
                        .then(
                            // Leher lebar: sebaris kutipan, atau pesan media
                            // (baris nama + nomor harus mentok tepi bingkai,
                            // bukan melebarkan gelembung sampai pita kosong
                            // di samping foto).
                            if (kutipanLebar || tampilMedia) {
                                Modifier.width(IntrinsicSize.Max)
                            } else {
                                Modifier
                            },
                        )
                        .padding(
                        start = when {
                            stiker -> 4.dp
                            // Badan gelembung masuk tanpa ekor digeser
                            // 9 dp (insetEkorDp); padding 3 dp membuat isi
                            // tergambar di luar badan itu sehingga nama,
                            // kutipan, foto, dan keterangannya terpotong.
                            tampilMedia -> if (sendiri) 3.dp else insetEkorDp() + 3.dp
                            else -> 14.dp
                        },
                        end = when {
                            stiker -> 4.dp
                            tampilMedia -> 3.dp
                            else -> 14.dp
                        },
                        top = when {
                            stiker -> 4.dp
                            tampilMedia -> 3.dp
                            else -> 8.dp
                        },
                        bottom = when {
                            stiker -> 4.dp
                            tampilMedia -> 3.dp
                            else -> 8.dp
                        },
                    )
                ) {
        // Video bulat tidak memakai gelembung, jadi nama pengirimnya
        // diberi gelembung kecil sendiri supaya tidak mengambang di
        // atas latar (permintaan pengguna).
        val gelembungNama = if (p.jenis == "ptv") {
            Modifier.clip(RoundedCornerShape(10.dp)).background(warnaMasuk)
                .padding(horizontal = 9.dp, vertical = 3.dp)
        } else {
            Modifier
        }
        if (grup && tampilkanNama && p.nama.isNotEmpty() && !stiker) {
                        val namaTeks: @Composable () -> Unit = {
                            Text(
                                // "~" menandai nama pilihan pemilik akun
                                // (push name), bukan nama kontak — sama
                                // dengan WhatsApp.
                                if (p.nomorPengirim.isEmpty()) p.nama else "~ ${p.nama}",
                                style = MaterialTheme.typography.labelMedium,
                                color = when {
                                    sendiri -> W_LangitTua
                                    grup -> warnaNama(p.pengirim)
                                    else -> W_Langit
                                },
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis,
                            )
                        }
                        val nomorTeks: @Composable () -> Unit = {
                            if (p.nomorPengirim.isNotEmpty()) Text(
                                nomorIndah(p.nomorPengirim),
                                style = MaterialTheme.typography.labelSmall,
                                color = if (sendiri) g.metaKeluar else g.metaMasuk,
                                maxLines = 1,
                            )
                        }
                        // Nomor hanya muncul untuk pengirim yang belum ada
                        // di buku telepon. Pada media baris nama dibuat
                        // selebar bingkai supaya nomornya menempel di tepi
                        // kanan, seperti WhatsApp.
                        if (tampilMedia && p.nomorPengirim.isNotEmpty()) {
                            Row(
                                Modifier.fillMaxWidth().then(gelembungNama),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Box(Modifier.weight(1f)) { namaTeks() }
                                Spacer(Modifier.width(6.dp))
                                nomorTeks()
                            }
                        } else {
                            Row(
                                Modifier.then(gelembungNama),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                namaTeks()
                                Spacer(Modifier.width(6.dp))
                                nomorTeks()
                            }
                        }
                    }

                    if (p.diteruskan) {
                        Text(
                            "↪ Diteruskan",
                            style = MaterialTheme.typography.labelSmall,
                            color = if (sendiri) g.metaKeluar else g.metaMasuk,
                        )
                    }

                    if (p.balasId.isNotEmpty() || p.balasTeks.isNotEmpty()) {
                        Kutipan(
                            nama = when {
                                p.balasPengirim.isEmpty() -> ""
                                p.balasPengirim == saya -> "Anda"
                                else -> namaJid(p.balasPengirim).ifEmpty { nomorRapi(p.balasPengirim) }
                            },
                            teks = p.balasTeks.ifEmpty {
                                when (balasJenis) {
                                    "gambar" -> "Foto"
                                    "video" -> "Video"
                                    "ptv" -> "Video bulat"
                                    "gif" -> "GIF"
                                    "stiker" -> "Stiker"
                                    "audio", "suara" -> "Pesan suara"
                                    "dokumen" -> "Dokumen"
                                    else -> "Pesan"
                                }
                            },
                            sendiri = sendiri,
                            warnaIbar = warnaKutipan,
                            media = balasMedia,
                            mediaJenis = balasJenis,
                            lebarPenuh = kutipanLebar,
                            onKlik = { if (p.balasId.isNotEmpty()) onKetukKutipan(p.balasId) },
                        )
                    }

                    when {
                        // Foto/video/GIF/video bulat: bingkai berisi
                        // medianya sendiri, dengan jam + centang
                        // ditumpuk di pojok bawah kalau tidak ada
                        // keterangan, atau pindah ke baris keterangan
                        // yang lebarnya DIBATASI selebar media.
                        tampilMedia -> {
                            BingkaiMedia(
                                p = p,
                                sendiri = sendiri,
                                warnaTeks = warnaTeks,
                                onBukaPenuh = if (p.sekaliLihat) onBukaSekali else onKetuk,
                                onPilih = onPilih,
                                onKetukSebutan = onKetukSebutan,
                            )
                        }
                        // Stiker: tanpa gelembung; hanya nama + waktu yang
                        // dibungkus pil, supaya nama pengirim tidak
                        // terpotong selebar stiker.
                        stiker -> {
                            val adaNama = grup && tampilkanNama && p.nama.isNotEmpty()
                            Column(
                                horizontalAlignment = if (sendiri) Alignment.End else Alignment.Start,
                            ) {
                                if (adaNama) {
                                    // Kaca PADAT, bukan tembus pandang: nama
                                    // pengirim harus terbaca di atas lanskap,
                                    // sedangkan stiker sendiri tetap tanpa
                                    // gelembung.
                                    Surface(
                                        color = W_PadatNaik,
                                        shape = RoundedCornerShape(12.dp),
                                        border = BorderStroke(1.dp, W_KacaTepi),
                                        modifier = Modifier.padding(bottom = 3.dp),
                                    ) {
                                        Text(
                                            p.nama,
                                            style = MaterialTheme.typography.labelMedium,
                                            color = if (grup) warnaNama(p.pengirim) else W_Langit,
                                            maxLines = 2,
                                            overflow = TextOverflow.Ellipsis,
                                            modifier = Modifier.widthIn(max = 260.dp)
                                                .padding(horizontal = 10.dp, vertical = 5.dp),
                                        )
                                    }
                                }
                                IsiPesan(
                                    p, sendiri, saya, onBukaSekali, onPilihPoll, onKetuk, onPilih,
                                    onKetukSebutan = onKetukSebutan,
                                    onUnduhMedia = onUnduhMedia,
                                    sedangUnduh = sedangUnduh,
                                )
                                // Jam + centang di pil kecil SENDIRI, rata
                                // kanan bawah — tidak lagi menempel di pil
                                // nama.
                                Surface(
                                    color = W_PadatNaik,
                                    shape = RoundedCornerShape(12.dp),
                                    border = BorderStroke(1.dp, W_KacaTepi),
                                    modifier = Modifier
                                        .align(Alignment.End)
                                        .padding(top = 3.dp),
                                ) {
                                    Box(Modifier.padding(horizontal = 8.dp, vertical = 4.dp)) {
                                        BarisMeta(p, sendiri)
                                    }
                                }
                            }
                        }
                        // Sisanya (teks, dokumen, audio, ...): jam + centang
                        // sebaris di kanan isi supaya gelembung tidak meninggi.
                        else -> {
                            // Saat ada kutipan, lebar gelembung ditentukan
                            // isi terlebarnya, jadi kolom teks diISI penuh
                            // sisa baris: jam + centang terdorong ke pojok
                            // kanan bawah, bukan berhenti di ujung teks
                            // pendek. Tanpa kutipan, kolom teks dibiarkan
                            // rapat ke isinya — kalau tidak, tiap gelembung
                            // melebar sampai batas 300 dp.
                            Row(
                                modifier = if (kutipanLebar) Modifier.fillMaxWidth() else Modifier,
                                verticalAlignment = Alignment.Bottom,
                            ) {
                                Column(Modifier.weight(1f, fill = kutipanLebar)) {
                                    IsiPesan(
                                        p, sendiri, saya, onBukaSekali, onPilihPoll, onKetuk, onPilih,
                                        onKetukSebutan = onKetukSebutan,
                                        onUnduhMedia = onUnduhMedia,
                                        sedangUnduh = sedangUnduh,
                                    )
                                }
                                Spacer(Modifier.width(8.dp))
                                BarisMeta(p, sendiri)
                            }
                        }
                    }
                }
            }

            // Reaksi menempel di bawah gelembung, seperti di WhatsApp.
            if (p.reaksi.isNotEmpty()) {
                Row(
                    modifier = Modifier.padding(top = 2.dp),
                    horizontalArrangement = Arrangement.spacedBy(3.dp),
                ) {
                    p.reaksi.groupBy { it.emoji }.forEach { (emoji, daftar) ->
                        Surface(
                            color = W_KacaNaik,
                            shape = CircleShape,
                            border = BorderStroke(1.dp, W_KacaTepi),
                        ) {
                            Text(
                                if (daftar.size > 1) "$emoji ${daftar.size}" else emoji,
                                style = MaterialTheme.typography.labelSmall,
                                color = W_Teks,
                                modifier = Modifier.padding(horizontal = 7.dp, vertical = 2.dp),
                            )
                        }
                    }
                }
            }

            // Kartu profil pengirim grup: bentuknya sama dengan yang
            // muncul saat avatar di daftar chat ditekan (foto besar,
            // nomor, tombol Pesan/Telepon), jadi orangnya bisa langsung
            // di-chat dari percakapan.
            if (profilBuka) {
                KartuProfil(
                    nama = p.nama.ifEmpty { nomorRapi(p.pengirim) },
                    jid = p.pengirim,
                    foto = foto,
                    tentang = "",
                    // Nomor hanya ditampilkan bila memang diketahui;
                    // JID @lid tidak diubah jadi angka palsu.
                    nomor = if (p.nomorPengirim.isNotEmpty()) {
                        nomorIndah(p.nomorPengirim)
                    } else if (p.pengirim.endsWith("@s.whatsapp.net")) {
                        nomorIndah(p.pengirim)
                    } else {
                        ""
                    },
                    onTutup = { profilBuka = false },
                    onPesan = {
                        profilBuka = false
                        onBukaChat(p.pengirim, p.nama.ifEmpty { nomorRapi(p.pengirim) })
                    },
                )
            }
        }
    }
}

/**
 * Kartu kecil untuk media yang berkasnya belum diunduh.
 *
 * Media dari riwayat hanya dicatat keterangannya, jadi berkasnya
 * baru diambil saat pengguna memintanya. Dulu tempat ini hanya
 * berisi tulisan "belum terunduh" tanpa aksi apa pun — pengguna
 * tidak punya jalan keluar.
 *
 * Tombolnya juga dipakai untuk foto dan video, karena keduanya
 * punya masalah yang sama: tanpa berkas, gelembungnya kosong.
 */
@Composable
private fun TombolUnduhMedia(
    sendiri: Boolean,
    warnaTeks: Color,
    jenis: String,
    ukuran: Long,
    sedang: Boolean,
    onUnduh: () -> Unit,
) {
    val g = LocalGelembung.current
    Row(
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .clip(RoundedCornerShape(9.dp))
            .background(if (sendiri) Color(0x1A000000) else Color(0x1AFFFFFF))
            .clickable(enabled = !sedang) { onUnduh() }
            .padding(horizontal = 10.dp, vertical = 8.dp),
    ) {
        if (sedang) {
            CircularProgressIndicator(
                modifier = Modifier.size(16.dp),
                strokeWidth = 2.dp,
                color = if (sendiri) g.metaKeluar else W_Langit,
            )
        } else {
            Icon(
                // `material-icons-core` tidak memuat ikon Download;
                // panah bawah sudah cukup jelas sebagai lambang
                // "ambil berkas" dan tidak menambah dependensi.
                Icons.Filled.KeyboardArrowDown,
                contentDescription = null,
                modifier = Modifier.size(17.dp),
                tint = if (sendiri) g.metaKeluar else W_Langit,
            )
        }
        Spacer(Modifier.width(7.dp))
        Column {
            Text(
                if (sedang) "Mengunduh…" else "Unduh $jenis",
                style = MaterialTheme.typography.bodySmall,
                color = warnaTeks,
            )
            val ket = buildString {
                append("Berkas belum tersimpan")
                if (ukuran > 0) append(" • ${ukuranRapi(ukuran)}")
            }
            Text(
                ket,
                style = MaterialTheme.typography.labelSmall,
                color = if (sendiri) g.metaKeluar else g.metaMasuk,
            )
        }
    }
}

/**
 * Penanda di dalam gelembung untuk foto/video yang berkasnya belum ada.
 *
 * Tidak punya tombol sendiri: seluruh gelembung sudah bisa diketuk
 * (lihat `onKetuk` → `penuh`), dan penampil layar penuh yang menawarkan
 * unduh. Baris ini hanya memberi tahu apa yang harus dilakukan, supaya
 * tidak ada tombol kecil yang harus dicari.
 */
@Composable
private fun BarisBelumUnduh(jenis: String, sedang: Boolean, warnaTeks: Color) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        if (sedang) {
            CircularProgressIndicator(
                modifier = Modifier.size(17.dp),
                strokeWidth = 2.dp,
                color = warnaTeks,
            )
        } else {
            Icon(
                Icons.Filled.KeyboardArrowDown,
                contentDescription = null,
                modifier = Modifier.size(17.dp),
                tint = warnaTeks,
            )
        }
        Spacer(Modifier.width(7.dp))
        Text(
            if (sedang) "Mengunduh…" else "Ketuk untuk unduh ${labelJenis(jenis).lowercase()}",
            style = MaterialTheme.typography.bodySmall,
            color = warnaTeks,
        )
    }
}

/**
 * Lebar maksimum kotak kutipan di dalam gelembung (dp).
 *
 * Kutipan yang panjang tidak boleh mendorong lebar gelembung sampai
 * mentok: kalau ia selebar gelembung, jawaban pendek di bawahnya
 * berhenti di tengah dan jam + centang tidak sampai ke tepi kanan.
 * Dengan batas ini, kolom isi tetap melebar (lihat cabang teks
 * [Gelembung]) sehingga meta selalu di pojok kanan bawah.
 */
internal fun batasKutipanDp(): Dp = 240.dp

@Composable
private fun Kutipan(
    nama: String,
    teks: String,
    sendiri: Boolean,
    warnaIbar: Color,
    media: String,
    // Jenis media yang dikutip ("gambar"/"video"/"ptv"/"stiker"/"gif").
    // Video & video bulat dipratinjau lewat bingkai pertamanya, bukan
    // dibiarkan jatuh ke tulisan "Video bulat" saja.
    mediaJenis: String = "",
    onKlik: () -> Unit,
    // true: kutipan dilebarkan selebar gelembung. false: mengikuti
    // isi (media/stiker/poll).
    lebarPenuh: Boolean = false,
) {
    val g = LocalGelembung.current
    Surface(
        color = if (sendiri) Color(0x14000000) else Color(0x1AFFFFFF),
        shape = RoundedCornerShape(7.dp),
        modifier = Modifier
            .padding(bottom = 5.dp)
            .widthIn(max = batasKutipanDp())
            .then(if (lebarPenuh) Modifier.fillMaxWidth() else Modifier)
            .combinedClickable(onClick = onKlik),
    ) {
        Row(
            modifier = Modifier.height(IntrinsicSize.Min),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            // Batang warna pengirim yang dikutip, setinggi kutipan.
            Box(Modifier.width(3.dp).fillMaxHeight().background(warnaIbar))
            Row(
                modifier = Modifier.padding(horizontal = 8.dp, vertical = 5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                if (media.isNotEmpty()) {
                    if (mediaJenis == "video" || mediaJenis == "ptv" || mediaJenis == "gif") {
                        val poster by produceState<ImageBitmap?>(null, media) {
                            value = withContext(konteksGambar) { posterVideo(media) }
                        }
                        poster?.let {
                            Image(
                                bitmap = it,
                                contentDescription = null,
                                contentScale = ContentScale.Crop,
                                modifier = Modifier
                                    .size(36.dp)
                                    .clip(if (mediaJenis == "ptv") CircleShape else RoundedCornerShape(6.dp)),
                            )
                        }
                    } else {
                        GambarMedia(media, maksLebar = 36.dp, maksTinggi = 36.dp)
                    }
                    Spacer(Modifier.width(7.dp))
                }
                Column {
                    if (nama.isNotEmpty()) {
                        Text(
                            nama,
                            style = MaterialTheme.typography.labelSmall,
                            color = warnaIbar,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                    Text(
                        formatWhatsApp(teks),
                        style = MaterialTheme.typography.bodySmall,
                        color = if (sendiri) g.metaKeluar else g.metaMasuk,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
        }
    }
}

@Composable
private fun IsiPesan(
    p: Pesan,
    sendiri: Boolean,
    saya: String,
    onBukaSekali: () -> Unit,
    onPilihPoll: (List<Int>) -> Unit,
    onBukaPenuh: () -> Unit,
    onPilih: () -> Unit,
    onKetukSebutan: (Sebutan) -> Unit,
    // Foto berisi keterangan: keterangannya digambar oleh pemanggil
    // (di bawah gambar, di dalam gelembung yang sama), supaya lebar
    // gelembung tetap ditentukan gambarnya. Tanpa ini, teks akan
    // tampil dua kali.
    sembunyikanTeks: Boolean = false,
    // Pemanggil yang menaruh IsiPesan di dalam Box (foto) memakai ini
    // untuk mematikan penanda "ditarik pengirim" di sini. Tanpa itu,
    // penanda menjadi ANAK KEDUA dari Box dan menumpuk di atas
    // gambar — teksnya meluber keluar gelembung karena Box hanya
    // selebar gambarnya. Pemanggil yang menggambar penandanya
    // sendiri di posisi yang benar.
    tanpaPenanda: Boolean = false,
    // Media yang berkasnya belum ada (mis. stiker dari riwayat):
    // pemanggil memberi jalan mengunduhnya. Tanpa ini pengguna
    // hanya melihat tulisan "belum terunduh" tanpa bisa berbuat
    // apa-apa.
    onUnduhMedia: () -> Unit = {},
    sedangUnduh: Boolean = false,
) {
    val g = LocalGelembung.current
    val warnaTeks = if (sendiri) g.onKeluar else g.onMasuk
    val warnaSebutan = if (sendiri) WARNA_SEBUTAN_KELUAR else WARNA_SEBUTAN_MASUK
    // Satu pemeriksaan berkas per gelembung, bukan setiap kali
    // digambar ulang: stat disk di thread UI ikut membuat gulir
    // tersendat saat puluhan media lewat sekaligus.
    val adaBerkas = remember(p.id, p.mediaBerkas) {
        p.mediaBerkas.isNotEmpty() && File(p.mediaBerkas).exists()
    }
    // Dihitung sekali per isi, bukan setiap gelembung digambar ulang.
    val teksTampil = teksWhatsApp(p.id, p.teks, p.sebutan, onKetukSebutan, warnaSebutan)

    // Sekali lihat: isinya TIDAK pernah dirender di sini. Isi hanya
    // keluar lewat overlay "buka", sekali saja. Tombol buka muncul
    // selama isinya benar-benar ada; kalau WhatsApp tidak mengirim
    // isinya, yang tampil hanya penjelasannya.
    //
    // Penandanya dibedakan tiga rupa supaya tidak tertukar:
    //   - sekali lihat saja
    //   - ditarik untuk semua orang saja
    //   - keduanya
    if (p.sekaliLihat) {
        // Tampil seperti media biasa — lencana sekali lihat di pojok,
        // isinya terlihat langsung. Ketukan membuka penampil sekali lihat.
        // Tidak ada lagi tulisan penanda seperti "Pesan sekali lihat —
        // sudah dibuka" maupun "[sekali lihat — sudah dibuka]".
        val media = p.jenis == "gambar" || p.jenis == "video" ||
            p.jenis == "ptv" || p.jenis == "gif"
        if (p.sekaliIsi && media) {
            // Foto/video sekali lihat: gelembung media sungguhan
            // (BingkaiMedia sudah memasang lencana "1x" sendiri).
            BingkaiMedia(
                p = p,
                sendiri = sendiri,
                warnaTeks = warnaTeks,
                onBukaPenuh = onBukaSekali,
                onPilih = onPilih,
                onKetukSebutan = onKetukSebutan,
            )
        } else if (p.sekaliIsi) {
            // Audio/dokumen sekali lihat: hanya ikon, tanpa teks panjang.
            Row(verticalAlignment = Alignment.CenterVertically) {
                LencanaSekali()
                Spacer(Modifier.width(8.dp))
                IconButton(onClick = onBukaSekali) {
                    Icon(
                        Icons.Filled.PlayArrow,
                        contentDescription = "Buka",
                        tint = warnaTeks,
                    )
                }
            }
        } else {
            Row(verticalAlignment = Alignment.CenterVertically) {
                LencanaSekali()
                Spacer(Modifier.width(8.dp))
                Icon(
                    IkonSekali,
                    contentDescription = "Isi tidak tersedia",
                    tint = warnaTeks.copy(alpha = 0.7f),
                    modifier = Modifier.size(20.dp),
                )
            }
        }
        return
    }
    // Yang benar-benar hilang hanya pesan tanpa berkas tersisa. Pesan
    // yang ditahan (ditarik orang lain) turun ke bawah: isinya masih
    // ada di `cadangan_*`. Foto/video yang kita hapus sendiri pun tetap
    // digambar selama berkas lokalnya ada, supaya tetap bisa dibuka
    // layar penuh.
    if (p.dihapus && !p.ditahan && !adaBerkas) {
        PenandaKhusus("", Icons.Filled.Delete, warnaTeks)
        return
    }

    // Polling: pertanyaan + pilihan yang bisa diketuk.
    p.poll?.let { poll ->
        KartuPoll(poll, sendiri, saya, onPilihPoll)
        return
    }

    when {
        // Berkas yang namanya tercatat tapi hilang dari disk (mis.
        // setelah pulihkan cadangan) diperlakukan sama dengan "belum
        // terunduh": tombol unduh muncul, bukan gambar kosong.
        p.mediaBerkas.isNotEmpty() && adaBerkas && p.jenis == "gambar" -> {
            GambarMedia(p.mediaBerkas, onKlik = onBukaPenuh)
            if (p.teks.isNotEmpty() && !sembunyikanTeks) {
                Spacer(Modifier.height(4.dp))
                Text(teksTampil, style = MaterialTheme.typography.bodyMedium, color = warnaTeks)
            }
        }

        // Foto yang berkasnya belum ada. Bukan tombol kecil terpisah
        // lagi: seluruh gelembung diketuk membuka layar penuh, yang lalu
        // menawarkan unduh — jadi tidak ada tombol yang harus dicari.
        p.jenis == "gambar" -> {
            BarisBelumUnduh(p.jenis, sedangUnduh, warnaTeks)
        }

        p.jenis == "stiker" -> {
            // Stiker: kecil dan tanpa gelembung, seperti WhatsApp.
            if (adaBerkas) {
                Box {
                    StikerMedia(p.mediaBerkas, maksLebar = 150.dp, maksTinggi = 150.dp)
                    // Stiker bersuara: WhatsApp menaruh tombol
                    // speaker kecil di pojok kanan bawah. Suara
                    // TIDAK berbunyi sendiri — pengguna yang
                    // menekan, lalu diputar tiga kali seperti di WA.
                    if (p.audioMime.isNotEmpty()) {
                        TombolSuaraStiker(
                            jid = p.chatJid,
                            id = p.id,
                            jalurAwal = p.audioStiker,
                            modifier = Modifier.align(Alignment.BottomEnd),
                        )
                    }
                }
            } else {
                // Berkasnya belum ada. Dulu hanya ada tulisan
                // "Stiker belum terunduh" tanpa jalan keluar —
                // padahal kunci unduhannya tidak pernah tersimpan,
                // jadi berkasnya memang tidak akan pernah muncul
                // sendiri. Sekarang ada tombol yang benar-benar
                // mengunduh berkasnya.
                TombolUnduhMedia(
                    sendiri = sendiri,
                    warnaTeks = warnaTeks,
                    jenis = "Stiker",
                    ukuran = p.mediaUkuran,
                    sedang = sedangUnduh,
                    onUnduh = onUnduhMedia,
                )
            }
        }

        p.jenis == "dokumen" -> KartuDokumen(p, sendiri)

        p.jenis == "audio" || p.jenis == "suara" -> PesanSuara(p, warnaTeks, onPilih)

        p.jenis == "video" || p.jenis == "ptv" || p.jenis == "gif" -> {
            // Bingkai digambar pemanggil saat berkasnya ada; sampai di
            // sini berarti belum terunduh. Ketuk gelembung = buka layar
            // penuh, yang lalu menawarkan unduh.
            BarisBelumUnduh(p.jenis, sedangUnduh, warnaTeks)
        }

        p.jenis == "lokasi" -> {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Filled.Info, contentDescription = null, modifier = Modifier.size(17.dp), tint = warnaTeks)
                Spacer(Modifier.width(6.dp))
                Text(
                    p.teks.ifEmpty { "Lokasi ${formatKoordinat(p.lintang, p.bujur)}" },
                    style = MaterialTheme.typography.bodyMedium,
                    color = warnaTeks,
                )
            }
        }

        p.jenis == "kontak" -> {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Filled.Person, contentDescription = null, modifier = Modifier.size(17.dp), tint = warnaTeks)
                Spacer(Modifier.width(6.dp))
                Text(
                    "Kontak: ${p.teks}",
                    style = MaterialTheme.typography.bodyMedium,
                    color = warnaTeks,
                )
            }
        }

        p.jenis == "tak-terbaca" -> {
            // Isinya belum bisa dibuka (kunci sesi grup belum
            // sampai). Jangan tampilkan gelembung kosong: jelaskan
            // apa yang terjadi supaya percakapan tetap jujur.
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(
                    Icons.Filled.Lock,
                    contentDescription = null,
                    modifier = Modifier.size(15.dp),
                    tint = if (sendiri) g.metaKeluar else g.metaMasuk,
                )
                Spacer(Modifier.width(6.dp))
                Text(
                    "Pesan ini belum bisa dibaca di perangkat ini",
                    style = MaterialTheme.typography.bodyMedium,
                    color = warnaTeks,
                    fontStyle = FontStyle.Italic,
                )
            }
        }

        else -> {
            // Kalau isi pesan hanya tautan dan pratinjaunya sudah
            // membawa URL yang sama, teks mentahnya tidak diulang:
            // kartu di bawah sudah mewakilinya (seperti WhatsApp).
            val pv = p.pratinjau
            val hanyaTautan = pv != null && pv.url.isNotEmpty() &&
                p.teks.trim() == pv.url &&
                (pv.judul.isNotEmpty() || pv.deskripsi.isNotEmpty())
            if (!hanyaTautan) {
                Text(
                    teksWhatsApp(p.id, p.teks, p.sebutan, onKetukSebutan, warnaSebutan),
                    style = MaterialTheme.typography.bodyMedium,
                    color = warnaTeks,
                    fontStyle = if (p.ditahan || p.dihapus) FontStyle.Italic else FontStyle.Normal,
                )
            }
            if (pv != null && (pv.url.isNotEmpty() || pv.judul.isNotEmpty())) {
                Spacer(Modifier.height(4.dp))
                KartuPratinjau(pv, warnaTeks)
            }
            if (p.editWaktu > 0) {
                Text(
                    "diedit",
                    style = MaterialTheme.typography.labelSmall,
                    color = if (sendiri) g.metaKeluar else g.metaMasuk,
                )
            }
        }
    }

    // Penanda untuk SEMUA jenis pesan yang ditarik pengirim —
    // teks maupun media. Isinya tetap tampil karena tersimpan di
    // cadangan; label ini yang membedakannya dari pesan biasa.
    //
    // Pada jalur foto, pemanggil yang menggambar penanda ini
    // (`tanpaPenanda`), karena di sini ia akan menjadi anak kedua
    // Box gambar dan meluber keluar gelembung.
    if (p.ditahan && !tanpaPenanda) {
        PenandaKhusus(
            "",
            Icons.Filled.Delete,
            warnaTeks,
        )
    }
}

/**
 * Pemutar voice note. Ketuk untuk putar/hentikan, ketuk gelombang untuk
 * melompat ke posisi itu, ketuk "1×" untuk mengganti kecepatan.
 * ponytail: satu MediaPlayer per gelembung; cukup untuk seek dan
 * kecepatan lewat PlaybackParams (API 23+), tanpa ExoPlayer.
 */
@Composable
private fun PesanSuara(p: Pesan, warnaTeks: Color, onPilih: () -> Unit) {
    var pemutar by remember(p.id) { mutableStateOf<MediaPlayer?>(null) }
    var jalan by remember(p.id) { mutableStateOf(false) }
    var pos by remember(p.id) { mutableIntStateOf(0) }
    var total by remember(p.id) { mutableIntStateOf((p.durasi * 1000).toInt()) }
    var laju by remember(p.id) { mutableFloatStateOf(1f) }

    // Hanya SATU voice note boleh berbunyi. Tanpa ini, menekan dua
    // gelembung membuat dua MediaPlayer berbunyi bersamaan.
    LaunchedEffect(SuaraSedang.id) {
        if (SuaraSedang.id != p.id && jalan) {
            runCatching { pemutar?.pause() }
            jalan = false
        }
    }

    DisposableEffect(p.id) {
        onDispose {
            runCatching { pemutar?.release() }
            pemutar = null
            if (SuaraSedang.id == p.id) SuaraSedang.id = null
        }
    }

    LaunchedEffect(jalan) {
        while (jalan) {
            pos = runCatching { pemutar?.currentPosition ?: 0 }.getOrDefault(0)
            delay(200)
        }
    }

    fun putar() {
        val m = pemutar
        if (m == null) {
            if (p.mediaBerkas.isEmpty() || !File(p.mediaBerkas).exists()) return
            val baru = MediaPlayer()
            runCatching {
                baru.setDataSource(p.mediaBerkas)
                baru.prepare()
                if (baru.duration > 0) total = baru.duration
                baru.setOnCompletionListener {
                    jalan = false
                    pos = 0
                    if (SuaraSedang.id == p.id) SuaraSedang.id = null
                    runCatching { baru.release() }
                    pemutar = null
                }
                baru.start()
            }.onFailure { runCatching { baru.release() }; return }
            pemutar = baru
            jalan = true
            SuaraSedang.id = p.id
        } else if (jalan) {
            runCatching { m.pause() }
            jalan = false
            if (SuaraSedang.id == p.id) SuaraSedang.id = null
        } else {
            runCatching { m.start() }
            jalan = true
            SuaraSedang.id = p.id
        }
    }

    val fraksi = if (total > 0) (pos.toFloat() / total).coerceIn(0f, 1f) else 0f
    // Posisi pratinjau selama jari menggeser gelombang; -1 = tidak
    // sedang menggeser. Menggeser lalu melepas langsung melompat ke
    // posisi itu, seperti scrubbing WhatsApp.
    var tarik by remember(p.id) { mutableStateOf(-1f) }
    val fraksiTampil = if (tarik >= 0f) tarik else fraksi
    val detik: Long = if (total > 0) total / 1000L else p.durasi
    val sekarang = if (pos > 0) pos / 1000L else 0L

    fun aturLaju(baru: Float) {
        laju = baru
        runCatching {
            pemutar?.playbackParams = pemutar!!.playbackParams.setSpeed(baru)
        }
    }

    fun lompatKe(f: Float) {
        val m = pemutar ?: return
        val target = (total * f.coerceIn(0f, 1f)).toInt()
        runCatching { m.seekTo(target); pos = target }
    }

    Row(
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier.combinedClickable(onClick = { putar() }, onLongClick = onPilih),
    ) {
        Icon(
            if (jalan) IkonJeda else IkonPutar,
            contentDescription = if (jalan) "Jeda" else "Putar",
            modifier = Modifier.size(18.dp),
            tint = warnaTeks,
        )
        Spacer(Modifier.width(6.dp))
        Column {
            Text(
                (if (sekarang > 0 && jalan) "$sekarang / $detik detik" else
                    "Pesan suara" + if (detik > 0) " • $detik detik" else ""),
                style = MaterialTheme.typography.bodyMedium,
                color = warnaTeks,
            )
            Spacer(Modifier.height(6.dp))
            // Gelombang tenang: bar membulat lembut, bagian yang sudah
            // diputar lebih pekat. Polanya diturunkan dari id pesan
            // supaya stabil dan tidak berubah tiap recompose.
            val amplitudo = remember(p.id) {
                val benih = (p.id.hashCode() and 0x7fffffff) % 360
                List(30) { i ->
                    val s = sin(Math.toRadians((i * 22 + benih).toDouble())) +
                        sin(Math.toRadians((i * 9.0 + benih * 1.7))) * 0.6
                    (0.30 + 0.55 * abs(s)).toFloat().coerceIn(0.18f, 1f)
                }
            }
            Box(
                Modifier
                    .width(156.dp)
                    .height(24.dp)
                    .pointerInput(p.id, total) {
                        detectTapGestures { o -> lompatKe(o.x / size.width.toFloat()) }
                    }
                    .pointerInput(p.id, total) {
                        // Geser jari di gelombang = scrubbing. Dulu hanya
                        // ketukan satu titik yang bisa melompat.
                        detectHorizontalDragGestures(
                            onDragStart = { o ->
                                tarik = (o.x / size.width.toFloat()).coerceIn(0f, 1f)
                            },
                            onDragEnd = {
                                lompatKe(tarik)
                                tarik = -1f
                            },
                            onDragCancel = { tarik = -1f },
                        ) { change, _ ->
                            tarik = (change.position.x / size.width.toFloat()).coerceIn(0f, 1f)
                        }
                    }
                    .drawBehind {
                        val n = amplitudo.size
                        val jarak = size.width / n
                        val lebar = (jarak * 0.5f).coerceAtLeast(1.5f)
                        for (i in 0 until n) {
                            val x = jarak * i + jarak / 2f
                            val h = size.height * amplitudo[i]
                            val warna = if ((i + 1f) / n <= fraksiTampil) warnaTeks
                            else warnaTeks.copy(alpha = 0.30f)
                            drawLine(
                                color = warna,
                                start = Offset(x, (size.height - h) / 2f),
                                end = Offset(x, (size.height + h) / 2f),
                                strokeWidth = lebar,
                                cap = StrokeCap.Round,
                            )
                        }
                    },
            )
            Spacer(Modifier.width(6.dp))
            Text(
                if (laju == 1f) "1×" else "${laju.toInt()}×",
                style = MaterialTheme.typography.labelSmall,
                color = warnaTeks,
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(warnaTeks.copy(alpha = 0.16f))
                    .clickable {
                        aturLaju(
                            when (laju) {
                                1f -> 1.5f
                                1.5f -> 2f
                                else -> 1f
                            },
                        )
                    }
                    .padding(horizontal = 6.dp, vertical = 2.dp),
            )
        }
    }
}

/** Lencana "sekali lihat" (lingkaran + angka 1 + panah), seperti WhatsApp. */
@Composable
private fun LencanaSekali(modifier: Modifier = Modifier) {
    Surface(
        color = Color(0x99000000),
        shape = CircleShape,
        modifier = modifier.size(24.dp),
    ) {
        Icon(
            IkonSekali,
            contentDescription = "Sekali lihat",
            tint = Color.White,
            modifier = Modifier.padding(3.dp),
        )
    }
}

/** Lencana "pesan ditarik pengirim", kembar dengan [LencanaSekali]. */
@Composable
private fun LencanaDitarik() {
    Surface(
        color = Color(0x99000000),
        shape = CircleShape,
        modifier = Modifier.size(24.dp),
    ) {
        Icon(
            Icons.Filled.Delete,
            contentDescription = "Pesan dihapus",
            tint = Color.White,
            modifier = Modifier.padding(4.dp),
        )
    }
}

@Composable
private fun PenandaKhusus(label: String, ikon: ImageVector, warna: Color) {
    // Pesan ditarik/dihapus cukup ditandai ikonnya (kotak sampah),
    // tanpa tulisan — seperti yang diminta.
    if (label.isEmpty()) {
        Icon(
            ikon,
            contentDescription = "Pesan dihapus",
            modifier = Modifier.size(18.dp),
            tint = warna,
        )
        return
    }
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(ikon, contentDescription = null, modifier = Modifier.size(16.dp), tint = warna)
        Spacer(Modifier.width(6.dp))
        Text(
            label,
            style = MaterialTheme.typography.bodyMedium,
            fontWeight = FontWeight.Medium,
            color = warna,
            fontStyle = FontStyle.Italic,
        )
    }
}

/** Kartu polling: pertanyaan, pilihan, dan jumlah suara. */
@Composable
private fun KartuPoll(poll: Poll, sendiri: Boolean, saya: String, onPilih: (List<Int>) -> Unit) {
    val g = LocalGelembung.current
    val warnaTeks = if (sendiri) g.onKeluar else g.onMasuk
    val warnaMeta = if (sendiri) g.metaKeluar else g.metaMasuk
    val suaraSaya = poll.suara.firstOrNull { samaNomor(it.pemilih, saya) }
    val total = poll.suara.size

    Column(Modifier.widthIn(min = 200.dp)) {
        Text(
            poll.nama,
            style = MaterialTheme.typography.bodyMedium,
            fontWeight = FontWeight.SemiBold,
            color = warnaTeks,
        )
        Spacer(Modifier.height(8.dp))

        poll.pilihan.forEachIndexed { i, teks ->
            val jumlah = poll.suara.count { it.pilihan.contains(i) }
            val dipilih = suaraSaya?.pilihan?.contains(i) == true
            val bagian = if (total == 0) 0f else jumlah.toFloat() / total

            Surface(
                onClick = {
                    if (suaraSaya == null) {
                        onPilih(listOf(i))
                    } else {
                        // Ketuk lagi untuk mencabut suara.
                        onPilih(if (dipilih) emptyList() else listOf(i))
                    }
                },
                color = if (dipilih) W_Langit.copy(alpha = 0.35f) else Color(0x1AFFFFFF),
                shape = RoundedCornerShape(10.dp),
                border = BorderStroke(1.dp, if (dipilih) W_Langit else W_KacaTepi),
                modifier = Modifier.fillMaxWidth().padding(vertical = 2.dp),
            ) {
                Column(Modifier.padding(horizontal = 10.dp, vertical = 7.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(
                            teks,
                            style = MaterialTheme.typography.bodySmall,
                            color = warnaTeks,
                            modifier = Modifier.weight(1f),
                        )
                        Text(
                            "$jumlah",
                            style = MaterialTheme.typography.labelSmall,
                            color = warnaMeta,
                        )
                    }
                    if (total > 0) {
                        Spacer(Modifier.height(4.dp))
                        Box(
                            Modifier
                                .fillMaxWidth()
                                .height(3.dp)
                                .clip(CircleShape)
                                .background(Color(0x22FFFFFF)),
                        ) {
                            Box(
                                Modifier
                                    .fillMaxWidth(bagian)
                                    .height(3.dp)
                                    .clip(CircleShape)
                                    .background(W_Langit),
                            )
                        }
                    }
                }
            }
        }

        Spacer(Modifier.height(6.dp))
        Text(
            "$total suara" + if (poll.bisaBanyak) " • boleh lebih dari satu" else "",
            style = MaterialTheme.typography.labelSmall,
            color = warnaMeta,
        )
    }
}

/** Membandingkan dua JID tanpa akhiran perangkat/server. */
private fun samaNomor(a: String, b: String): Boolean {
    if (a.isEmpty() || b.isEmpty()) return false
    fun inti(s: String) = s.substringBefore('@').substringBefore(':').substringBefore('.')
    return inti(a) == inti(b)
}

@Composable
private fun KartuDokumen(p: Pesan, sendiri: Boolean) {
    val g = LocalGelembung.current
    val ext = p.mediaNama.substringAfterLast('.', "").uppercase()
    val pdf = ext == "PDF"
    val warnaTeks = if (sendiri) g.onKeluar else g.onMasuk

    Row(
        modifier = Modifier.widthIn(min = 190.dp).padding(vertical = 2.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier
                .size(42.dp)
                .clip(RoundedCornerShape(11.dp))
                .background(if (pdf) Color(0xFFE2574C) else W_Badge),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                ext.ifEmpty { "DOC" }.take(3),
                style = MaterialTheme.typography.labelMedium,
                fontWeight = FontWeight.Bold,
                color = Color.White,
            )
        }
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Text(
                p.mediaNama.ifEmpty { "Dokumen" },
                style = MaterialTheme.typography.bodyMedium,
                fontWeight = FontWeight.Medium,
                color = warnaTeks,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                listOfNotNull(ukuranRapi(p.mediaUkuran).ifEmpty { null }, ext.ifEmpty { "DOKUMEN" })
                    .joinToString(" • "),
                style = MaterialTheme.typography.labelSmall,
                color = if (sendiri) g.metaKeluar else g.metaMasuk,
            )
        }
    }
}

/**
 * Kartu pratinjau tautan di dalam gelembung teks. Isinya metadata
 * yang dikirim WhatsApp bersama pesannya — tidak ada halaman web
 * yang diambil dari HP ini. Ketuk untuk membuka tautannya di
 * peramban.
 */
@Composable
private fun KartuPratinjau(pv: Pratinjau, warnaTeks: Color) {
    val ctx = LocalContext.current
    Column(
        Modifier
            .widthIn(max = 280.dp)
            .clip(RoundedCornerShape(8.dp))
            .background(Color.White.copy(alpha = 0.10f))
            .then(
                if (pv.url.isNotEmpty()) {
                    Modifier.clickable {
                        runCatching {
                            ctx.startActivity(
                                android.content.Intent(
                                    android.content.Intent.ACTION_VIEW,
                                    android.net.Uri.parse(pv.url),
                                ),
                            )
                        }
                    }
                } else {
                    Modifier
                }
            )
            .padding(8.dp),
    ) {
        if (pv.judul.isNotEmpty()) {
            Text(
                pv.judul,
                style = MaterialTheme.typography.labelLarge,
                color = warnaTeks,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (pv.deskripsi.isNotEmpty()) {
            Text(
                pv.deskripsi,
                style = MaterialTheme.typography.bodySmall,
                color = warnaTeks.copy(alpha = 0.75f),
                maxLines = 3,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (pv.url.isNotEmpty()) {
            Spacer(Modifier.height(3.dp))
            Text(
                pv.url,
                style = MaterialTheme.typography.labelSmall,
                color = W_Langit,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

@Composable
private fun BarisMeta(p: Pesan, sendiri: Boolean, warnaPaksa: Color? = null) {
    val g = LocalGelembung.current
    val warna = warnaPaksa ?: if (sendiri) g.metaKeluar else g.metaMasuk
    Row(verticalAlignment = Alignment.CenterVertically) {
        if (p.bintang) {
            Icon(Icons.Filled.Star, contentDescription = "Dibintangi", modifier = Modifier.size(13.dp), tint = warna)
            Spacer(Modifier.width(4.dp))
        }
        Text(formatJam(p.waktu), style = MaterialTheme.typography.labelSmall, color = warna)
        if (sendiri) {
            Spacer(Modifier.width(5.dp))
            // Centang seperti WhatsApp: 0 jam menunggu, 1 centang
            // terkirim, 2 centang diterima, 2 centang biru dibaca.
            Text(
                when {
                    p.status >= 2 -> "✓✓"
                    p.status == 1 -> "✓"
                    else -> "🕘"
                },
                style = MaterialTheme.typography.labelSmall.copy(fontWeight = FontWeight.SemiBold),
                color = warnaPaksa ?: if (p.status >= 3) W_Langit else g.centang,
            )
        }
    }
}

// ponytail: cache LRU di memori supaya menggulir daftar tidak
// mendekode ulang berkas yang sama. Naik ke Coil/Glide kalau nanti
// butuh cache di disk atau dekode bertingkat.
private val cacheGambar = object : LruCache<String, ImageBitmap>(32 * 1024 * 1024) {
    override fun sizeOf(key: String, value: ImageBitmap) = value.width * value.height * 4
}

// Dekode media dibatasi tiga pekerja sekaligus. Dispatchers.IO punya
// 64 thread: saat daftar pesan digulir cepat, puluhan dekode berjalan
// bersamaan, CPU jenuh dan thread UI ikut tersendat.
@OptIn(ExperimentalCoroutinesApi::class)
private val konteksGambar = Dispatchers.IO.limitedParallelism(3)

/** Dekode berkas dengan pengecilan lalu simpan di cache. `maksSisi` = sisi terpanjang (px). */
internal fun muatGambar(berkas: String, maksSisi: Int = 1080): ImageBitmap? {
    if (berkas.isEmpty()) return null
    val kunci = "$berkas@$maksSisi"
    cacheGambar.get(kunci)?.let { return it }
    val tepi = BitmapFactory.Options().apply { inJustDecodeBounds = true }
    BitmapFactory.decodeFile(berkas, tepi)
    var skala = 1
    // Syaratnya "hasil BAGI masih lebih besar dari batas", bukan
    // "hasil bagi DUA kali lipat masih lebih besar". Versi lama
    // berhenti satu langkah terlalu awal: foto 4000×3000 dengan
    // batas 2048 tetap didekode penuh (48 MB) lalu memenuhi seluruh
    // cache 32 MB dan berisiko OOM.
    while (tepi.outWidth / skala > maksSisi || tepi.outHeight / skala > maksSisi) skala *= 2
    val bmp = runCatching {
        BitmapFactory.decodeFile(berkas, BitmapFactory.Options().apply { inSampleSize = skala })
    }.getOrNull() ?: return null
    // `inSampleSize` hanya pangkat dua, jadi hasilnya masih bisa
    // sampai dua kali batas (4096×3072 = 50 MB untuk layar penuh).
    // Bitmap sebesar itu melebihi seluruh cache 32 MB: semua
    // thumbnail terbuang dan dekode berikutnya bisa OOM. Kecilkan
    // tepat ke batas, lalu buang yang besar.
    val sisi = maxOf(bmp.width, bmp.height)
    val pas = if (sisi > maksSisi) {
        Bitmap.createScaledBitmap(bmp, bmp.width * maksSisi / sisi, bmp.height * maksSisi / sisi, true)
            .also { if (it !== bmp) bmp.recycle() }
    } else {
        bmp
    }
    return pas.asImageBitmap().also { cacheGambar.put(kunci, it) }
}

@Composable
private fun TombolSuaraStiker(
    jid: String,
    id: String,
    jalurAwal: String,
    modifier: Modifier = Modifier,
) {
    val lingkup = rememberCoroutineScope()
    var sedang by remember(id) { mutableStateOf(false) }
    var memuat by remember(id) { mutableStateOf(false) }
    var pemutar by remember(id) { mutableStateOf<MediaPlayer?>(null) }

    // Pemutar harus dilepas saat gelembung keluar dari komposisi
    // (chat ditutup, digulir jauh). Tanpa ini MediaPlayer terus
    // memegang berkas dan bisa memutar suara setelah stikernya
    // tidak terlihat.
    DisposableEffect(id) {
        onDispose {
            runCatching { pemutar?.stop() }
            runCatching { pemutar?.release() }
            pemutar = null
        }
    }

    fun hentikan() {
        runCatching { pemutar?.stop() }
        runCatching { pemutar?.release() }
        pemutar = null
        sedang = false
    }

    fun putar(jalur: String) {
        val mp = MediaPlayer()
        runCatching {
            mp.setDataSource(jalur)
            mp.prepare()
        }.onFailure {
            mp.release()
            sedang = false
            return
        }
        // WhatsApp memutar suara stiker tiga kali lalu berhenti.
        var sisa = 3
        mp.setOnCompletionListener {
            sisa--
            if (sisa > 0) {
                runCatching { mp.start() }.onFailure { hentikan() }
            } else {
                hentikan()
            }
        }
        pemutar = mp
        sedang = true
        runCatching { mp.start() }.onFailure { hentikan() }
    }

    Box(
        modifier = modifier
            .padding(4.dp)
            .size(30.dp)
            .clip(CircleShape)
            .background(Color(0xB3000000))
            .clickable {
                if (sedang) {
                    hentikan()
                } else if (!memuat) {
                    val siap = jalurAwal.isNotEmpty() && File(jalurAwal).exists()
                    if (siap) {
                        putar(jalurAwal)
                    } else {
                        memuat = true
                        lingkup.launch {
                            val jalur = Whatspett.unduhSuaraStiker(jid, id)
                            memuat = false
                            if (jalur.isNotEmpty() && File(jalur).exists()) putar(jalur)
                        }
                    }
                }
            },
        contentAlignment = Alignment.Center,
    ) {
        when {
            memuat -> CircularProgressIndicator(
                modifier = Modifier.size(16.dp),
                color = Color.White,
                strokeWidth = 2.dp,
            )
            sedang -> Icon(
                Icons.Filled.Close,
                contentDescription = "Hentikan suara stiker",
                tint = Color.White,
                modifier = Modifier.size(16.dp),
            )
            else -> Icon(
                Icons.Filled.PlayArrow,
                contentDescription = "Putar suara stiker",
                tint = Color.White,
                modifier = Modifier.size(18.dp),
            )
        }
    }
}

/**
 * Cek murah: apakah berkasnya WebP beranimasi? Hanya membaca 30 byte
 * pertama dari header RIFF/WEBP/VP8X (flag ANIM ada di bit 0x02 pada
 * byte ke-20). Dibungkus runCatching supaya berkas rusak atau hilang
 * jatuh ke jalur gambar statis, bukan melempar.
 */
private fun webpBeranimasi(berkas: String): Boolean = runCatching {
    val kepala = ByteArray(30)
    java.io.FileInputStream(berkas).use { masukan ->
        var terisi = 0
        while (terisi < kepala.size) {
            val n = masukan.read(kepala, terisi, kepala.size - terisi)
            if (n <= 0) break
            terisi += n
        }
        if (terisi < 21) return@runCatching false
    }
    fun teks(dari: Int, panjang: Int) =
        String(kepala, dari, panjang, Charsets.US_ASCII)
    teks(0, 4) == "RIFF" && teks(8, 4) == "WEBP" && teks(12, 4) == "VP8X" &&
        (kepala[20].toInt() and 0x02) != 0
}.getOrDefault(false)

@Composable
private fun StikerMedia(berkas: String, maksLebar: Dp, maksTinggi: Dp) {
    // Stiker animasi WhatsApp berupa WebM (video) atau WebP
    // beranimasi. BitmapFactory — yang dipakai GambarMedia — hanya
    // mengambil frame pertama, jadi stiker bergerak tampil diam.
    // Di sini keduanya diputar seperti di WhatsApp: berulang, tanpa
    // suara (kecuali stiker bersuara yang punya tombol sendiri).
    val video = berkas.endsWith(".webm", ignoreCase = true) ||
        berkas.endsWith(".mp4", ignoreCase = true)
    if (video) {
        Box(
            Modifier
                .widthIn(max = maksLebar)
                .heightIn(max = maksTinggi)
                .aspectRatio(1f),
        ) {
            VideoBisu(berkas, Modifier.fillMaxSize())
        }
        return
    }

    // Jalur ImageDecoder + AndroidView mahal (dekode penuh + satu View
    // asli per stiker), jadi hanya dipakai bila berkasnya memang WebP
    // beranimasi. Stiker diam kembali ke GambarMedia yang ber-cache.
    // Pemeriksaannya diingat per berkas: membaca header dari disk di
    // setiap recompose membuat daftar stiker panjang tersendat.
    val animasi = remember(berkas) { webpBeranimasi(berkas) }
    if (!animasi) {
        GambarMedia(berkas, maksLebar = maksLebar, maksTinggi = maksTinggi)
        return
    }

    // WebP beranimasi butuh ImageDecoder (Android 9+). Di versi
    // lebih lama jalur gambar statis dipakai.
    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.P) {
        val gambar by produceState<Drawable?>(initialValue = null, berkas) {
            value = withContext(konteksGambar) {
                runCatching {
                    ImageDecoder.decodeDrawable(ImageDecoder.createSource(File(berkas)))
                }.getOrNull()
            }
        }
        val d = gambar
        if (d is AnimatedImageDrawable) {
            DisposableEffect(d) {
                runCatching {
                    d.repeatCount = AnimatedImageDrawable.REPEAT_INFINITE
                    d.start()
                }
                onDispose { runCatching { d.stop() } }
            }
            AndroidView(
                factory = { c ->
                    ImageView(c).apply {
                        scaleType = ImageView.ScaleType.FIT_CENTER
                        setImageDrawable(d)
                    }
                },
                modifier = Modifier
                    .widthIn(max = maksLebar)
                    .heightIn(max = maksTinggi)
                    .aspectRatio(
                        if (d.intrinsicWidth > 0 && d.intrinsicHeight > 0)
                            d.intrinsicWidth.toFloat() / d.intrinsicHeight.toFloat()
                        else 1f,
                    ),
            )
            return
        }
        if (d != null) {
            AndroidView(
                factory = { c ->
                    ImageView(c).apply {
                        scaleType = ImageView.ScaleType.FIT_CENTER
                        setImageDrawable(d)
                    }
                },
                modifier = Modifier
                    .widthIn(max = maksLebar)
                    .heightIn(max = maksTinggi)
                    .aspectRatio(
                        if (d.intrinsicWidth > 0 && d.intrinsicHeight > 0)
                            d.intrinsicWidth.toFloat() / d.intrinsicHeight.toFloat()
                        else 1f,
                    ),
            )
            return
        }
    }
    GambarMedia(berkas, maksLebar = maksLebar, maksTinggi = maksTinggi)
}

@Composable
private fun GambarMedia(
    berkas: String,
    onKlik: (() -> Unit)? = null,
    maksLebar: Dp = 230.dp,
    maksTinggi: Dp = 300.dp,
) {
    val bmp by produceState<ImageBitmap?>(initialValue = null, berkas) {
        value = withContext(konteksGambar) { muatGambar(berkas, 1080) }
    }
    val b = bmp
    if (b != null) {
        // Ikuti rasio gambar supaya kotaknya pas = gambar (tidak ada
        // ruang kosong di samping gambar potret).
        val dasar = Modifier
            .widthIn(max = maksLebar)
            .heightIn(max = maksTinggi)
            .aspectRatio(b.width.toFloat() / b.height.toFloat())
            .clip(RoundedCornerShape(10.dp))
        Image(
            bitmap = b,
            contentDescription = null,
            modifier = if (onKlik == null) dasar else dasar.combinedClickable(onClick = onKlik),
        )
    } else {
        Text("[media tidak terbaca]", style = MaterialTheme.typography.bodySmall)
    }
}

/**
 * Bingkai media: foto, video, video bulat (ptv), dan GIF digambar
 * sebagai media yang benar-benar tampil — bukan baris teks.
 *
 * Ukurannya TETAP (kotak persegi 250 dp) lalu medianya dipangkas
 * tengah lewat [ContentScale.Crop]. Media yang rasionya bukan 4:4
 * tampil terpotong di gelembung; versi utuhnya dibuka dengan menekan
 * bingkai. Ukuran tetap juga menahan keterangan agar tidak membungkus
 * menjadi kolom panjang ke bawah.
 *
 * ponytail: ptv/gif diputar di tempat dengan satu MediaPlayer per
 * gelembung yang terlihat; jadikan satu pemutar bersama kalau daftar
 * yang panjang mulai berat.
 */
@Composable
private fun BingkaiMedia(
    p: Pesan,
    sendiri: Boolean,
    warnaTeks: Color,
    onBukaPenuh: () -> Unit,
    onPilih: () -> Unit,
    onKetukSebutan: (Sebutan) -> Unit,
) {
    val ptv = p.jenis == "ptv"
    val gif = p.jenis == "gif"
    val video = p.jenis == "video" || ptv || gif
    val poster by produceState<ImageBitmap?>(initialValue = null, p.mediaBerkas, p.jenis) {
        value = withContext(konteksGambar) {
            if (video) posterVideo(p.mediaBerkas) else muatGambar(p.mediaBerkas, 1080)
        }
    }
    val b = poster
    // Ukuran tetap: foto/video/GIF memakai kotak persegi yang sama,
    // lalu dipangkas tengah (ContentScale.Crop).
    val (lebar, tinggi) = if (ptv) 214.dp to 214.dp else 250.dp to 250.dp

    // Lapisan isi bingkai: medianya + lencana yang menempel di atasnya.
    val isi: @Composable BoxScope.() -> Unit = {
        when {
            // Video bulat & GIF diputar sendiri tanpa suara, seperti
            // WhatsApp. Hanya pemutarnya (tanpa poster terpisah di
            // bawahnya supaya tidak ada dua bingkai yang bertumpuk).
            ptv || gif -> {
                Box(Modifier.fillMaxSize().background(Color(0xFF22303C)))
                VideoBisu(p.mediaBerkas, Modifier.fillMaxSize())
            }
            b != null -> Image(
                bitmap = b,
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
            )
            else -> Box(Modifier.fillMaxSize().background(Color(0xFF22303C)))
        }
        // Selubung gelap di dasar bingkai, di belakang lencana & jam.
        if (p.teks.isEmpty() && !p.ditahan && !ptv) {
            Box(
                Modifier.matchParentSize().background(
                    Brush.verticalGradient(
                        0f to Color.Transparent,
                        1f to Color(0x8C000000),
                    )
                ),
            )
        }
        if (gif) {
            Surface(
                color = Color(0x80000000),
                shape = RoundedCornerShape(4.dp),
                modifier = Modifier.align(Alignment.TopStart).padding(6.dp),
            ) {
                Text(
                    "GIF",
                    style = MaterialTheme.typography.labelSmall,
                    color = Color.White,
                    modifier = Modifier.padding(horizontal = 4.dp, vertical = 1.dp),
                )
            }
        }
        // Lencana "sekali lihat" dan "ditarik pengirim" berdampingan di
        // pojok kanan atas, dengan gaya & warna yang sama.
        if (p.sekaliLihat || p.dihapus) {
            Row(
                Modifier.align(Alignment.TopEnd).padding(6.dp),
                horizontalArrangement = Arrangement.spacedBy(4.dp),
            ) {
                if (p.dihapus) LencanaDitarik()
                if (p.sekaliLihat) LencanaSekali()
            }
        }
        if (video && p.durasi > 0) {
            Text(
                durasiJam(p.durasi),
                style = MaterialTheme.typography.labelSmall,
                color = Color.White,
                modifier = Modifier
                    .align(Alignment.BottomStart)
                    .padding(start = 7.dp, bottom = 6.dp),
            )
        }
        // Tombol putar hanya untuk video biasa; ptv/gif memutar sendiri.
        if (p.jenis == "video") {
            Icon(
                Icons.Filled.PlayArrow,
                contentDescription = null,
                tint = Color.White,
                modifier = Modifier
                    .align(Alignment.Center)
                    .size(44.dp)
                    .background(Color(0x66000000), CircleShape)
                    .padding(6.dp),
            )
        }
        // Jam + centang ditumpuk di dasar bingkai kalau tidak ada
        // keterangan. Pada video bulat jam ditaruh di luar lingkaran
        // (kalau di dalam, terpotong bentuk bulatnya).
        if (p.teks.isEmpty() && !p.ditahan && !ptv) {
            Box(Modifier.align(Alignment.BottomEnd).padding(end = 8.dp, bottom = 5.dp)) {
                BarisMeta(p, sendiri, warnaPaksa = Color.White)
            }
        }
    }

    if (ptv) {
        Column(horizontalAlignment = Alignment.End) {
            Row(verticalAlignment = Alignment.Bottom) {
                // Video bulat mengurus ketukannya sendiri (putar/jeda);
                // menekan lama tetap membuka menu pilih seperti media lain.
                Box(
                    Modifier
                        .size(lebar, tinggi)
                        .clip(CircleShape),
                ) {
                    if (p.mediaBerkas.isEmpty()) {
                        // Tanpa berkas pemutar tidak punya apa pun untuk
                        // diputar; dulu hasilnya ikon putar yang diam saja.
                        Box(
                            Modifier.fillMaxSize().background(Color(0xFF22303C)),
                            contentAlignment = Alignment.Center,
                        ) {
                            Text(
                                "[video bulat belum diunduh]",
                                style = MaterialTheme.typography.labelSmall,
                                color = Color.White.copy(alpha = 0.7f),
                            )
                        }
                    } else {
                        VideoBulat(p.mediaBerkas, b, onPilih)
                    }
                }
                if (p.teks.isEmpty()) {
                    Spacer(Modifier.width(6.dp))
                    BarisMeta(p, sendiri)
                }
            }
            if (p.teks.isNotEmpty()) KeteranganMedia(p, sendiri, warnaTeks, lebar, onKetukSebutan)
        }
    } else {
        Column {
            Box(
                Modifier
                    .size(lebar, tinggi)
                    .clip(RoundedCornerShape(10.dp))
                    .combinedClickable(onClick = onBukaPenuh, onLongClick = onPilih),
            ) { isi() }
            if (p.teks.isNotEmpty()) KeteranganMedia(p, sendiri, warnaTeks, lebar, onKetukSebutan)
        }
    }
}

/** Baris keterangan di bawah media, lebarnya dikunci selebar media. */
@Composable
private fun KeteranganMedia(p: Pesan, sendiri: Boolean, warnaTeks: Color, lebar: Dp, onKetukSebutan: (Sebutan) -> Unit) {
    Row(
        verticalAlignment = Alignment.Bottom,
        modifier = Modifier
            .width(lebar)
            .padding(start = 10.dp, end = 10.dp, top = 6.dp, bottom = 3.dp),
    ) {
        Text(
            teksWhatsApp(
                p.id,
                p.teks,
                p.sebutan,
                onKetukSebutan,
                if (sendiri) WARNA_SEBUTAN_KELUAR else WARNA_SEBUTAN_MASUK,
            ),
            style = MaterialTheme.typography.bodyMedium,
            color = warnaTeks,
            modifier = Modifier.weight(1f, fill = false),
        )
        Spacer(Modifier.width(10.dp))
        BarisMeta(p, sendiri)
    }
}

/**
 * Video bulat (video note) seperti WhatsApp: poster dulu, ketuk untuk
 * memutar DENGAN suara, ketuk lagi untuk jeda, dan cincin progres
 * mengelilingi lingkarannya.
 *
 * Dulu video bulat diputar otomatis tanpa suara dan berulang terus
 * (meniru GIF): boros baterai, tidak bisa dijeda, dan suaranya tidak
 * pernah terdengar walaupun rekamannya bersuara.
 */
@Composable
private fun VideoBulat(berkas: String, poster: ImageBitmap?, onPilih: () -> Unit) {
    var pemutar by remember(berkas) { mutableStateOf<MediaPlayer?>(null) }
    var permukaan by remember(berkas) { mutableStateOf<Surface?>(null) }
    var siap by remember(berkas) { mutableStateOf(false) }
    var jalan by remember(berkas) { mutableStateOf(false) }
    var posisi by remember(berkas) { mutableIntStateOf(0) }
    var total by remember(berkas) { mutableIntStateOf(0) }

    fun lepas() {
        runCatching { pemutar?.release() }
        pemutar = null
        runCatching { permukaan?.release() }
        permukaan = null
        siap = false
        jalan = false
    }

    fun putarJeda() {
        val mp = pemutar
        // Sebelum siap, ketukan diabaikan: `start()` pada pemutar yang
        // belum disiapkan melempar galat dan tampak seperti "tidak bisa
        // diputar" (inilah keluhan video bulat dari orang lain).
        if (mp == null || !siap) return
        if (jalan) {
            runCatching { mp.pause() }
            jalan = false
        } else {
            // Sudah di ujung: mulai dari awal lagi.
            if (total > 0 && posisi >= total - 150) runCatching { mp.seekTo(0) }
            runCatching { mp.start() }
            jalan = true
        }
    }

    // Dulu video bulat memutar MediaPlayer TANPA permukaan gambar, jadi
    // yang terdengar hanya suaranya (atau tidak ada apa-apa bila
    // rekamannya senyap) dan gambarnya tidak pernah bergerak. Sekarang
    // gambarnya digambar ke TextureView, sama seperti GIF.
    AndroidView(
        factory = { c ->
            TexturePotong(c).apply {
                surfaceTextureListener = object : TextureView.SurfaceTextureListener {
                    override fun onSurfaceTextureAvailable(st: SurfaceTexture, w: Int, h: Int) {
                        val tv = this@apply
                        lepas()
                        val srf = Surface(st)
                        permukaan = srf
                        val mp = MediaPlayer()
                        runCatching {
                            mp.setDataSource(berkas)
                            mp.setSurface(srf)
                            mp.setVolume(1f, 1f)
                            mp.setOnPreparedListener { p ->
                                runCatching {
                                    tv.videoSize(p.videoWidth, p.videoHeight)
                                    total = p.duration
                                    siap = true
                                }
                            }
                            mp.setOnCompletionListener {
                                jalan = false
                                posisi = 0
                                runCatching { it.seekTo(0) }
                            }
                            mp.prepareAsync()
                        }.onFailure { runCatching { mp.release() } }
                        pemutar = mp
                    }

                    override fun onSurfaceTextureSizeChanged(st: SurfaceTexture, w: Int, h: Int) {}
                    override fun onSurfaceTextureUpdated(st: SurfaceTexture) {}
                    override fun onSurfaceTextureDestroyed(st: SurfaceTexture): Boolean {
                        lepas()
                        return true
                    }
                }
            }
        },
        modifier = Modifier.fillMaxSize(),
    )

    DisposableEffect(berkas) { onDispose { lepas() } }
    LaunchedEffect(jalan) {
        while (jalan) {
            posisi = runCatching { pemutar?.currentPosition ?: 0 }.getOrDefault(0)
            delay(80)
        }
    }

    Box(
        Modifier
            .fillMaxSize()
            // TANPA latar pekat: latar digambar DI ATAS AndroidView di
            // bawahnya, jadi video bulat tak pernah terlihat — yang
            // tampak hanya poster dan ikon putar. Ketukan tetap
            // tertangani di sini.
            .combinedClickable(onClick = { putarJeda() }, onLongClick = onPilih),
    ) {
        // Bingkai induk sudah dipotong CircleShape, jadi tidak perlu latar:
        // latar apa pun di sini akan menutupi AndroidView video di bawahnya.
        // Poster menutupi bingkai selama belum diputar, supaya tidak
        // terlihat kotak hitam.
        if (poster != null && !jalan) {
            Image(
                bitmap = poster,
                contentDescription = null,
                modifier = Modifier.fillMaxSize(),
                contentScale = ContentScale.Crop,
            )
        }
        Box(
            Modifier
                .fillMaxSize()
                .drawBehind {
                    val tebal = 4.dp.toPx()
                    val r = size.minDimension / 2f - tebal / 2f
                    drawCircle(Color(0x55FFFFFF), radius = r, style = Stroke(tebal))
                    val f = if (total > 0) posisi.toFloat() / total else 0f
                    if (f > 0f) {
                        drawArc(
                            color = Color.White,
                            startAngle = -90f,
                            sweepAngle = 360f * f,
                            useCenter = false,
                            topLeft = Offset(center.x - r, center.y - r),
                            size = Size(r * 2, r * 2),
                            style = Stroke(tebal, cap = StrokeCap.Round),
                        )
                    }
                },
        )
        if (!jalan) {
            Box(
                Modifier
                    .align(Alignment.Center)
                    .size(44.dp)
                    .background(Color(0x66000000), CircleShape),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    IkonPutar,
                    contentDescription = "Putar video bulat",
                    tint = Color.White,
                    modifier = Modifier.size(24.dp),
                )
            }
        }
    }
}

/**
 * Pemutar video tanpa suara yang berulang sendiri, untuk GIF.
 */
@Composable
internal fun VideoBisu(berkas: String, modifier: Modifier = Modifier) {
    // key(berkas): saat status berganti di slot yang sama, pemutar harus
    // dibuat ulang untuk berkas baru. Tanpa ini GIF memutar berkas lama.
    key(berkas) { VideoBisuSatu(berkas, modifier) }
}

@Composable
private fun VideoBisuSatu(berkas: String, modifier: Modifier) {
    var pemutar by remember(berkas) { mutableStateOf<MediaPlayer?>(null) }
    // Surface harus disimpan dan dilepas sendiri. Dulu ia dibuat
    // tanpa pegangan, jadi tidak pernah di-release: satu permukaan
    // grafis tertinggal untuk tiap GIF/video bulat yang pernah
    // tampil.
    var permukaan by remember(berkas) { mutableStateOf<Surface?>(null) }

    fun lepas() {
        runCatching { pemutar?.release() }
        pemutar = null
        runCatching { permukaan?.release() }
        permukaan = null
    }

    AndroidView(
        factory = { c ->
            TexturePotong(c).apply {
                surfaceTextureListener = object : TextureView.SurfaceTextureListener {
                    override fun onSurfaceTextureAvailable(st: SurfaceTexture, w: Int, h: Int) {
                        val tv = this@apply
                        val mp = MediaPlayer()
                        val srf = Surface(st)
                        permukaan = srf
                        runCatching {
                            mp.setDataSource(berkas)
                            mp.setSurface(srf)
                            mp.isLooping = true
                            mp.setVolume(0f, 0f)
                            mp.setOnPreparedListener { p ->
                                // runCatching: permukaan bisa dilepas
                                // selagi video masih disiapkan (gelembung
                                // digulir keluar layar). Memanggil start()
                                // pada pemutar yang sudah dilepas = crash.
                                runCatching {
                                    tv.videoSize(p.videoWidth, p.videoHeight)
                                    p.start()
                                }
                            }
                            mp.prepareAsync()
                        }
                        pemutar = mp
                    }

                    override fun onSurfaceTextureSizeChanged(st: SurfaceTexture, w: Int, h: Int) {}
                    override fun onSurfaceTextureUpdated(st: SurfaceTexture) {}
                    override fun onSurfaceTextureDestroyed(st: SurfaceTexture): Boolean {
                        lepas()
                        return true
                    }
                }
            }
        },
        modifier = modifier,
    )
    DisposableEffect(berkas) {
        onDispose { lepas() }
    }
}

/**
 * TextureView yang memangkas-tengah (center crop) videonya: rasio
 * aslinya dipertahankan sambil memenuhi seluruh kotak, seperti
 * WhatsApp. Dipakai untuk video bulat dan GIF.
 */
private class TexturePotong(context: Context) : TextureView(context) {
    private var vw = 0
    private var vh = 0

    fun videoSize(w: Int, h: Int) {
        vw = w
        vh = h
        atur()
    }

    override fun onSizeChanged(w: Int, h: Int, ow: Int, oh: Int) {
        super.onSizeChanged(w, h, ow, oh)
        atur()
    }

    private fun atur() {
        if (vw <= 0 || vh <= 0 || width <= 0 || height <= 0) return
        val w = width.toFloat()
        val h = height.toFloat()
        // TextureView sudah MERENTANG video mengisi kotak (rasio
        // terdistorsi). Kembalikan rasionya dulu (skala X/Y berbeda),
        // lalu pangkas-tengah supaya memenuhi kotak tanpa gepeng.
        val s = maxOf(w / vw, h / vh)
        setTransform(
            Matrix().apply {
                setScale(s * vw / w, s * vh / h)
                postTranslate((w - vw * s) / 2f, (h - vh * s) / 2f)
            }
        )
    }
}

/** Bingkai pertama sebuah video, untuk dipakai sebagai poster. */
internal fun posterVideo(berkas: String): ImageBitmap? {
    if (berkas.isEmpty()) return null
    val kunci = "vid:$berkas"
    cacheGambar.get(kunci)?.let { return it }
    val r = MediaMetadataRetriever()
    val bmp = runCatching {
        r.setDataSource(berkas)
        val asal = r.frameAtTime ?: return@runCatching null
        val rot = r.extractMetadata(MediaMetadataRetriever.METADATA_KEY_VIDEO_ROTATION)?.toIntOrNull() ?: 0
        val lurus = if (rot % 360 == 0) asal else Bitmap.createBitmap(
            asal, 0, 0, asal.width, asal.height,
            Matrix().apply { postRotate(rot.toFloat()) }, true,
        ).also { asal.recycle() }
        // Perkecil supaya cache tidak habis oleh bingkai video beresolusi besar.
        // Bitmap perantara dibuang eksplisit: satu bingkai 4K = ~33 MB,
        // dan tanpa recycle tiga salinannya hidup bersamaan.
        val sisi = maxOf(lurus.width, lurus.height)
        if (sisi > 720) {
            Bitmap.createScaledBitmap(lurus, lurus.width * 720 / sisi, lurus.height * 720 / sisi, true)
                .also { lurus.recycle() }
        } else {
            lurus
        }
    }.getOrNull()
    runCatching { r.release() }
    return bmp?.asImageBitmap()?.also { cacheGambar.put(kunci, it) }
}

/** Detik menjadi "m:ss" untuk lencana durasi video. */
private fun durasiJam(detik: Long): String = "%d:%02d".format(detik / 60, detik % 60)

// ---------------- Komposer ----------------

@Composable
private fun Komposer(
    nilai: String,
    onUbah: (String) -> Unit,
    onKirim: () -> Unit,
    onLampiran: () -> Unit,
    onKamera: () -> Unit,
    onKameraBulat: () -> Unit,
    onEmoji: () -> Unit,
    onSuara: () -> Unit,
    // Gestur mikrofon: tahan = rekam, lepas = kirim, geser atas = kunci,
    // geser kiri = batal.
    onSuaraTahan: () -> Unit = onSuara,
    onSuaraLepas: () -> Unit = {},
    onSuaraBatal: () -> Unit = {},
    onSuaraKunci: () -> Unit = {},
    terkunci: Boolean = false,
    merekam: Boolean,
    // Panel emoji/stiker sedang terbuka: kotak ketik tetap fokus.
    panelEmoji: Boolean = false,
    // Saluran (newsletter) satu arah: tidak ada yang bisa dibalas.
    bacaSaja: Boolean = false,
) {
    if (bacaSaja) {
        Row(
            modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 16.dp),
            horizontalArrangement = Arrangement.Center,
        ) {
            Text(
                "Saluran hanya bisa dibaca",
                style = MaterialTheme.typography.bodySmall,
                color = W_TeksKedua,
            )
        }
        return
    }
    // IME butuh TextFieldValue, bukan String: kalau teks diganti dari
    // LUAR (sisip "@nama", emoji, isi saat menyunting), kursor harus
    // ikut pindah ke ujung. Dengan String saja ketikan berikutnya
    // terselip di posisi lama ("@petrus" + " tes" jadi "@pettesrus").
    var isi by remember { mutableStateOf(TextFieldValue(nilai, TextRange(nilai.length))) }
    LaunchedEffect(nilai) {
        if (isi.text != nilai) isi = TextFieldValue(nilai, TextRange(nilai.length))
    }
    // Panel ekspresi MENGGANTIKAN papan ketik (seperti WhatsApp): saat
    // panel emoji/stiker dibuka, fokus dilepas dan IME disembunyikan
    // supaya panel mengisi bagian bawah layar, bukan bertumpuk dengan
    // keyboard. Menyentuh kotak ketik lagi menutup panel dan
    // memunculkan keyboard kembali.
    val fokus = remember { FocusRequester() }
    val papanKetik = LocalSoftwareKeyboardController.current
    val pengelolaFokus = LocalFocusManager.current
    LaunchedEffect(panelEmoji) {
        if (panelEmoji) {
            pengelolaFokus.clearFocus()
            papanKetik?.hide()
        }
    }
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 10.dp),
        verticalAlignment = Alignment.Bottom,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        // Pil: ikon emoji di DALAM, bilah ketik di sebelahnya.
        Surface(
            color = W_KacaNaik,
            shape = RoundedCornerShape(24.dp),
            border = BorderStroke(1.dp, W_KacaTepi),
            modifier = Modifier.weight(1f),
        ) {
            Row(
                modifier = Modifier.padding(start = 8.dp, end = 16.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconButton(onClick = onEmoji, modifier = Modifier.size(34.dp)) {
                    Icon(
                        IkonEmoji,
                        contentDescription = "Emoji",
                        tint = W_TeksKedua,
                        modifier = Modifier.size(22.dp),
                    )
                }
                Spacer(Modifier.width(2.dp))
                Box(Modifier.weight(1f).padding(vertical = 13.dp)) {
                    if (isi.text.isEmpty()) {
                        Text(
                            "Ketik pesan...",
                            style = MaterialTheme.typography.bodyMedium,
                            color = W_TeksKedua,
                        )
                    }
                    BasicTextField(
                        value = isi,
                        onValueChange = {
                            isi = it
                            onUbah(it.text)
                        },
                        textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                        cursorBrush = SolidColor(W_Langit),
                        maxLines = 5,
                        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Send),
                        keyboardActions = KeyboardActions(onSend = { onKirim() }),
                        modifier = Modifier.fillMaxWidth().focusRequester(fokus)
                            // Menyentuh kotak ketik saat panel terbuka =
                            // tutup panel, keyboard muncul lagi.
                            .onFocusChanged { if (it.isFocused && panelEmoji) onEmoji() },
                    )
                }
            }
        }

        // Lampiran & kamera langsung. Kamera: ketuk = foto/video,
        // tahan atau geser ke atas = rekam video bulat (PTV).
        IkonBulat(IkonKlip, "Lampiran", onLampiran)
        IkonKamera(onKamera = onKamera, onKameraBulat = onKameraBulat)

        // Tombol bulat: kirim kalau ada isi, mikrofon kalau kosong,
        // berhenti/kirim kalau sedang merekam.
        val adaIsi = nilai.isNotBlank()
        val getar = LocalHapticFeedback.current
        val batasKunci = with(LocalDensity.current) { 64.dp.toPx() }
        val batasBatal = with(LocalDensity.current) { 96.dp.toPx() }
        // Geser hanya untuk mikrofon yang belum merekam: tahan = rekam,
        // geser ke atas = kunci rekaman, geser ke kiri = batal,
        // tahan lalu lepas = kirim.
        val gesturSuara = !adaIsi
        // Nilai terbaru untuk gestur yang hidup melewati recomposition.
        val sedangRekam by rememberUpdatedState(merekam)
        val dasar = Modifier.size(46.dp)
        Surface(
            color = when {
                merekam -> W_Bahaya
                adaIsi -> W_Langit
                else -> W_KacaNaik
            },
            contentColor = when {
                merekam -> Color.White
                adaIsi -> W_LangitTua
                else -> W_TeksRedup
            },
            shape = CircleShape,
            border = BorderStroke(1.dp, W_KacaTepi),
            shadowElevation = if (adaIsi || merekam) 6.dp else 0.dp,
            modifier = if (gesturSuara) {
                dasar.pointerInput(Unit) {
                    awaitEachGesture {
                        val turun = awaitFirstDown(requireUnconsumed = false)
                        turun.consume()
                        // Rekaman bebas sudah jalan: ketukan mengakhirinya.
                        if (sedangRekam) {
                            onSuara()
                            return@awaitEachGesture
                        }
                        val mulai = System.currentTimeMillis()
                        onSuaraTahan()
                        var keAtas = 0f
                        var keKiri = 0f
                        var kunci = false
                        var batal = false
                        while (true) {
                            val peristiwa = awaitPointerEvent()
                            val ubah = peristiwa.changes.firstOrNull { it.id == turun.id } ?: break
                            if (!ubah.pressed) break
                            keAtas -= ubah.positionChange().y
                            keKiri -= ubah.positionChange().x
                            if (!kunci && keAtas > batasKunci) {
                                kunci = true
                                getar.performHapticFeedback(HapticFeedbackType.LongPress)
                                onSuaraKunci()
                            }
                            if (!batal && keKiri > batasBatal) {
                                batal = true
                                getar.performHapticFeedback(HapticFeedbackType.LongPress)
                            }
                            ubah.consume()
                        }
                        val ketuk = System.currentTimeMillis() - mulai < 400
                        when {
                            batal -> onSuaraBatal()
                            // Kunci: rekaman diteruskan lewat tombol Kirim.
                            kunci -> Unit
                            // Ketuk singkat: lanjut mode rekam bebas.
                            ketuk -> Unit
                            else -> onSuaraLepas()
                        }
                    }
                }
            } else {
                dasar.clickable { if (adaIsi) onKirim() else onSuara() }
            },
        ) {
            Box(contentAlignment = Alignment.Center) {
                Icon(
                    when {
                        terkunci -> Icons.AutoMirrored.Filled.Send
                        merekam -> Icons.Filled.Close
                        adaIsi -> Icons.AutoMirrored.Filled.Send
                        else -> IkonMik
                    },
                    contentDescription = when {
                        terkunci -> "Kirim pesan suara"
                        merekam -> "Hentikan rekaman"
                        adaIsi -> "Kirim pesan"
                        else -> "Pesan suara"
                    },
                    modifier = Modifier.size(21.dp),
                )
            }
        }
    }
}

/** Tombol kamera: ketuk = kamera cepat, tahan/geser ke atas = video bulat. */
@Composable
private fun IkonKamera(
    onKamera: () -> Unit,
    onKameraBulat: () -> Unit,
) {
    val getar = LocalHapticFeedback.current
    val batas = with(LocalDensity.current) { 56.dp.toPx() }
    var siap by remember { mutableStateOf(false) }
    Surface(
        color = if (siap) W_Langit else W_KacaNaik,
        contentColor = if (siap) W_LangitTua else W_Teks,
        shape = CircleShape,
        border = BorderStroke(1.dp, W_KacaTepi),
        modifier = Modifier
            .size(44.dp)
            .clip(CircleShape)
            .pointerInput(Unit) {
                awaitEachGesture {
                    val turun = awaitFirstDown(requireUnconsumed = false)
                    turun.consume()
                    val mulai = System.currentTimeMillis()
                    var keAtas = 0f
                    var bulat = false
                    while (true) {
                        val peristiwa = awaitPointerEvent()
                        val ubah = peristiwa.changes.firstOrNull { it.id == turun.id } ?: break
                        if (!ubah.pressed) break
                        keAtas -= ubah.positionChange().y
                        if (!bulat && keAtas > batas) {
                            bulat = true
                            siap = true
                            getar.performHapticFeedback(HapticFeedbackType.LongPress)
                        }
                        ubah.consume()
                    }
                    siap = false
                    val tahan = System.currentTimeMillis() - mulai > 400
                    if (bulat || (tahan && keAtas > batas / 2)) onKameraBulat() else onKamera()
                }
            },
    ) {
        Box(contentAlignment = Alignment.Center) {
            Icon(
                IkonKamera,
                contentDescription = "Kamera (geser ke atas: video bulat)",
                modifier = Modifier.size(21.dp),
            )
        }
    }
}

/** Tombol ikon bulat untuk komposer dan serupanya. */
@Composable
private fun IkonBulat(
    ikon: ImageVector,
    label: String,
    onClick: () -> Unit,
    onLongClick: (() -> Unit)? = null,
) {
    Surface(
        color = W_KacaNaik,
        contentColor = W_Teks,
        shape = CircleShape,
        border = BorderStroke(1.dp, W_KacaTepi),
        modifier = Modifier
            .size(44.dp)
            .clip(CircleShape)
            .then(
                if (onLongClick != null) {
                    Modifier.combinedClickable(onClick = onClick, onLongClick = onLongClick)
                } else {
                    Modifier.clickable(onClick = onClick)
                },
            ),
    ) {
        Box(contentAlignment = Alignment.Center) {
            Icon(ikon, contentDescription = label, modifier = Modifier.size(21.dp))
        }
    }
}

/** Lembar pilihan jenis lampiran. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun Lampiran(
    stiker: List<File> = emptyList(),
    onPilihStiker: (File) -> Unit = {},
    onImporStiker: () -> Unit = {},
    onBuatStiker: () -> Unit = {},
    onTutup: () -> Unit,
    onPilih: (String) -> Unit,
) {
    // Konten lembar ini lebih tinggi dari setengah layar; tanpa
    // skipPartiallyExpanded sheet M3 berhenti di jangkar "partial"
    // (± tinggi konten / 2) sehingga item paling bawah terpotong dan
    // tidak bisa dijangkau.
    val lembar = rememberModalBottomSheetState(skipPartiallyExpanded = true)
    ModalBottomSheet(onDismissRequest = onTutup, sheetState = lembar) {
        Column(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, bottom = 28.dp)) {
            Text("Lampiran", style = MaterialTheme.typography.titleMedium, color = W_Teks)
            if (stiker.isNotEmpty()) {
                Spacer(Modifier.height(10.dp))
                Text("Stiker tersimpan", style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                LazyVerticalGrid(
                    columns = GridCells.Fixed(5),
                    modifier = Modifier.fillMaxWidth().heightIn(max = 140.dp),
                ) {
                    gridItems(stiker, key = { it.absolutePath }) { f ->
                        StikerKecil(f) { onPilihStiker(f) }
                    }
                }
            }
            Spacer(Modifier.height(12.dp))
            ItemMenu(ikon = Icons.Filled.Person, teks = "Gambar") { onPilih("gambar") }
            ItemMenu(ikon = Icons.Filled.PlayArrow, teks = "Video") { onPilih("video") }
            ItemMenu(ikon = Icons.Filled.PlayArrow, teks = "Video bulat") { onPilih("ptv") }
            ItemMenu(ikon = Icons.Filled.PlayArrow, teks = "GIF") { onPilih("gif") }
            ItemMenu(ikon = Icons.Filled.PlayArrow, teks = "Suara") { onPilih("audio") }
            ItemMenu(ikon = Icons.Filled.Edit, teks = "Dokumen") { onPilih("dokumen") }
            ItemMenu(ikon = Icons.Filled.Star, teks = "Stiker") { onPilih("stiker") }
            ItemMenu(ikon = Icons.Filled.Star, teks = "Impor stiker (.wastickers)") { onImporStiker() }
            ItemMenu(ikon = Icons.Filled.Add, teks = "Buat stiker dari gambar") { onBuatStiker() }
            ItemMenu(ikon = Icons.Filled.Info, teks = "Lokasi") { onPilih("lokasi") }
            ItemMenu(ikon = Icons.Filled.Person, teks = "Kartu kontak") { onPilih("kontak") }
            ItemMenu(ikon = Icons.Filled.CheckCircle, teks = "Polling") { onPilih("poll") }
            ItemMenu(ikon = Icons.Filled.Close, teks = "Tutup", onClick = onTutup)
        }
    }
}

/**
 * Lembar stiker ala WhatsApp: pratinjau stiker (gambar/animasi yang
 * sama dengan di percakapan), label "Audio" untuk stiker bersuara,
 * lalu baris Tambah ke favorit / Tambah ke paket stiker / Edit.
 * Menggantikan dialog "Simpan stiker" yang lama.
 */
@Composable
private fun LembarStiker(
    p: Pesan,
    favorit: Boolean,
    onTambahPaket: () -> Unit,
    onEdit: () -> Unit,
    onFavorit: (Boolean) -> Unit,
    onTutup: () -> Unit,
) {
    // Tanpa skipPartiallyExpanded, M3 berhenti di jangkar "partial" (± tinggi
    // konten / 2) sehingga baris menu terpotong.
    ModalBottomSheet(
        onDismissRequest = onTutup,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
    ) {
        Column(
            Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, bottom = 28.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            // Slot tetap 160 dp: tanpa ini tinggi konten berubah dari ±32 px
            // (bitmap stiker belum selesai didekode) menjadi 396 px, dan
            // sheet — yang tingginya dikunci dari measure pertama — tetap
            // pendek sehingga ketiga baris menu terpotong di bawah layar.
            Box(Modifier.size(160.dp), contentAlignment = Alignment.Center) {
                StikerMedia(p.mediaBerkas, maksLebar = 160.dp, maksTinggi = 160.dp)
            }
            if (p.audioMime.isNotEmpty()) {
                Text("Audio", style = MaterialTheme.typography.labelSmall, color = W_TeksKedua)
            }
            Spacer(Modifier.height(14.dp))
            Column(Modifier.fillMaxWidth()) {
                ItemMenu(
                    ikon = if (favorit) Icons.Filled.Star else Icons.Outlined.Star,
                    teks = if (favorit) "Hapus dari favorit" else "Tambah ke favorit",
                ) { onFavorit(!favorit) }
                ItemMenu(ikon = Icons.Filled.Add, teks = "Tambah ke paket stiker") { onTambahPaket() }
                ItemMenu(ikon = Icons.Filled.Edit, teks = "Edit") { onEdit() }
            }
        }
    }
}

/** Satu stiker tersimpan di lembar lampiran. */
@Composable
private fun StikerKecil(f: File, onClick: () -> Unit) {    val bmp by produceState<ImageBitmap?>(initialValue = null, f.absolutePath) {
        value = withContext(konteksGambar) { muatGambar(f.absolutePath, 360) }
    }
    Surface(
        onClick = onClick,
        color = Color.Transparent,
        modifier = Modifier.padding(3.dp).size(52.dp),
    ) {
        bmp?.let { Image(it, contentDescription = null, modifier = Modifier.fillMaxSize(), contentScale = ContentScale.Fit) }
    }
}

/** Dialog ubah nama kontak. */
@Composable
private fun DialogNama(awal: String, onTutup: () -> Unit, onSimpan: (String) -> Unit) {
    var v by remember { mutableStateOf(awal) }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Ubah nama kontak") },
        text = { KotakIsian(v) { v = it } },
        confirmButton = {
            TextButton(onClick = { if (v.isNotBlank()) onSimpan(v.trim()) }) { Text("Simpan") }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Batal") } },
    )
}

/** Tampilan layar penuh untuk gambar/video. */
/**
 * Pemutar video layar penuh yang melepas VideoView saat ditutup.
 *
 * Dulu VideoView dibuat langsung di dalam `factory` AndroidView tanpa
 * pelepasan: menutup pratinjau meninggalkan pemutar hidup (suara terus
 * berbunyi di latar) karena AndroidView tidak otomatis memanggil
 * `stopPlayback()`. `onDispose` di sini memastikan pemutarnya berhenti
 * dan dilepas bersama composable-nya.
 */
@Composable
internal fun PemutarVideo(berkas: String, modifier: Modifier = Modifier, jeda: Boolean = false) {
    var pemutar by remember(berkas) { mutableStateOf<VideoView?>(null) }
    // Status: menahan jari = video berhenti di tempatnya, melepas = lanjut
    // dari detik yang sama (seperti WhatsApp). Dipakai halaman status yang
    // sedang ditonton saja; gelembung di chat memakai nilai bawaan false.
    LaunchedEffect(jeda, pemutar) {
        val vv = pemutar ?: return@LaunchedEffect
        runCatching { if (jeda) vv.pause() else if (!vv.isPlaying) vv.start() }
    }
    // key(berkas): komposisi yang sama dipakai ulang saat status berganti
    // (satu pemutar untuk halaman yang sama). Tanpa key, VideoView tetap
    // memutar berkas LAMA — gambar/video status tampak "nyangkut" walau
    // sudah dimajukan.
    key(berkas) {
        AndroidView(
            factory = { c ->
                VideoView(c).apply {
                    setVideoPath(berkas)
                    setOnPreparedListener { it.isLooping = true; start() }
                    pemutar = this
                }
            },
            modifier = modifier,
        )
    }
    DisposableEffect(berkas) {
        onDispose {
            runCatching { pemutar?.stopPlayback() }
            runCatching { pemutar?.setOnPreparedListener(null) }
            pemutar = null
        }
    }
}

@Composable
private fun MediaPenuh(
    p: Pesan,
    sedangUnduh: Boolean = false,
    onUnduh: (() -> Unit)? = null,
    onTeruskan: (() -> Unit)? = null,
    onTutup: () -> Unit,
) {
    val ctxP = LocalContext.current
    val skopP = rememberCoroutineScope()
    val video = p.jenis == "video" || p.jenis == "ptv" || p.jenis == "gif"
    val adaBerkas = p.mediaBerkas.isNotEmpty() && File(p.mediaBerkas).exists()
    val nama = p.mediaNama.ifEmpty { File(p.mediaBerkas).name }
    val mime = p.mediaMime.ifEmpty { if (video) "video/mp4" else "image/*" }

    // Bagikan: berkas media ada di penyimpanan privat app, sedangkan
    // FileProvider hanya membuka cache. Jadi salin dulu ke cache, baru
    // dibagikan — tidak perlu izin penyimpanan sama sekali. Salinan
    // bisa berukuran ratusan MB, jadi tidak boleh di main thread.
    fun bagikan() {
        skopP.launch {
            val salin = withContext(Dispatchers.IO) {
                runCatching {
                    File(ctxP.cacheDir, "bagi_${System.currentTimeMillis()}_$nama").apply {
                        File(p.mediaBerkas).copyTo(this, overwrite = true)
                    }
                }.getOrNull()
            }
            if (salin == null) {
                android.widget.Toast.makeText(ctxP, "Gagal membagikan berkas", android.widget.Toast.LENGTH_SHORT).show()
                return@launch
            }
            val tampil = runCatching {
                val uri = FileProvider.getUriForFile(ctxP, ctxP.packageName + ".fileprovider", salin)
                val niat = android.content.Intent(android.content.Intent.ACTION_SEND).apply {
                    type = mime
                    putExtra(android.content.Intent.EXTRA_STREAM, uri)
                    addFlags(android.content.Intent.FLAG_GRANT_READ_URI_PERMISSION)
                }
                ctxP.startActivity(android.content.Intent.createChooser(niat, "Bagikan"))
            }.isSuccess
            if (!tampil) {
                android.widget.Toast.makeText(ctxP, "Gagal membagikan berkas", android.widget.Toast.LENGTH_SHORT).show()
            }
        }
    }

    // Simpan ke galeri lewat MediaStore (Android 10+). Di bawah itu
    // penulisan penyimpanan publik butuh izin WRITE_EXTERNAL_STORAGE
    // yang tidak diminta app ini, jadi jalurnya tidak dipaksakan.
    fun simpan() {
        if (android.os.Build.VERSION.SDK_INT < 29) {
            android.widget.Toast.makeText(
                ctxP, "Butuh Android 10+; pakai Bagikan", android.widget.Toast.LENGTH_LONG,
            ).show()
            return
        }
        skopP.launch {
            val hasil = runCatching {
                withContext(Dispatchers.IO) {
                    val nilai = android.content.ContentValues().apply {
                        put(android.provider.MediaStore.MediaColumns.DISPLAY_NAME, nama)
                        put(android.provider.MediaStore.MediaColumns.MIME_TYPE, mime)
                        put(
                            android.provider.MediaStore.MediaColumns.RELATIVE_PATH,
                            if (video) android.os.Environment.DIRECTORY_MOVIES
                            else android.os.Environment.DIRECTORY_PICTURES,
                        )
                    }
                    val koleksi = if (video) {
                        android.provider.MediaStore.Video.Media.EXTERNAL_CONTENT_URI
                    } else {
                        android.provider.MediaStore.Images.Media.EXTERNAL_CONTENT_URI
                    }
                    val uri = ctxP.contentResolver.insert(koleksi, nilai)
                        ?: error("MediaStore menolak berkas")
                    ctxP.contentResolver.openOutputStream(uri)?.use { keluar ->
                        File(p.mediaBerkas).inputStream().use { masuk -> masuk.copyTo(keluar) }
                    } ?: error("berkas tidak bisa ditulis")
                }
            }
            android.widget.Toast.makeText(
                ctxP,
                if (hasil.isSuccess) "Disimpan ke galeri" else "Gagal menyimpan berkas",
                android.widget.Toast.LENGTH_SHORT,
            ).show()
        }
    }

    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        // Satu ketuk pada gambar = sembunyikan/tampilkan seluruh simbol
        // (Simpan/Bagikan/Tutup). Zoom dan geser tidak memunculkannya,
        // jadi layar bisa benar-benar bersih.
        var kontrol by remember(p.id) { mutableStateOf(true) }
        Box(
            Modifier
                .fillMaxSize()
                .background(Color.Black),
            contentAlignment = Alignment.Center,
        ) {
            when {
                // Belum terunduh: layar penuh tetap terbuka dan langsung
                // menawarkan unduh, supaya SEMUA foto/video bisa dibuka
                // besar tanpa harus menekan tombol kecil di gelembung.
                !adaBerkas -> Column(
                    horizontalAlignment = Alignment.CenterHorizontally,
                    modifier = Modifier.clickable(enabled = !sedangUnduh) { onUnduh?.invoke() },
                ) {
                    if (sedangUnduh) {
                        CircularProgressIndicator(color = Color.White)
                    } else {
                        Icon(
                            Icons.Filled.KeyboardArrowDown,
                            contentDescription = null,
                            tint = Color.White,
                            modifier = Modifier.size(52.dp),
                        )
                    }
                    Spacer(Modifier.height(10.dp))
                    Text(
                        if (sedangUnduh) "Mengunduh…" else "Unduh ${labelJenis(p.jenis)}",
                        color = Color.White,
                    )
                }
                video && p.jenis == "ptv" -> VideoBulatLayar(p.mediaBerkas)
                video -> PemutarVideoKendali(
                    p.mediaBerkas,
                    tampilKontrol = kontrol,
                    onKetuk = { kontrol = !kontrol },
                )
                else -> GambarZoom(p.mediaBerkas) { kontrol = !kontrol }
            }
            if (kontrol) {
                Row(Modifier.align(Alignment.TopEnd).padding(12.dp)) {
                    if (adaBerkas) {
                        // Ikon panah turun, sama dengan ajakan "Unduh" di
                        // tengah layar — ikon bintang dulu tidak terbaca
                        // sebagai tombol unduh.
                        IconButton(onClick = { simpan() }) {
                            Icon(Icons.Filled.KeyboardArrowDown, contentDescription = "Unduh", tint = Color.White)
                        }
                        IconButton(onClick = { bagikan() }) {
                            Icon(Icons.Filled.Share, contentDescription = "Bagikan", tint = Color.White)
                        }
                    }
                    // Teruskan membuka pemilih tujuan (seluruh kontak +
                    // pencarian). Dialog ini ditutup dulu oleh pemanggil
                    // supaya dua dialog tidak menumpuk.
                    if (onTeruskan != null) {
                        IconButton(onClick = onTeruskan) {
                            Icon(Icons.AutoMirrored.Filled.Send, contentDescription = "Teruskan", tint = Color.White)
                        }
                    }
                    IconButton(onClick = onTutup) {
                        Icon(Icons.Filled.Close, contentDescription = "Tutup", tint = Color.White)
                    }
                }
            }
        }
    }
}

/**
 * Pemutar video layar penuh dengan progres yang bisa digeser.
 *
 * Memakai MediaPlayer + TextureView sendiri (bukan VideoView) supaya
 * posisi bisa dibaca kapan saja untuk bilah progres, dan tidak ada
 * MediaController sistem yang menutupi layar.
 */
@Composable
private fun PemutarVideoKendali(
    berkas: String,
    tampilKontrol: Boolean = true,
    onKetuk: () -> Unit = {},
) {
    var pemutar by remember(berkas) { mutableStateOf<MediaPlayer?>(null) }
    var permukaan by remember(berkas) { mutableStateOf<Surface?>(null) }
    var siap by remember(berkas) { mutableStateOf(false) }
    var jalan by remember(berkas) { mutableStateOf(false) }
    var posisi by remember(berkas) { mutableIntStateOf(0) }
    var total by remember(berkas) { mutableIntStateOf(0) }
    // Saat jari menggeser bilah, pembaruan posisi dari pemutar
    // dihentikan supaya bilahnya tidak "melompat balik".
    var geser by remember(berkas) { mutableStateOf<Float?>(null) }

    fun lepas() {
        runCatching { pemutar?.release() }
        pemutar = null
        runCatching { permukaan?.release() }
        permukaan = null
        siap = false
        jalan = false
    }

    LaunchedEffect(jalan) {
        while (jalan) {
            if (geser == null) posisi = runCatching { pemutar?.currentPosition ?: 0 }.getOrDefault(0)
            delay(100)
        }
    }
    DisposableEffect(berkas) { onDispose { lepas() } }

    Box(Modifier.fillMaxSize()) {
        AndroidView(
            factory = { c ->
                TexturePotong(c).apply {
                    surfaceTextureListener = object : TextureView.SurfaceTextureListener {
                        override fun onSurfaceTextureAvailable(st: SurfaceTexture, w: Int, h: Int) {
                            val tv = this@apply
                            lepas()
                            val srf = Surface(st)
                            permukaan = srf
                            val mp = MediaPlayer()
                            runCatching {
                                mp.setDataSource(berkas)
                                mp.setSurface(srf)
                                mp.setOnPreparedListener { p ->
                                    runCatching {
                                        tv.videoSize(p.videoWidth, p.videoHeight)
                                        total = p.duration
                                        siap = true
                                        p.start()
                                        jalan = true
                                    }
                                }
                                mp.setOnCompletionListener {
                                    jalan = false
                                    posisi = total
                                }
                                mp.prepareAsync()
                            }.onFailure { runCatching { mp.release() } }
                            pemutar = mp
                        }

                        override fun onSurfaceTextureSizeChanged(st: SurfaceTexture, w: Int, h: Int) {}
                        override fun onSurfaceTextureUpdated(st: SurfaceTexture) {}
                        override fun onSurfaceTextureDestroyed(st: SurfaceTexture): Boolean {
                            lepas()
                            return true
                        }
                    }
                }
            },
            modifier = Modifier.fillMaxSize(),
        )

        // Satu ketuk = sembunyikan/tampilkan SELURUH simbol (bilah
        // progres, tombol Simpan/Bagikan/Tutup), seperti pada gambar.
        // Dulu ketukan menyalakan/mematikan video, sehingga layar video
        // tidak pernah bisa benar-benar bersih. Putar/jeda kini lewat
        // tombol di bilah bawah.
        Box(
            Modifier
                .fillMaxSize()
                .clickable(
                    indication = null,
                    interactionSource = remember { MutableInteractionSource() },
                ) { onKetuk() },
        )

        if (tampilKontrol) {
            Column(
                Modifier
                    .align(Alignment.BottomCenter)
                    .fillMaxWidth()
                    .background(Color(0x99000000))
                    .padding(horizontal = 12.dp, vertical = 10.dp),
            ) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    IconButton(
                        onClick = {
                            val mp = pemutar ?: return@IconButton
                            if (!siap) return@IconButton
                            if (jalan) {
                                runCatching { mp.pause() }
                                jalan = false
                            } else {
                                if (total > 0 && posisi >= total - 200) runCatching { mp.seekTo(0) }
                                runCatching { mp.start() }
                                jalan = true
                            }
                        },
                    ) {
                        Icon(
                            if (jalan) IkonJeda else IkonPutar,
                            contentDescription = if (jalan) "Jeda" else "Putar",
                            tint = Color.White,
                        )
                    }
                    Text(
                        durasiJam((geser ?: posisi.toFloat()).toLong() / 1000),
                        style = MaterialTheme.typography.labelSmall,
                        color = Color.White,
                    )
                    Slider(
                        value = (geser ?: posisi.toFloat()).coerceIn(0f, total.toFloat().coerceAtLeast(1f)),
                        onValueChange = { geser = it },
                        onValueChangeFinished = {
                            val t = geser
                            geser = null
                            val mp = pemutar ?: return@Slider
                            if (t != null) {
                                runCatching { mp.seekTo(t.toInt()) }
                                posisi = t.toInt()
                                if (jalan) runCatching { mp.start() }
                            }
                        },
                        valueRange = 0f..(if (total > 0) total.toFloat() else 1f),
                        modifier = Modifier
                            .weight(1f)
                            .padding(horizontal = 8.dp),
                    )
                    Text(
                        durasiJam(total.toLong() / 1000),
                        style = MaterialTheme.typography.labelSmall,
                        color = Color.White,
                    )
                }
            }
        }
    }
}

/** Video bulat layar penuh: lingkaran besar yang bisa diketuk putar/jeda. */
@Composable
private fun VideoBulatLayar(berkas: String) {
    Box(
        Modifier
            .fillMaxSize()
            .padding(24.dp),
        contentAlignment = Alignment.Center,
    ) {
        Box(
            Modifier
                .fillMaxWidth(0.88f)
                .aspectRatio(1f)
                .clip(CircleShape),
        ) { VideoBulat(berkas, null, onPilih = {}) }
    }
}

/**
 * Foto layar penuh dengan cubit-zoom, geser saat sudah diperbesar, dan
 * ketuk-dua-kali untuk zoom cepat. Dulu foto hanya bisa dilihat pas
 * layar tanpa bisa diperbesar.
 */
@Composable
private fun GambarZoom(berkas: String, onTap: () -> Unit = {}) {
    val bmp by produceState<ImageBitmap?>(initialValue = null, berkas) {
        value = withContext(Dispatchers.IO) { muatGambar(berkas, 2048) }
    }
    var skala by remember(berkas) { mutableFloatStateOf(1f) }
    var geserX by remember(berkas) { mutableFloatStateOf(0f) }
    var geserY by remember(berkas) { mutableFloatStateOf(0f) }

    Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        bmp?.let {
            Image(
                bitmap = it,
                contentDescription = null,
                contentScale = ContentScale.Fit,
                modifier = Modifier
                    .fillMaxSize()
                    .graphicsLayer {
                        scaleX = skala
                        scaleY = skala
                        translationX = geserX
                        translationY = geserY
                    }
                    // Cubit dua jari untuk zoom; geser satu jari untuk
                    // menggeser gambar yang sudah diperbesar.
                    .pointerInput(berkas) {
                        detectTransformGestures(panZoomLock = false) { _, pan, zoom, _ ->
                            val baru = (skala * zoom).coerceIn(1f, 6f)
                            skala = baru
                            if (baru <= 1f) {
                                geserX = 0f
                                geserY = 0f
                            } else {
                                geserX += pan.x
                                geserY += pan.y
                            }
                        }
                    }
                    // Ketuk tunggal = sembunyikan/tampilkan simbol.
                    // Ketuk dua kali = zoom cepat 2,4x / kembali 1x.
                    .pointerInput(berkas) {
                        detectTapGestures(
                            onTap = { onTap() },
                            onDoubleTap = {
                                if (skala > 1f) {
                                    skala = 1f
                                    geserX = 0f
                                    geserY = 0f
                                } else {
                                    skala = 2.4f
                                }
                            },
                        )
                    },
            )
        }
    }
}

/** Dialog pembuatan polling. */
@Composable
private fun DialogPoll(
    onTutup: () -> Unit,
    onBuat: (String, List<String>, Boolean) -> Unit,
) {
    var tanya by remember { mutableStateOf("") }
    var pilihan by remember { mutableStateOf(listOf("", "")) }
    var banyak by remember { mutableStateOf(false) }

    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Buat polling") },
        text = {
            Column {
                Text("Pertanyaan", style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                Spacer(Modifier.height(6.dp))
                KotakIsian(tanya) { tanya = it }
                Spacer(Modifier.height(12.dp))
                Text("Pilihan", style = MaterialTheme.typography.labelMedium, color = W_TeksKedua)
                pilihan.forEachIndexed { i, isi ->
                    Spacer(Modifier.height(6.dp))
                    KotakIsian(isi) { baru ->
                        pilihan = pilihan.toMutableList().also { it[i] = baru }
                    }
                }
                Spacer(Modifier.height(8.dp))
                TextButton(onClick = { pilihan = pilihan + "" }) { Text("Tambah pilihan") }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Surface(
                        onClick = { banyak = !banyak },
                        color = if (banyak) W_Langit else W_KacaNaik,
                        shape = RoundedCornerShape(6.dp),
                        border = BorderStroke(1.dp, W_KacaTepi),
                        modifier = Modifier.size(20.dp),
                    ) { Box(contentAlignment = Alignment.Center) { if (banyak) Text("✓", color = W_LangitTua) } }
                    Spacer(Modifier.width(8.dp))
                    Text("Boleh pilih lebih dari satu", style = MaterialTheme.typography.bodySmall, color = W_Teks)
                }
            }
        },
        confirmButton = {
            TextButton(onClick = {
                val bersih = pilihan.map { it.trim() }.filter { it.isNotEmpty() }
                if (tanya.isNotBlank() && bersih.size >= 2) onBuat(tanya.trim(), bersih, banyak)
            }) { Text("Buat") }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Batal") } },
    )
}

/**
 * Daftar tujuan untuk meneruskan pesan: SELURUH percakapan digabung
 * dengan seluruh kontak (dedup per JID), lengkap dengan kotak pencarian
 * seperti WhatsApp. Sebelumnya hanya percakapan yang pernah ada yang
 * muncul, jadi kontak yang belum pernah dihubungi tidak bisa dipilih.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun PilihTujuan(
    chats: List<Chat>,
    kontak: List<Kontak> = emptyList(),
    onTutup: () -> Unit,
    onPilih: (String) -> Unit,
) {
    var cari by remember { mutableStateOf("") }
    // Percakapan didahulukan supaya nama yang sudah dipakai di daftar
    // chat menang atas nama buku telepon.
    val tujuan = remember(chats, kontak) {
        (chats.map { it.jid to it.nama } + kontak.map { it.jid to it.nama })
            .filter { it.first.isNotBlank() && it.first != "status@broadcast" }
            .distinctBy { it.first }
            .sortedBy { it.second.ifBlank { nomorRapi(it.first) }.lowercase() }
    }
    val hasil = if (cari.isBlank()) tujuan else tujuan.filter {
        it.second.contains(cari, ignoreCase = true) || nomorRapi(it.first).contains(cari)
    }
    // Layar penuh, bukan lembar bawah: daftar tujuan dan pencariannya
    // harus memakai seluruh tinggi layar supaya nyaman dipilih.
    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Box(Modifier.fillMaxSize()) {
            Latar()
            Column(
                Modifier.fillMaxSize().windowInsetsPadding(
                    WindowInsets.systemBars.union(WindowInsets.displayCutout),
                ),
            ) {
                Row(
                    Modifier.fillMaxWidth().padding(start = 6.dp, end = 12.dp, top = 8.dp, bottom = 4.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    IconButton(onClick = onTutup) {
                        Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Kembali", tint = W_OnLatar)
                    }
                    Text("Teruskan ke", style = MaterialTheme.typography.titleLarge, color = W_OnLatar)
                }
                Surface(
                    color = W_KacaNaik,
                    shape = CircleShape,
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                ) {
                    Row(
                        Modifier.padding(horizontal = 16.dp, vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Icon(
                            Icons.Filled.Search,
                            contentDescription = null,
                            tint = W_TeksRedup,
                            modifier = Modifier.size(18.dp),
                        )
                        Spacer(Modifier.width(8.dp))
                        Box(Modifier.weight(1f)) {
                            if (cari.isEmpty()) {
                                Text("Cari kontak", style = MaterialTheme.typography.bodyMedium, color = W_TeksRedup)
                            }
                            BasicTextField(
                                value = cari,
                                onValueChange = { cari = it },
                                singleLine = true,
                                textStyle = MaterialTheme.typography.bodyMedium.copy(color = W_Teks),
                                cursorBrush = SolidColor(W_Langit),
                                modifier = Modifier.fillMaxWidth(),
                            )
                        }
                    }
                }
                Spacer(Modifier.height(6.dp))
                if (hasil.isEmpty()) {
                    Text(
                        if (cari.isBlank()) "Belum ada tujuan." else "Tidak ada yang cocok.",
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                        modifier = Modifier.padding(horizontal = 20.dp, vertical = 12.dp),
                    )
                } else {
                    LazyColumn(Modifier.weight(1f).fillMaxWidth()) {
                        items(hasil, key = { it.first }) { (jid, nama) ->
                            Row(
                                Modifier
                                    .fillMaxWidth()
                                    .clickable { onPilih(jid) }
                                    .padding(horizontal = 16.dp, vertical = 10.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Avatar(nama = nama.ifEmpty { nomorRapi(jid) }, jid = jid, ukuran = 44.dp)
                                Spacer(Modifier.width(14.dp))
                                Column(Modifier.weight(1f)) {
                                    Text(
                                        nama.ifEmpty { nomorRapi(jid) },
                                        style = MaterialTheme.typography.bodyMedium,
                                        color = W_Teks,
                                        maxLines = 1,
                                        overflow = TextOverflow.Ellipsis,
                                    )
                                    Text(
                                        nomorRapi(jid),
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

/**
 * Lembar kecil untuk orang yang di-tag: identitasnya + jalan pintas ke
 * obrolan pribadinya. Sengaja tidak memuat aksi admin grup — lembar ini
 * tentang ORANGNYA, bukan tentang keanggotaannya.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun LembarSebutan(
    jid: String,
    nama: String,
    foto: String,
    onBukaChat: () -> Unit,
    onTutup: () -> Unit,
) {
    val lembar = rememberModalBottomSheetState()
    val label = nama.ifEmpty { nomorRapi(jid) }
    ModalBottomSheet(onDismissRequest = onTutup, sheetState = lembar) {
        Column(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, bottom = 28.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Avatar(nama = label, jid = jid, ukuran = 48.dp, foto = foto)
                Spacer(Modifier.width(14.dp))
                Column(Modifier.weight(1f)) {
                    Text(
                        label,
                        style = MaterialTheme.typography.titleMedium,
                        color = W_Teks,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                    Text(
                        nomorRapi(jid),
                        style = MaterialTheme.typography.bodySmall,
                        color = W_TeksKedua,
                    )
                }
            }
            Spacer(Modifier.height(12.dp))
            HorizontalDivider(color = W_KacaTepi)
            ItemMenu(ikon = Icons.AutoMirrored.Filled.Send, teks = "Kirim pesan", onClick = onBukaChat)
        }
    }
}

@Composable
private fun ItemMenu(
    ikon: ImageVector,
    teks: String,
    bahaya: Boolean = false,
    onClick: () -> Unit,
) {
    val warna = if (bahaya) W_Bahaya else W_Teks
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .combinedClickable(onClick = onClick)
            .padding(vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(ikon, contentDescription = null, tint = warna, modifier = Modifier.size(22.dp))
        Spacer(Modifier.width(16.dp))
        Text(teks, style = MaterialTheme.typography.bodyLarge, color = warna)
    }
}

// ---------------- Lembar info grup ----------------

/** Tombol aksi kotak terang (ikon di atas, label di bawah), seperti rancangan. */
@Composable
private fun TombolAksiGrup(
    ikon: androidx.compose.ui.graphics.vector.ImageVector,
    label: String,
    modifier: Modifier = Modifier,
    onClick: () -> Unit,
) {
    Surface(
        onClick = onClick,
        shape = RoundedCornerShape(16.dp),
        color = W_KacaNaik,
        contentColor = W_Langit,
        border = BorderStroke(1.dp, W_KacaTepi),
        modifier = modifier,
    ) {
        Column(
            Modifier.padding(vertical = 10.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Icon(ikon, contentDescription = null, modifier = Modifier.size(20.dp))
            Spacer(Modifier.height(4.dp))
            Text(
                label,
                style = MaterialTheme.typography.labelSmall,
                color = W_Teks,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

/**
 * Lembar info grup: nama, deskripsi, pengaturan admin, tautan
 * undangan, dan daftar anggota.
 *
 * Semua tombol di sini hanya MENGIRIM permintaan; hasilnya baru
 * terlihat setelah server membalas dan `MuatInfoGrup` dijalankan
 * ulang. Karena itu tidak ada perubahan lokal yang "ditebak" di
 * layar ini — kalau server menolak (mis. bukan admin), daftar
 * anggota tetap seperti semula dan galatnya muncul di beranda.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun LembarInfoGrup(
    info: InfoGrup,
    onTutup: () -> Unit,
    onUbah: (String, String) -> Unit,
    onUbahPeserta: (String, List<String>) -> Unit,
    onKeluar: () -> Unit,
    mintaGabung: List<MintaGabung> = emptyList(),
    onPutuskanGabung: (List<String>, Boolean) -> Unit = { _, _ -> },
    onBuatUlangTautan: () -> Unit = {},
    // Foto profil anggota: sama seperti gelembung grup, diambil per JID
    // lewat jalur yang sudah ada (GetProfilePictureInfo).
    foto: Map<String, String> = emptyMap(),
    onMuatFoto: (String) -> Unit = {},
    // Membuka chat pribadi dengan anggota ("Kirim pesan").
    onBuka: (String, String) -> Unit = { _, _ -> },
    onCari: () -> Unit = {},
) {
    var ubahNama by remember { mutableStateOf(false) }
    var ubahDeskripsi by remember { mutableStateOf(false) }
    var tambahAnggota by remember { mutableStateOf(false) }
    var konfirmasiKeluar by remember { mutableStateOf(false) }
    var konfirmasiTautan by remember { mutableStateOf(false) }
    var anggotaDipilih by remember { mutableStateOf<AnggotaGrup?>(null) }

    // Layar penuh seperti rancangan: pengaturan grup, tautan undangan,
    // dan daftar anggota butuh seluruh tinggi layar, bukan lembar bawah.
    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Box(Modifier.fillMaxSize()) {
            Latar()
            Column(
                Modifier
                    .fillMaxSize()
                    .windowInsetsPadding(
                        WindowInsets.systemBars.union(WindowInsets.displayCutout),
                    )
                    .verticalScroll(rememberScrollState())
                    .padding(start = 20.dp, end = 20.dp, bottom = 28.dp),
            ) {
                Row(
                    Modifier.fillMaxWidth().padding(vertical = 4.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    IconButton(onClick = onTutup) {
                        Icon(
                            Icons.AutoMirrored.Filled.ArrowBack,
                            contentDescription = "Kembali",
                            tint = W_OnLatar,
                        )
                    }
                    Text("Info Grup", style = MaterialTheme.typography.titleLarge, color = W_OnLatar)
                }
                // Kepala seperti rancangan layar 07: avatar besar di tengah
                // dengan lencana kamera, nama, lalu "Grup · N anggota".
                val ctxGrup = LocalContext.current
                Box(Modifier.fillMaxWidth().padding(top = 6.dp), contentAlignment = Alignment.Center) {
                    Box(
                        Modifier
                            .size(104.dp)
                            .clip(CircleShape)
                            .border(2.dp, W_OnLatar.copy(alpha = 0.55f), CircleShape),
                    ) {
                        Avatar(nama = info.nama, jid = info.jid, ukuran = 104.dp)
                        Box(
                            Modifier
                                .align(Alignment.BottomEnd)
                                .size(32.dp)
                                .clip(CircleShape)
                                .background(W_Langit)
                                .clickable { belumDidukung(ctxGrup, "Ganti foto grup") },
                            contentAlignment = Alignment.Center,
                        ) {
                            Icon(IkonKamera, contentDescription = "Ganti foto grup", tint = W_LangitTua, modifier = Modifier.size(16.dp))
                        }
                    }
                }
                Spacer(Modifier.height(10.dp))
                Text(
                    info.nama.ifEmpty { "Grup" },
                    style = MaterialTheme.typography.titleLarge,
                    color = W_OnLatar,
                    fontWeight = FontWeight.Bold,
                    textAlign = TextAlign.Center,
                    maxLines = 2,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.fillMaxWidth(),
                )
                Text(
                    "Grup · ${info.jumlah} anggota" +
                        if (info.hanyaAdmin) " · hanya admin yang bisa kirim" else "",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_OnLatarRedup,
                    textAlign = TextAlign.Center,
                    modifier = Modifier.fillMaxWidth(),
                )

                // Empat tombol aksi seperti rancangan. Panggilan suara/video
                // belum ada di bridge, jadi ketukannya menjelaskan itu.
                Row(
                    Modifier.fillMaxWidth().padding(vertical = 12.dp),
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    TombolAksiGrup(IkonTelepon, "Panggilan", Modifier.weight(1f)) {
                        belumDidukung(ctxGrup, "Panggilan grup")
                    }
                    TombolAksiGrup(IkonVideo, "Video", Modifier.weight(1f)) {
                        belumDidukung(ctxGrup, "Panggilan video grup")
                    }
                    if (info.sayaAdmin) {
                        TombolAksiGrup(Icons.Filled.Add, "Tambah", Modifier.weight(1f)) { tambahAnggota = true }
                    }
                    TombolAksiGrup(Icons.Filled.Search, "Cari", Modifier.weight(1f), onCari)
                }

                Spacer(Modifier.height(4.dp))

            // Deskripsi grup.
            Surface(
                color = W_KacaNaik,
                shape = RoundedCornerShape(14.dp),
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.fillMaxWidth(),
            ) {
                Column(Modifier.padding(12.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(
                            "Deskripsi",
                            style = MaterialTheme.typography.bodyMedium,
                            color = W_Teks,
                            fontWeight = FontWeight.SemiBold,
                            modifier = Modifier.weight(1f),
                        )
                        if (info.sayaAdmin) {
                            IconButton(onClick = { ubahDeskripsi = true }) {
                                Icon(
                                    Icons.Filled.Edit,
                                    contentDescription = "Ubah deskripsi",
                                    tint = W_Langit,
                                    modifier = Modifier.size(18.dp),
                                )
                            }
                        }
                    }
                    Text(
                        info.deskripsi.ifEmpty { "Belum ada deskripsi" },
                        style = MaterialTheme.typography.bodyMedium,
                        color = if (info.deskripsi.isEmpty()) W_TeksRedup else W_Teks,
                    )
                }
            }

            // Pengaturan yang hanya bisa diubah admin.
            if (info.sayaAdmin) {
                Spacer(Modifier.height(10.dp))
                Surface(
                    color = W_KacaNaik,
                    shape = RoundedCornerShape(14.dp),
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Column(Modifier.padding(12.dp)) {
                        SaklarBaris(
                            judul = "Hanya admin bisa mengirim",
                            nilai = info.hanyaAdmin,
                        ) { onUbah("hanya-admin", if (it) "1" else "0") }
                        Spacer(Modifier.height(8.dp))
                        SaklarBaris(
                            judul = "Hanya admin bisa mengubah info",
                            nilai = info.terkunci,
                        ) { onUbah("terkunci", if (it) "1" else "0") }
                        Spacer(Modifier.height(8.dp))
                        SaklarBaris(
                            judul = "Ubah nama grup",
                            nilai = false,
                            bukanSaklar = true,
                        ) { ubahNama = true }
                    }
                }
            }

            // Tautan undangan.
            if (info.tautan.isNotEmpty()) {
                Spacer(Modifier.height(10.dp))
                Surface(
                    color = W_KacaNaik,
                    shape = RoundedCornerShape(14.dp),
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Column(Modifier.padding(12.dp)) {
                        Text(
                            "Tautan undangan",
                            style = MaterialTheme.typography.labelMedium,
                            color = W_TeksKedua,
                        )
                        Spacer(Modifier.height(4.dp))
                        Text(
                            info.tautan,
                            style = MaterialTheme.typography.bodySmall,
                            color = W_Langit,
                        )
                        if (info.sayaAdmin) {
                            Spacer(Modifier.height(6.dp))
                            TextButton(onClick = { konfirmasiTautan = true }) {
                                Text("Buat ulang tautan", style = MaterialTheme.typography.labelMedium)
                            }
                        }
                    }
                }
            }

            // Permintaan bergabung (hanya admin yang melihat).
            if (info.sayaAdmin && mintaGabung.isNotEmpty()) {
                Spacer(Modifier.height(10.dp))
                Surface(
                    color = W_KacaNaik,
                    shape = RoundedCornerShape(14.dp),
                    border = BorderStroke(1.dp, W_KacaTepi),
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Column(Modifier.padding(12.dp)) {
                        Text(
                            "Permintaan bergabung (${mintaGabung.size})",
                            style = MaterialTheme.typography.labelMedium,
                            color = W_TeksKedua,
                        )
                        Spacer(Modifier.height(6.dp))
                        mintaGabung.forEach { m ->
                            Row(
                                modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Text(
                                    m.nama.ifEmpty { nomorRapi(m.jid) },
                                    style = MaterialTheme.typography.bodyMedium,
                                    color = W_Teks,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                    modifier = Modifier.weight(1f),
                                )
                                TextButton(onClick = { onPutuskanGabung(listOf(m.jid), false) }) {
                                    Text("Tolak", color = W_Bahaya, style = MaterialTheme.typography.labelMedium)
                                }
                                TextButton(onClick = { onPutuskanGabung(listOf(m.jid), true) }) {
                                    Text("Setujui", style = MaterialTheme.typography.labelMedium)
                                }
                            }
                        }
                    }
                }
            }

            Spacer(Modifier.height(14.dp))

            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(
                    "Anggota",
                    style = MaterialTheme.typography.titleSmall,
                    color = W_Teks,
                    modifier = Modifier.weight(1f),
                )
                if (info.sayaAdmin) {
                    TextButton(onClick = { tambahAnggota = true }) {
                        Text("Tambah", style = MaterialTheme.typography.labelMedium)
                    }
                }
            }

            if (info.anggota.isEmpty()) {
                Text(
                    "Daftar anggota belum termuat. Buka lagi layar ini saat sambungan stabil.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                )
            } else {
                Column(Modifier.fillMaxWidth()) {
                    info.anggota.forEach { a ->
                        // Ambil foto profil anggota seperti WhatsApp: satu
                        // unduhan per anggota, hanya saat barisnya tampil.
                        LaunchedEffect(a.jid) {
                            if (foto[a.jid].isNullOrEmpty()) onMuatFoto(a.jid)
                        }
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .combinedClickable(
                                    onClick = { if (info.sayaAdmin) anggotaDipilih = a },
                                    onLongClick = {},
                                )
                                .padding(vertical = 7.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Avatar(
                                nama = a.nama.ifEmpty { nomorRapi(a.jid) },
                                jid = a.jid,
                                ukuran = 36.dp,
                                foto = foto[a.jid].orEmpty(),
                            )
                            Spacer(Modifier.width(10.dp))
                            Column(Modifier.weight(1f)) {
                                Text(
                                    a.nama.ifEmpty { nomorRapi(a.jid) } +
                                        if (a.dariSaya) " (kamu)" else "",
                                    style = MaterialTheme.typography.bodyMedium,
                                    color = W_Teks,
                                    maxLines = 1,
                                    overflow = TextOverflow.Ellipsis,
                                )
                                if (a.admin) {
                                    Text(
                                        "admin",
                                        style = MaterialTheme.typography.labelSmall,
                                        color = W_Langit,
                                    )
                                }
                            }
                        }
                    }
                }
            }

            Spacer(Modifier.height(10.dp))
            ItemMenu(
                ikon = Icons.AutoMirrored.Filled.ExitToApp,
                teks = "Keluar dari grup",
                bahaya = true,
                onClick = { konfirmasiKeluar = true },
            )
            ItemMenu(ikon = Icons.Filled.Close, teks = "Tutup", onClick = onTutup)
            }
        }
    }

    if (ubahNama) {
        DialogTeks(
            judul = "Ubah nama grup",
            label = "Nama grup (maks 25 karakter)",
            awal = info.nama,
            onTutup = { ubahNama = false },
            onSimpan = { ubahNama = false; onUbah("nama", it) },
        )
    }
    if (ubahDeskripsi) {
        DialogTeks(
            judul = "Ubah deskripsi",
            label = "Deskripsi grup",
            awal = info.deskripsi,
            onTutup = { ubahDeskripsi = false },
            onSimpan = { ubahDeskripsi = false; onUbah("deskripsi", it) },
        )
    }
    if (tambahAnggota) {
        DialogTeks(
            judul = "Tambah anggota",
            label = "Nomor WhatsApp (pisahkan dengan koma)",
            awal = "",
            onTutup = { tambahAnggota = false },
            onSimpan = { isi ->
                tambahAnggota = false
                val daftar = isi.split(',', '\n').map { it.trim() }.filter { it.isNotEmpty() }
                if (daftar.isNotEmpty()) onUbahPeserta("tambah", daftar)
            },
        )
    }
    if (konfirmasiKeluar) {
        AlertDialog(
            onDismissRequest = { konfirmasiKeluar = false },
            title = { Text("Keluar dari grup?") },
            text = { Text("Kamu tidak akan menerima pesan dari grup ini lagi.") },
            confirmButton = {
                TextButton(onClick = { konfirmasiKeluar = false; onKeluar() }) {
                    Text("Keluar", color = W_Bahaya)
                }
            },
            dismissButton = {
                TextButton(onClick = { konfirmasiKeluar = false }) { Text("Batal") }
            },
        )
    }

    if (konfirmasiTautan) {
        AlertDialog(
            onDismissRequest = { konfirmasiTautan = false },
            title = { Text("Buat ulang tautan undangan?") },
            text = {
                Text(
                    "Tautan lama akan berhenti berlaku. Siapa pun yang belum " +
                        "bergabung harus memakai tautan baru.",
                )
            },
            confirmButton = {
                TextButton(onClick = { konfirmasiTautan = false; onBuatUlangTautan() }) {
                    Text("Buat ulang", color = W_Bahaya)
                }
            },
            dismissButton = {
                TextButton(onClick = { konfirmasiTautan = false }) { Text("Batal") }
            },
        )
    }

    anggotaDipilih?.let { a ->
        AlertDialog(
            onDismissRequest = { anggotaDipilih = null },
            title = { Text(a.nama.ifEmpty { nomorRapi(a.jid) }) },
            text = {
                Column {
                    Text(if (a.admin) "Anggota ini admin grup." else "Anggota ini peserta biasa.")
                    Spacer(Modifier.height(12.dp))
                    // Opsi "chat ke nomor tujuan": buka percakapan pribadi
                    // dengan anggota ini.
                    ItemMenu(
                        ikon = IkonChat,
                        teks = "Kirim pesan",
                        onClick = {
                            val n = a.nama.ifEmpty { nomorRapi(a.jid) }
                            anggotaDipilih = null
                            onBuka(a.jid, n)
                        },
                    )
                }
            },
            confirmButton = {
                TextButton(onClick = {
                    anggotaDipilih = null
                    onUbahPeserta(if (a.admin) "turunkan" else "naikkan", listOf(a.jid))
                }) { Text(if (a.admin) "Jadikan peserta" else "Jadikan admin") }
            },
            dismissButton = {
                Row {
                    TextButton(onClick = {
                        anggotaDipilih = null
                        onUbahPeserta("keluarkan", listOf(a.jid))
                    }) { Text("Keluarkan", color = W_Bahaya) }
                    TextButton(onClick = { anggotaDipilih = null }) { Text("Batal") }
                }
            },
        )
    }
}

/**
 * Satu baris pengaturan bergaya saklar.
 *
 * `bukanSaklar = true` membuatnya berperilaku seperti tombol biasa
 * (mis. "Ubah nama grup"), karena beberapa pengaturan butuh dialog,
 * bukan saklar hidup/mati.
 */
@Composable
private fun SaklarBaris(
    judul: String,
    nilai: Boolean,
    bukanSaklar: Boolean = false,
    onUbah: (Boolean) -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .combinedClickable(onClick = { onUbah(!nilai) })
            .padding(vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            judul,
            style = MaterialTheme.typography.bodyMedium,
            color = W_Teks,
            modifier = Modifier.weight(1f),
        )
        if (bukanSaklar) {
            Text("Ubah", style = MaterialTheme.typography.labelMedium, color = W_Langit)
        } else {
            Surface(
                color = if (nilai) W_Langit else W_Kaca,
                shape = CircleShape,
                border = BorderStroke(1.dp, W_KacaTepi),
                modifier = Modifier.size(width = 42.dp, height = 24.dp),
            ) {
                Box(contentAlignment = if (nilai) Alignment.CenterEnd else Alignment.CenterStart) {
                    Box(
                        Modifier
                            .padding(horizontal = 3.dp)
                            .size(18.dp)
                            .clip(CircleShape)
                            .background(if (nilai) W_LangitTua else W_TeksRedup),
                    )
                }
            }
        }
    }
}

// ---------------- Penampil sekali lihat ----------------

/**
 * Penampil isi sekali lihat, LAYAR PENUH seperti gambar biasa.
 * Isinya tidak lagi dibuang saat ditutup, jadi bisa dibuka berkali-kali.
 */
@Composable
private fun SekaliOverlay(s: SekaliTampil, onTutup: () -> Unit) {
    var kontrol by remember(s.id) { mutableStateOf(true) }
    val adaMedia = s.berkas.isNotEmpty()
    Dialog(
        onDismissRequest = onTutup,
        properties = DialogProperties(usePlatformDefaultWidth = false),
    ) {
        Box(
            Modifier.fillMaxSize().background(Color.Black),
            contentAlignment = Alignment.Center,
        ) {
            when {
                adaMedia && s.jenis == "video" ->
                    // Pemutar ber-kendali: ada bilah progres, indikator
                    // detik, dan bisa dijedakan seperti video biasa.
                    PemutarVideoKendali(
                        s.berkas,
                        tampilKontrol = kontrol,
                        onKetuk = { kontrol = !kontrol },
                    )
                adaMedia ->
                    // Sebelumnya gambar sekali-lihat hanya `Image` biasa:
                    // tidak bisa dicubit, tidak bisa diketuk untuk
                    // menyembunyikan simbol. Sekarang memakai pemutar
                    // yang sama dengan foto biasa.
                    GambarZoom(s.berkas) { kontrol = !kontrol }
                else -> if (s.teks.isNotBlank()) {
                    Text(
                        s.teks,
                        color = Color.White,
                        style = MaterialTheme.typography.bodyLarge,
                        modifier = Modifier.padding(24.dp),
                    )
                }
            }

            if (kontrol) {
                Row(
                    Modifier.align(Alignment.TopStart).padding(12.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    // Simbol sekali lihat khas WhatsApp, bukan gembok + teks.
                    Icon(IkonSekali, contentDescription = "Pesan sekali lihat", modifier = Modifier.size(20.dp), tint = Color.White)
                }
                IconButton(
                    onClick = onTutup,
                    modifier = Modifier.align(Alignment.TopEnd).padding(8.dp),
                ) {
                    Icon(Icons.Filled.Close, contentDescription = "Tutup", tint = Color.White)
                }
            }
        }
    }
}

// ---------------- Pembantu ----------------

// ---------------- Pembantu (lihat Pembantu.kt) ----------------

/** Gambar QR dari string memakai ZXing. */
private fun buatQr(teks: String, sisi: Int = 700): ImageBitmap? {
    return try {
        val matriks = MultiFormatWriter().encode(teks, BarcodeFormat.QR_CODE, sisi, sisi)
        val bmp = android.graphics.Bitmap.createBitmap(sisi, sisi, android.graphics.Bitmap.Config.ARGB_8888)
        for (x in 0 until sisi) {
            for (y in 0 until sisi) {
                bmp.setPixel(x, y, if (matriks.get(x, y)) 0xFF000000.toInt() else 0xFFFFFFFF.toInt())
            }
        }
        bmp.asImageBitmap()
    } catch (_: Throwable) {
        null
    }
}
