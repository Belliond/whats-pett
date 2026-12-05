package com.whatspett.ui.main

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.displayCutout
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.layout.union
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.KeyboardArrowDown
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.whatspett.ui.theme.Aksen
import com.whatspett.ui.theme.ModeTema
import com.whatspett.ui.theme.Tampilan
import com.whatspett.ui.theme.TersimpanTampilan
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_LangitTua
import com.whatspett.ui.theme.W_OnLatar
import com.whatspett.ui.theme.W_OnLatarRedup
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup

/**
 * Layar "Tampilan", mengikuti rancangan: tiga kartu pratinjau tema, lalu
 * satu kartu berisi baris "Warna aksen / Wallpaper / Ukuran teks" dengan
 * nilai sebagai subjudul dan chevron. Setiap perubahan langsung berlaku
 * dan tersimpan, jadi tidak ada tombol "Simpan" yang bisa terlupa.
 */
@Composable
internal fun LayarTampilan(onTutup: () -> Unit) {
    val ctx = LocalContext.current
    BackHandler(enabled = true) { onTutup() }
    // Baris mana yang sedang dibuka (kosong = semua tertutup).
    var buka by remember { mutableStateOf("") }
    val aksen = Aksen[Tampilan.aksen.coerceIn(Aksen.indices)]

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
                    Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Kembali", tint = W_OnLatar)
                }
                Text(
                    "Tampilan",
                    style = MaterialTheme.typography.titleLarge,
                    color = W_OnLatar,
                    fontWeight = FontWeight.Bold,
                )
            }

            Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
                Spacer(Modifier.height(10.dp))
                Row(
                    Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    ModeTema.entries.forEach { m ->
                        KartuTema(
                            mode = m,
                            dipilih = Tampilan.mode == m,
                            modifier = Modifier.weight(1f),
                        ) {
                            Tampilan.mode = m
                            TersimpanTampilan.simpan(ctx)
                        }
                    }
                }

                Spacer(Modifier.height(18.dp))

                KartuSetelan {
                    BarisNilai(
                        judul = "Warna aksen",
                        nilai = aksen.nama,
                        terbuka = buka == "aksen",
                        ikon = { KotakWarna(aksen.terang) },
                    ) {
                        buka = if (buka == "aksen") "" else "aksen"
                    }
                    if (buka == "aksen") {
                        Row(
                            Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, bottom = 12.dp),
                            horizontalArrangement = Arrangement.spacedBy(14.dp),
                        ) {
                            Aksen.forEachIndexed { i, a ->
                                LingkaranAksen(a.nama, a.terang, Tampilan.aksen == i) {
                                    Tampilan.aksen = i
                                    TersimpanTampilan.simpan(ctx)
                                }
                            }
                        }
                    }

                    BarisNilai(
                        judul = "Wallpaper",
                        nilai = if (Tampilan.polos) "Polos" else "Ubah wallpaper chat",
                        terbuka = buka == "wallpaper",
                        ikon = { Icon(IkonGambar, contentDescription = null, tint = W_Langit, modifier = Modifier.size(20.dp)) },
                    ) {
                        buka = if (buka == "wallpaper") "" else "wallpaper"
                    }
                    if (buka == "wallpaper") {
                        Row(
                            Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, bottom = 12.dp),
                            horizontalArrangement = Arrangement.spacedBy(10.dp),
                        ) {
                            PilihanKotak("Lanskap", !Tampilan.polos, Modifier.weight(1f)) {
                                Tampilan.polos = false
                                TersimpanTampilan.simpan(ctx)
                            }
                            PilihanKotak("Polos", Tampilan.polos, Modifier.weight(1f)) {
                                Tampilan.polos = true
                                TersimpanTampilan.simpan(ctx)
                            }
                        }
                    }

                    BarisNilai(
                        judul = "Ukuran teks",
                        nilai = listOf("Kecil", "Sedang", "Besar")[Tampilan.ukuranTeks.coerceIn(0, 2)],
                        terbuka = buka == "teks",
                        ikon = {
                            Text(
                                "Aa",
                                style = MaterialTheme.typography.bodyLarge,
                                color = W_Langit,
                                fontWeight = FontWeight.SemiBold,
                            )
                        },
                    ) {
                        buka = if (buka == "teks") "" else "teks"
                    }
                    if (buka == "teks") {
                        Row(
                            Modifier.fillMaxWidth().padding(start = 16.dp, end = 16.dp, bottom = 12.dp),
                            horizontalArrangement = Arrangement.spacedBy(10.dp),
                        ) {
                            listOf("Kecil", "Sedang", "Besar").forEachIndexed { i, label ->
                                PilihanKotak(label, Tampilan.ukuranTeks == i, Modifier.weight(1f)) {
                                    Tampilan.ukuranTeks = i
                                    TersimpanTampilan.simpan(ctx)
                                }
                            }
                        }
                    }
                }

                Text(
                    "Pilihanmu berlaku untuk seluruh aplikasi dan tersimpan otomatis.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_OnLatarRedup,
                    modifier = Modifier.padding(horizontal = 20.dp, vertical = 16.dp),
                )
            }
        }
    }
}

/** Satu baris "judul + nilai" berikon dengan chevron, seperti rancangan. */
@Composable
private fun BarisNilai(
    judul: String,
    nilai: String,
    terbuka: Boolean,
    ikon: @Composable () -> Unit,
    onKlik: () -> Unit,
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(16.dp))
            .clickable(onClick = onKlik)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.size(28.dp), contentAlignment = Alignment.Center) { ikon() }
        Column(Modifier.weight(1f).padding(start = 14.dp)) {
            Text(
                judul,
                style = MaterialTheme.typography.bodyLarge,
                color = W_Teks,
                fontWeight = FontWeight.SemiBold,
            )
            Text(nilai, style = MaterialTheme.typography.bodySmall, color = W_TeksKedua)
        }
        Icon(
            if (terbuka) Icons.Filled.KeyboardArrowDown else Icons.AutoMirrored.Filled.KeyboardArrowRight,
            contentDescription = null,
            tint = W_TeksRedup,
            modifier = Modifier.size(20.dp),
        )
    }
}

/** Kotak warna kecil sebagai penanda baris (mis. warna aksen aktif). */
@Composable
private fun KotakWarna(warna: Color) {
    Box(Modifier.size(20.dp).clip(RoundedCornerShape(6.dp)).background(warna))
}

/**
 * Kartu pratinjau satu mode tema: bilah atas + dua baris isi + lingkaran
 * penanda di bawah. Label tema berada DI BAWAH kartu, seperti rancangan.
 */
@Composable
private fun KartuTema(mode: ModeTema, dipilih: Boolean, modifier: Modifier = Modifier, onClick: () -> Unit) {
    val gelap = when (mode) {
        ModeTema.TERANG -> false
        ModeTema.GELAP -> true
        ModeTema.SISTEM -> isSystemInDarkTheme()
    }
    val dasar = if (gelap) Color(0xFF1B2438) else Color(0xFFEFF4FC)
    val atas = if (gelap) Color(0xFF2A3651) else Color(0xFFD7E3F6)
    val isi = if (gelap) Color(0xFF3C4A67) else Color(0xFFC2D2EA)

    Column(modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        Box(
            Modifier
                .fillMaxWidth()
                .height(116.dp)
                .clip(RoundedCornerShape(16.dp))
                .background(dasar)
                .border(
                    if (dipilih) 2.dp else 1.dp,
                    if (dipilih) W_Langit else W_KacaTepi,
                    RoundedCornerShape(16.dp),
                )
                .clickable(onClick = onClick),
        ) {
            Box(Modifier.fillMaxWidth().height(20.dp).background(atas))
            Column(Modifier.padding(top = 32.dp, start = 9.dp, end = 9.dp)) {
                Box(Modifier.fillMaxWidth(0.8f).height(7.dp).clip(RoundedCornerShape(4.dp)).background(isi))
                Spacer(Modifier.height(6.dp))
                Box(Modifier.fillMaxWidth(0.55f).height(7.dp).clip(RoundedCornerShape(4.dp)).background(isi))
            }
            // Bilah ketik kecil di kiri-bawah, supaya kartunya terbaca
            // sebagai layar percakapan seperti rancangan.
            Box(
                Modifier
                    .align(Alignment.BottomStart)
                    .padding(start = 9.dp, bottom = 28.dp)
                    .fillMaxWidth(0.46f)
                    .height(9.dp)
                    .clip(RoundedCornerShape(5.dp))
                    .background(isi),
            )
            Box(
                Modifier
                    .align(Alignment.BottomCenter)
                    .padding(bottom = 10.dp)
                    .size(18.dp)
                    .clip(CircleShape)
                    .background(if (dipilih) W_Langit else Color.Transparent)
                    .border(1.5.dp, if (dipilih) W_Langit else isi, CircleShape),
                contentAlignment = Alignment.Center,
            ) {
                if (dipilih) {
                    Icon(
                        Icons.Filled.Check,
                        contentDescription = null,
                        tint = W_LangitTua,
                        modifier = Modifier.size(12.dp),
                    )
                }
            }
        }
        Spacer(Modifier.height(6.dp))
        Text(
            mode.label,
            style = MaterialTheme.typography.bodyMedium,
            color = W_Teks,
            textAlign = TextAlign.Center,
        )
    }
}

@Composable
private fun LingkaranAksen(nama: String, warna: Color, dipilih: Boolean, onClick: () -> Unit) {
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        Box(
            Modifier.size(44.dp).clip(CircleShape).background(warna)
                .border(if (dipilih) 3.dp else 0.dp, W_Teks, CircleShape)
                .clickable(onClick = onClick),
            contentAlignment = Alignment.Center,
        ) {
            if (dipilih) Icon(Icons.Filled.Check, contentDescription = nama, tint = Color.White)
        }
        Spacer(Modifier.height(4.dp))
        Text(
            nama,
            style = MaterialTheme.typography.labelSmall.copy(fontSize = 10.sp),
            color = W_TeksKedua,
        )
    }
}

@Composable
private fun PilihanKotak(label: String, dipilih: Boolean, modifier: Modifier = Modifier, onClick: () -> Unit) {
    Box(
        modifier
            .clip(RoundedCornerShape(12.dp))
            .background(if (dipilih) W_Langit else Color.Transparent)
            .border(if (dipilih) 2.dp else 1.dp, if (dipilih) W_Langit else W_KacaTepi, RoundedCornerShape(12.dp))
            .clickable(onClick = onClick)
            .padding(vertical = 12.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            label,
            style = MaterialTheme.typography.bodyMedium,
            color = if (dipilih) W_LangitTua else W_TeksKedua,
            fontWeight = if (dipilih) FontWeight.SemiBold else FontWeight.Normal,
        )
    }
}
