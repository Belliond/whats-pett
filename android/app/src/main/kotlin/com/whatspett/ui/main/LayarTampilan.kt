package com.whatspett.ui.main

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.windowInsetsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Check
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.whatspett.ui.theme.Aksen
import com.whatspett.ui.theme.ModeTema
import com.whatspett.ui.theme.Tampilan
import com.whatspett.ui.theme.TersimpanTampilan
import com.whatspett.ui.theme.W_KacaNaik
import com.whatspett.ui.theme.W_KacaTepi
import com.whatspett.ui.theme.W_Langit
import com.whatspett.ui.theme.W_Teks
import com.whatspett.ui.theme.W_TeksKedua
import com.whatspett.ui.theme.W_TeksRedup

/**
 * Layar "Tampilan": pilih tema (Terang/Gelap/Sistem), warna aksen,
 * ukuran teks, dan wallpaper. Setiap perubahan langsung berlaku dan
 * disimpan, jadi tidak ada tombol "Simpan" yang bisa terlupa.
 */
@Composable
internal fun LayarTampilan(onTutup: () -> Unit) {
    val ctx = LocalContext.current
    BackHandler(enabled = true) { onTutup() }

    Surface(color = W_Padat_alpha(), modifier = Modifier.fillMaxSize()) {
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
                    Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = "Kembali", tint = W_Teks)
                }
                Text("Tampilan", style = MaterialTheme.typography.titleLarge, color = W_Teks)
            }

            Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
                Judul("Tema")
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

                Judul("Warna aksen")
                Row(
                    Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                    horizontalArrangement = Arrangement.spacedBy(14.dp),
                ) {
                    Aksen.forEachIndexed { i, (nama, warna) ->
                        LingkaranAksen(nama, warna.first, Tampilan.aksen == i) {
                            Tampilan.aksen = i
                            TersimpanTampilan.simpan(ctx)
                        }
                    }
                }

                Judul("Ukuran teks")
                Row(
                    Modifier.fillMaxWidth().padding(horizontal = 16.dp),
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    listOf("Kecil", "Sedang", "Besar").forEachIndexed { i, label ->
                        PilihanKotak(label, Tampilan.ukuranTeks == i, Modifier.weight(1f)) {
                            Tampilan.ukuranTeks = i
                            TersimpanTampilan.simpan(ctx)
                        }
                    }
                }
                Text(
                    "Contoh: beginilah tampilan pesan di WhatsPett.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = W_TeksKedua,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 10.dp),
                )

                Judul("Wallpaper")
                Row(
                    Modifier.fillMaxWidth().padding(horizontal = 16.dp),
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
                Text(
                    "Pilihanmu berlaku untuk seluruh aplikasi dan tersimpan otomatis.",
                    style = MaterialTheme.typography.bodySmall,
                    color = W_TeksRedup,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 14.dp),
                )
            }
        }
    }
}

/** Warna dasar layar; sedikit lebih pekat dari kaca supaya terbaca. */
@Composable
private fun W_Padat_alpha(): Color =
    com.whatspett.ui.theme.W_Padat.copy(alpha = 0.96f)

@Composable
private fun Judul(teks: String) {
    Text(
        teks,
        style = MaterialTheme.typography.labelLarge,
        color = W_Langit,
        modifier = Modifier.padding(start = 20.dp, top = 18.dp, bottom = 8.dp),
    )
}

/** Mini pratinjau satu mode tema: bilah atas + dua baris isi. */
@Composable
private fun KartuTema(mode: ModeTema, dipilih: Boolean, modifier: Modifier = Modifier, onClick: () -> Unit) {
    val gelap = when (mode) {
        ModeTema.TERANG -> false
        ModeTema.GELAP -> true
        ModeTema.SISTEM -> androidx.compose.foundation.isSystemInDarkTheme()
    }
    val dasar = if (gelap) Color(0xFF141C2C) else Color(0xFFF3F6FB)
    val atas = if (gelap) Color(0xFF243049) else Color(0xFFDCE6F4)
    val isi = if (gelap) Color(0xFF3A4763) else Color(0xFFC4D3E8)
    val tepi = if (dipilih) W_Langit else W_KacaTepi

    Column(
        modifier
            .clip(RoundedCornerShape(14.dp))
            .background(if (dipilih) W_KacaNaik else Color.Transparent)
            .border(if (dipilih) 2.dp else 1.dp, tepi, RoundedCornerShape(14.dp))
            .clickable(onClick = onClick)
            .padding(8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(
            Modifier.fillMaxWidth().height(58.dp)
                .clip(RoundedCornerShape(8.dp)).background(dasar),
        ) {
            Box(Modifier.fillMaxWidth().height(14.dp).background(atas))
            Column(Modifier.padding(top = 20.dp, start = 6.dp, end = 6.dp)) {
                Box(Modifier.fillMaxWidth(0.75f).height(6.dp).clip(RoundedCornerShape(3.dp)).background(isi))
                Spacer(Modifier.height(5.dp))
                Box(Modifier.fillMaxWidth(0.5f).height(6.dp).clip(RoundedCornerShape(3.dp)).background(isi))
            }
        }
        Spacer(Modifier.height(8.dp))
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(mode.label, style = MaterialTheme.typography.bodySmall, color = W_Teks, fontWeight = FontWeight.Medium)
            if (dipilih) {
                Spacer(Modifier.width(4.dp))
                Icon(Icons.Filled.Check, contentDescription = null, tint = W_Langit, modifier = Modifier.size(14.dp))
            }
        }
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
            if (dipilih) Icon(Icons.Filled.Check, contentDescription = nama, tint = Color(0xFF152238))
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
            .background(if (dipilih) W_KacaNaik else Color.Transparent)
            .border(if (dipilih) 2.dp else 1.dp, if (dipilih) W_Langit else W_KacaTepi, RoundedCornerShape(12.dp))
            .clickable(onClick = onClick)
            .padding(vertical = 12.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            label,
            style = MaterialTheme.typography.bodyMedium,
            color = if (dipilih) W_Teks else W_TeksKedua,
            fontWeight = if (dipilih) FontWeight.SemiBold else FontWeight.Normal,
        )
    }
}
