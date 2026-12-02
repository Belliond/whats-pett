package com.whatspett.ui.status

import android.content.Context
import android.graphics.BitmapFactory
import android.net.Uri
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.MoreVert
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material.icons.filled.Search
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.whatspett.bridge.Pesan
import com.whatspett.bridge.Saluran
import com.whatspett.bridge.Whatspett
import com.whatspett.ui.main.AVATAR_ABU_GELAP
import com.whatspett.ui.main.AVATAR_ABU_TERANG
import com.whatspett.ui.main.AvatarSiluet
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/**
 * Layar "Pembaruan": kartu status horizontal + daftar Saluran.
 * Disusun mengikuti tab Pembaruan WhatsApp; tanpa bilah tab sendiri
 * karena aplikasi sudah punya pil navigasi di luar layar ini.
 */
@Composable
fun Pembaruan(
    status: List<Pesan>,
    saluran: List<Saluran>,
    galatSaluran: String,
    namaSaya: String,
    fotoSaya: String,
    onBuatStatus: () -> Unit,
    onBukaStatus: (List<Pesan>, Int) -> Unit,
    onIkutiSaluran: (String) -> Unit,
    onSegarkanSaluran: () -> Unit,
    modifier: Modifier = Modifier,
    onCari: () -> Unit = {},
    onMenu: () -> Unit = {},
    belumDibacaSaluran: Map<String, Int> = emptyMap(),
    statusSaya: List<Pesan> = emptyList(),
    fotoOrang: Map<String, String> = emptyMap(),
) {
    // kelompok per pengirim; yang belum dilihat tampil lebih dulu.
    val kelompok = remember(status) { kelompokkan(status) }
    // Status sendiri tidak pernah masuk daftar "orang lain": dulu
    // status buatan pengguna ikut tampil sebagai kartu milik orang
    // lain karena daftar ini tidak memisahkan pengirim = diri sendiri.
    val milikSendiri = remember(statusSaya) { statusSaya.sortedBy { it.waktu } }
    var ikut by remember { mutableStateOf(false) }

    LazyColumn(
        modifier.fillMaxSize(),
        contentPadding = PaddingValues(bottom = 96.dp),
    ) {
        item(key = "judul") {
            Row(
                Modifier.fillMaxWidth().padding(start = 20.dp, end = 6.dp, top = 8.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    "Pembaruan",
                    style = MaterialTheme.typography.headlineSmall,
                    color = W_Teks,
                    fontWeight = FontWeight.SemiBold,
                    modifier = Modifier.weight(1f),
                )
                IconButton(onClick = onCari) {
                    Icon(Icons.Filled.Search, contentDescription = "Cari pembaruan", tint = W_TeksKedua)
                }
                IconButton(onClick = onMenu) {
                    Icon(Icons.Filled.MoreVert, contentDescription = "Menu lain", tint = W_TeksKedua)
                }
            }
        }

        item(key = "kartu") {
            LazyRow(
                Modifier.fillMaxWidth().padding(top = 4.dp),
                contentPadding = PaddingValues(horizontal = 14.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                item(key = "tambah") {
                    KartuTambah(namaSaya, fotoSaya, onBuatStatus)
                }
                if (milikSendiri.isNotEmpty()) {
                    item(key = "saya") {
                        val saya = Kelompok(
                            jid = milikSendiri.last().pengirim.ifBlank { milikSendiri.last().chatJid },
                            nama = "Status saya",
                            // Cincin status sendiri tidak pernah hijau:
                            // tidak ada "belum dilihat" untuk status kita.
                            daftar = milikSendiri.map { it.copy(dibaca = true) },
                        )
                        KartuStatus(saya, fotoSaya.ifEmpty { fotoOrang["Status saya"].orEmpty() }) {
                            onBukaStatus(milikSendiri, milikSendiri.indexOfFirst { !it.dibaca }.coerceAtLeast(0))
                        }
                    }
                }
                items(kelompok, key = { it.jid }) { g ->
                    KartuStatus(g, fotoOrang[g.jid] ?: fotoOrang[g.nama].orEmpty()) {
                        // Mulai dari status pertama yang belum dilihat.
                        onBukaStatus(g.daftar, g.daftar.indexOfFirst { !it.dibaca }.coerceAtLeast(0))
                    }
                }
            }
        }

        item(key = "kepala-saluran") {
            Row(
                Modifier.fillMaxWidth().padding(start = 20.dp, end = 6.dp, top = 22.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    "Saluran",
                    style = MaterialTheme.typography.titleMedium,
                    color = W_Teks,
                    modifier = Modifier.weight(1f),
                )
                Text(
                    "Ikuti",
                    style = MaterialTheme.typography.labelLarge,
                    color = W_Langit,
                    modifier = Modifier.clickable { ikut = true }.padding(horizontal = 10.dp, vertical = 6.dp),
                )
                IconButton(onClick = onSegarkanSaluran) {
                    Icon(Icons.Filled.Refresh, contentDescription = "Muat ulang saluran", tint = W_TeksKedua)
                }
            }
        }

        if (galatSaluran.isNotEmpty()) {
            item(key = "galat") {
                Text(
                    galatSaluran,
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                    modifier = Modifier.padding(horizontal = 20.dp, vertical = 8.dp),
                )
            }
        }

        if (saluran.isEmpty()) {
            item(key = "kosong") {
                Text(
                    "Belum mengikuti saluran",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                    modifier = Modifier.padding(horizontal = 20.dp, vertical = 10.dp),
                )
            }
        } else {
            items(saluran, key = { it.jid }) { s ->
                BarisSaluran(s, belumDibacaSaluran[s.jid] ?: 0)
            }
        }
    }

    if (ikut) {
        DialogIkuti(
            onTutup = { ikut = false },
            onSimpan = { ikut = false; onIkutiSaluran(it) },
        )
    }
}

/** Satu orang + seluruh statusnya, urut lama→baru seperti pemutar asli. */
private class Kelompok(
    val jid: String,
    val nama: String,
    val daftar: List<Pesan>,
) {
    val baru: Boolean get() = daftar.any { !it.dibaca }
}

private fun kelompokkan(status: List<Pesan>): List<Kelompok> =
    status.groupBy { it.pengirim.ifBlank { it.chatJid } }
        .map { (jid, isi) ->
            val urut = isi.sortedBy { it.waktu }
            Kelompok(jid, urut.last().nama.ifBlank { namaJid(jid) }, urut)
        }
        .sortedWith(compareByDescending<Kelompok> { it.baru }.thenByDescending { it.daftar.last().waktu })

// ponytail: LID tanpa nama tampil apa adanya, bukan angka mentah.
private fun namaJid(jid: String): String =
    if (jid.endsWith("@lid")) "Kontak tak dikenal" else jid.substringBefore('@')

// ---------------- Kartu status ----------------

@Composable
private fun KartuTambah(namaSaya: String, fotoSaya: String, onKlik: () -> Unit) {
    Box(
        Modifier.width(118.dp).height(210.dp)
            .clip(RoundedCornerShape(16.dp))
            .background(W_KacaNaik)
            .clickable(onClick = onKlik),
    ) {
        Column(
            Modifier.fillMaxSize().padding(12.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
            verticalArrangement = Arrangement.Center,
        ) {
            Box {
                Avatar(namaSaya.ifBlank { "Saya" }, namaSaya, fotoSaya, 68.dp)
                Box(
                    Modifier.align(Alignment.BottomEnd).size(24.dp)
                        .clip(CircleShape).background(Color(0xFF25D366)),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(Icons.Filled.Add, contentDescription = null, tint = Color.White, modifier = Modifier.size(16.dp))
                }
            }
            Spacer(Modifier.height(10.dp))
            Text(
                "Tambah status",
                style = MaterialTheme.typography.labelLarge,
                color = W_Teks,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
    }
}

@Composable
private fun KartuStatus(g: Kelompok, foto: String, onKlik: () -> Unit) {
    // Foto profil status dulu selalu kosong karena kolomnya diisi
    // "" di sini. Kalau kontaknya belum punya foto tersimpan, minta
    // unduhkan sekali — hasilnya mengalir balik lewat k.fotoOrang.
    LaunchedEffect(g.jid, foto) {
        if (foto.isEmpty() && g.jid.isNotBlank() && !g.jid.endsWith("@broadcast")) {
            Whatspett.muatFotoOrang(g.jid)
        }
    }
    val t = g.daftar.last()
    Box(
        Modifier.width(118.dp).height(210.dp)
            .clip(RoundedCornerShape(16.dp))
            .clickable(onClick = onKlik),
    ) {
        LatarKartu(t)

        // Lapisan gelap hanya di bawah supaya nama tetap terbaca.
        Box(
            Modifier.fillMaxSize().background(
                Brush.verticalGradient(
                    listOf(Color.Transparent, Color(0xCC000000), Color(0xF2000000)),
                    startY = 260f,
                ),
            ),
        )

        Column(Modifier.fillMaxSize(), horizontalAlignment = Alignment.CenterHorizontally) {
            Box(Modifier.padding(top = 10.dp), contentAlignment = Alignment.Center) {
                // Cincin status: hijau kalau masih ada yang belum
                // dilihat, putih setelah semuanya dilihat — sama
                // seperti penanda di WhatsApp.
                Box(
                    Modifier.size(34.dp).clip(CircleShape)
                        .background(if (g.baru) Color(0xFF25D366) else Color(0xCCFFFFFF))
                        .padding(2.dp),
                ) {
                    Avatar(g.nama, g.jid, foto, 30.dp)
                }
            }
            Spacer(Modifier.weight(1f))
            Text(
                g.nama,
                style = MaterialTheme.typography.labelLarge,
                color = Color.White,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
                textAlign = TextAlign.Start,
                modifier = Modifier.fillMaxWidth().padding(start = 8.dp, end = 8.dp, bottom = 8.dp),
            )
        }
    }
}

/** Isi kartu: gambar status kalau ada, selain itu gradasi + teks. */
@Composable
private fun LatarKartu(p: Pesan) {
    val media = p.mediaBerkas
    // LocalContext dibaca di sini, bukan di dalam coroutine: blok
    // produceState bukan komposisi dan tidak bisa memakai CompositionLocal.
    val ctx = LocalContext.current
    val gambar by produceState<ImageBitmap?>(null, media) {
        value = if (media.isEmpty()) null else withContext(Dispatchers.IO) {
            dekodeGambar(ctx, media, 360)
        }
    }
    val bmp = gambar
    when {
        bmp != null -> Image(
            bmp,
            contentDescription = null,
            contentScale = ContentScale.Crop,
            modifier = Modifier.fillMaxSize(),
        )

        p.jenis == "teks" || p.jenis == "sistem" -> {
            val (a, b) = warnaKartu(p.pengirim.ifBlank { p.chatJid })
            Box(
                Modifier.fillMaxSize().background(Brush.linearGradient(listOf(a, b))),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    p.teks.ifBlank { "(status tanpa teks)" },
                    style = MaterialTheme.typography.bodySmall,
                    color = Color.White,
                    textAlign = TextAlign.Center,
                    maxLines = 3,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.padding(10.dp),
                )
            }
        }

        else -> Box(
            Modifier.fillMaxSize().background(W_KacaNaik),
            contentAlignment = Alignment.Center,
        ) {
            Text(
                labelJenis(p.jenis),
                style = MaterialTheme.typography.labelMedium,
                color = W_TeksRedup,
            )
        }
    }
}

// ---------------- Saluran ----------------

@Composable
private fun BarisSaluran(s: Saluran, belum: Int) {
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 18.dp, vertical = 9.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Avatar(s.nama.ifBlank { "Saluran" }, s.jid, "", 46.dp)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                s.nama.ifBlank { "Saluran" },
                style = MaterialTheme.typography.titleSmall,
                color = W_Teks,
                fontWeight = FontWeight.Bold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                s.deskripsi.ifBlank { if (s.pengikut > 0) "${s.pengikut} pengikut" else "" },
                style = MaterialTheme.typography.bodySmall,
                color = W_TeksKedua,
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (belum > 0) {
            Spacer(Modifier.width(8.dp))
            Lencana(belum)
        }
    }
}

@Composable
private fun Lencana(n: Int) {
    Box(
        Modifier.background(Color(0xFF25D366), CircleShape).padding(horizontal = 7.dp, vertical = 2.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            if (n > 99) "99+" else "$n",
            style = MaterialTheme.typography.labelSmall,
            color = Color(0xFF0A101C),
            fontWeight = FontWeight.Bold,
        )
    }
}

@Composable
private fun DialogIkuti(onTutup: () -> Unit, onSimpan: (String) -> Unit) {
    var tautan by remember { mutableStateOf("") }
    AlertDialog(
        onDismissRequest = onTutup,
        title = { Text("Ikuti saluran") },
        text = {
            OutlinedTextField(
                value = tautan,
                onValueChange = { tautan = it },
                label = { Text("Tautan undangan saluran") },
                singleLine = true,
            )
        },
        confirmButton = {
            TextButton(onClick = { if (tautan.isNotBlank()) onSimpan(tautan.trim()) }) { Text("Ikuti") }
        },
        dismissButton = { TextButton(onClick = onTutup) { Text("Batal") } },
    )
}

// ---------------- Avatar & gambar ----------------

// Avatar privat MainScreen tidak bisa dipakai dari paket lain, jadi
// versi kecil ini berdiri sendiri: siluet bawaan + foto bila terbaca.
@Composable
private fun Avatar(nama: String, kunci: String, foto: String, ukuran: Dp) {
    val ctx = LocalContext.current
    val bmp by produceState<ImageBitmap?>(null, foto) {
        value = if (foto.isEmpty()) null else withContext(Dispatchers.IO) { dekodeGambar(ctx, foto, 200) }
    }
    Box(
        Modifier.size(ukuran).clip(CircleShape)
            .background(Brush.linearGradient(listOf(AVATAR_ABU_TERANG, AVATAR_ABU_GELAP))),
        contentAlignment = Alignment.Center,
    ) {
        val g = bmp
        if (g != null) {
            Image(g, contentDescription = null, contentScale = ContentScale.Crop, modifier = Modifier.fillMaxSize())
        } else {
            AvatarSiluet(grup = false)
        }
    }
}

/** Dekode berkas lokal, `file://` atau `content://` lalu kecilkan. */
private fun dekodeGambar(ctx: Context, berkas: String, maksSisi: Int): ImageBitmap? {
    val bmp = runCatching {
        if (berkas.startsWith("content://") || berkas.startsWith("file://")) {
            ctx.contentResolver.openInputStream(Uri.parse(berkas))?.use { BitmapFactory.decodeStream(it) }
        } else {
            BitmapFactory.decodeFile(berkas)
        }
    }.getOrNull() ?: return null
    // ponytail: skala setelah dekode; pindah ke inSampleSize kalau
    // foto besar mulai membuat lambat.
    val sisi = maxOf(bmp.width, bmp.height)
    val pas = if (sisi > maksSisi) {
        android.graphics.Bitmap.createScaledBitmap(
            bmp,
            bmp.width * maksSisi / sisi,
            bmp.height * maksSisi / sisi,
            true,
        ).also { if (it !== bmp) bmp.recycle() }
    } else {
        bmp
    }
    return pas.asImageBitmap()
}

private val PaletKartu = listOf(
    Color(0xFF2A4A72) to Color(0xFF5C8FC2),
    Color(0xFF20455E) to Color(0xFF4C8AA0),
    Color(0xFF3B3462) to Color(0xFF7166A8),
    Color(0xFF1E4A4A) to Color(0xFF4A8F86),
    Color(0xFF4A3352) to Color(0xFF94688C),
)

private fun warnaKartu(kunci: String): Pair<Color, Color> {
    var h = 7
    for (c in kunci) h = (h * 31 + c.code) and 0x7FFFFFFF
    return PaletKartu[h % PaletKartu.size]
}

private fun inisial(nama: String): String {
    val kata = nama.trim().split(" ").filter { it.isNotEmpty() }
    if (kata.isEmpty()) return "?"
    return if (kata.size >= 2) {
        "${kata[0].first().uppercaseChar()}${kata[1].first().uppercaseChar()}"
    } else {
        kata[0].take(2).uppercase()
    }
}

private fun labelJenis(jenis: String): String = when (jenis) {
    "gambar" -> "Gambar"
    "video" -> "Video"
    "ptv" -> "Video bulat"
    "gif" -> "GIF"
    "audio" -> "Suara"
    "dokumen" -> "Dokumen"
    "stiker" -> "Stiker"
    "lokasi" -> "Lokasi"
    else -> "Media"
}