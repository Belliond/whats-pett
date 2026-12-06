package com.whatspett.ui.main

import androidx.lifecycle.ViewModel
import com.whatspett.bridge.Keadaan
import com.whatspett.bridge.Pesan
import com.whatspett.bridge.Whatspett
import kotlinx.coroutines.flow.StateFlow

class MainScreenViewModel : ViewModel() {

    val keadaan: StateFlow<Keadaan> = Whatspett.keadaan

    /** Percakapan yang harus dibuka setelah ketukan notifikasi. */
    val bukaDiminta: StateFlow<Pair<String, String>?> = Whatspett.bukaDiminta

    fun bukaDimintaSelesai() = Whatspett.bukaDimintaSelesai()

    fun mulai(konteks: android.content.Context) =
        Whatspett.mulai(Whatspett.dataDirAktif(konteks), konteks)

    // ---------------- Akun (multi-nomor) ----------------

    fun akunTersimpan(ctx: android.content.Context) = Whatspett.akunTersimpan(ctx)

    fun akunAktif(ctx: android.content.Context) = Whatspett.akunAktif(ctx)

    fun tambahAkun(ctx: android.content.Context) = Whatspett.tambahAkun(ctx)

    fun hapusAkun(ctx: android.content.Context, nama: String) = Whatspett.hapusAkun(ctx, nama)

    /** Menukar akun aktif lalu menyalakan ulang mesin dengan folder itu. */
    fun gantiAkun(ctx: android.content.Context, nama: String) {
        Whatspett.setAkunAktif(ctx, nama)
        Whatspett.gantiAkun(Whatspett.dataDirAktif(ctx))
    }

    // ---------------- Komunitas ----------------

    fun muatKomunitas() = Whatspett.muatKomunitas()

    // ---------------- Unduh otomatis ----------------

    fun muatUnduhOtomatis() = Whatspett.muatUnduhOtomatis()

    fun setUnduhOtomatis(nilai: String) = Whatspett.setUnduhOtomatis(nilai)

    // ---------------- Pesan terjadwal ----------------

    fun jadwalkan(chat: String, teks: String, waktu: Long) = Whatspett.jadwalkan(chat, teks, waktu)

    fun daftarJadwal() = Whatspett.daftarJadwal()

    fun batalkanJadwal(id: String) = Whatspett.batalkanJadwal(id)

    // ---------------- Siaran ----------------

    /** Mengirim teks yang sama ke beberapa percakapan sekaligus. */
    fun siarkan(jids: List<String>, teks: String) {
        jids.forEach { Whatspett.kirim(it, teks) }
    }

    fun buka(jid: String, judul: String) = Whatspett.buka(jid, judul)

    /** Ambil riwayat yang lebih lama saat daftar pesan digulir ke atas. */
    fun muatPesanLama(jid: String) = Whatspett.muatPesanLama(jid)

    fun tutupPercakapan() = Whatspett.tutupPercakapan()

    fun kirim(jid: String, teks: String, balas: Pesan? = null, edit: Pesan? = null) =
        Whatspett.kirim(jid, teks, balas, edit)

    fun kirimMedia(
        jid: String,
        jenis: String,
        berkas: String,
        teks: String,
        balas: Pesan? = null,
        hd: Boolean = false,
        sekaliLihat: Boolean = false,
    ) =
        Whatspett.kirimMedia(jid, jenis, berkas, teks, balas, hd, sekaliLihat)

    fun kirimLokasi(jid: String, lintang: Double, bujur: Double, teks: String) =
        Whatspett.kirimLokasi(jid, lintang, bujur, teks)

    fun kirimKontak(jid: String, nama: String, nomor: String) =
        Whatspett.kirimKontak(jid, nama, nomor)

    fun teruskan(p: Pesan, keJid: String) = Whatspett.teruskan(p, keJid)

    fun hapusUntukSemua(jid: String, id: String) = Whatspett.hapusUntukSemua(jid, id)

    fun kirimKetik(jid: String, mengetik: Boolean) = Whatspett.kirimKetik(jid, mengetik)

    fun buatPoll(jid: String, pertanyaan: String, pilihan: List<String>, bisaBanyak: Boolean) =
        Whatspett.buatPoll(jid, pertanyaan, pilihan, bisaBanyak)

    fun pilihPoll(jid: String, id: String, indeks: List<Int>) = Whatspett.pilihPoll(jid, id, indeks)

    fun bukaSekaliLihat(jid: String, id: String) = Whatspett.bukaSekaliLihat(jid, id)

    fun tutupSekaliLihat() = Whatspett.tutupSekaliLihat()

    fun bintangi(jid: String, id: String, on: Boolean) = Whatspett.bintangi(jid, id, on)

    fun sematkanPesan(jid: String, id: String, semat: Boolean) = Whatspett.sematkanPesan(jid, id, semat)

    fun eksporChat(jid: String) = Whatspett.eksporChat(jid)

    fun selesaiEkspor() = Whatspett.selesaiEkspor()

    fun hapusChat(jid: String) = Whatspett.hapusChat(jid)

    fun hapusChatBanyak(jids: List<String>) = Whatspett.hapusChatBanyak(jids)

    fun bersihkanChat(jid: String) = Whatspett.bersihkanChat(jid)

    fun reaksi(jid: String, id: String, emoji: String) = Whatspett.reaksi(jid, id, emoji)

    fun buangLokal(jid: String, id: String) = Whatspett.buangLokal(jid, id)

    fun setArsip(jid: String, on: Boolean) = Whatspett.setArsip(jid, on)

    fun setBisu(jid: String, on: Boolean) = Whatspett.setBisu(jid, on)
    fun sematChat(jid: String, on: Boolean) = Whatspett.sematChat(jid, on)

    // ---------------- Grup ----------------

    fun muatInfoGrup(jid: String) = Whatspett.muatInfoGrup(jid)

    fun muatTagGrup(jid: String) = Whatspett.muatTagGrup(jid)

    fun ubahGrup(jid: String, apa: String, nilai: String) = Whatspett.ubahGrup(jid, apa, nilai)

    fun ubahPesertaGrup(jid: String, aksi: String, peserta: List<String>) =
        Whatspett.ubahPesertaGrup(jid, aksi, peserta)

    fun buatGrup(nama: String, peserta: List<String>) = Whatspett.buatGrup(nama, peserta)

    fun keluarGrup(jid: String) = Whatspett.keluarGrup(jid)

    fun gabungGrup(tautan: String) = Whatspett.gabungGrup(tautan)

    fun muatMintaGabung(jid: String) = Whatspett.muatMintaGabung(jid)

    fun putuskanGabung(jid: String, peserta: List<String>, setuju: Boolean) =
        Whatspett.putuskanGabung(jid, peserta, setuju)

    fun buatUlangTautan(jid: String) = Whatspett.buatUlangTautan(jid)

    // ---------------- Privasi ----------------

    fun muatPrivasi() = Whatspett.muatPrivasi()

    fun setPrivasi(kunci: String, nilai: String) = Whatspett.setPrivasi(kunci, nilai)

    // ---------------- Profil & kontak ----------------

    fun muatKontak() = Whatspett.muatKontak()

    fun muatProfil() = Whatspett.muatProfil()

    fun muatFotoOrang(jid: String) = Whatspett.muatFotoOrang(jid)

    /**
     * Unduh berkas media yang belum tersimpan (mis. stiker yang
     * datang lewat riwayat). Tanpa ini, gelembungnya hanya
     * menampilkan tulisan "belum terunduh" tanpa jalan keluar.
     */
    fun unduhMedia(jid: String, id: String) = Whatspett.unduhMedia(jid, id)

    fun simpanKontak(nama: String, nomor: String) = Whatspett.simpanKontak(nama, nomor)

    /**
     * Menyalin nama dari buku telepon HP. WhatsApp menampilkan nama
     * dari sana, jadi tanpa langkah ini nama kontak di sini berbeda
     * dari WhatsApp asli.
     */
    suspend fun imporBukuTelepon(): Boolean = Whatspett.imporBukuTelepon()

    fun ubahNamaKontak(jid: String, nama: String) = Whatspett.ubahNamaKontak(jid, nama)

    fun blokirKontak(jid: String, blokir: Boolean) = Whatspett.blokirKontak(jid, blokir)
    fun muatMedia(jid: String) = Whatspett.muatMedia(jid)
    fun bersihkanMedia() = Whatspett.bersihkanMedia()

    fun sematkanKontak(jid: String, semat: Boolean) = Whatspett.sematkanKontak(jid, semat)

    fun setStatusSaya(teks: String) = Whatspett.setStatusSaya(teks)

    fun setNamaSaya(nama: String) = Whatspett.setNamaSaya(nama)

    /** Meminta HP primer mengunggah potongan riwayat lama. */
    fun mintaRiwayat(chat: String) = Whatspett.mintaRiwayat(chat)

    fun setFotoGrup(jid: String, berkas: String) = Whatspett.setFotoGrup(jid, berkas)

    // ---------------- Pencarian & bintang ----------------

    fun cariPesan(kueri: String) = Whatspett.cariPesan(kueri)

    fun bersihkanCari() = Whatspett.bersihkanCari()

    fun muatBerbintang() = Whatspett.muatBerbintang()
    fun muatStatus() = Whatspett.muatStatus()

    /** Muat riwayat panggilan (tab Panggilan). */
    fun muatPanggilan() = Whatspett.muatPanggilan()

    // ---------------- Status (pembaruan) ----------------

    fun kirimStatusTeks(teks: String, warna: Long, font: Long) =
        Whatspett.kirimStatusTeks(teks, warna, font)

    fun kirimStatusMedia(berkas: String, jenis: String, teks: String) =
        Whatspett.kirimStatusMedia(berkas, jenis, teks)

    fun tandaiStatusDibaca(pengirim: String, id: String) =
        Whatspett.tandaiStatusDibaca(pengirim, id)

    fun balasStatus(pengirim: String, id: String, teks: String) =
        Whatspett.balasStatus(pengirim, id, teks)

    fun reaksiStatus(pengirim: String, id: String, emoji: String) =
        Whatspett.reaksiStatus(pengirim, id, emoji)

    fun hapusStatus(id: String) = Whatspett.hapusStatus(id)
    fun muatPenontonStatus(id: String) = Whatspett.muatPenontonStatus(id)
    fun tutupPenontonStatus() = Whatspett.tutupPenontonStatus()

    // ---------------- Info pesan ----------------

    fun muatInfoPesan(jid: String, id: String) = Whatspett.muatInfoPesan(jid, id)

    fun tutupInfoPesan() = Whatspett.tutupInfoPesan()

    fun cekNomor(nomor: String) = Whatspett.cekNomor(nomor)

    // ---------------- Saluran ----------------

    fun muatSaluran() = Whatspett.muatSaluran()

    fun ikutiSaluran(tautan: String) = Whatspett.ikutiSaluran(tautan)

    fun segarkan() = Whatspett.segarkan()

    fun keluar() = Whatspett.keluar()

    fun bersihkanGalat() = Whatspett.bersihkanGalat()

    fun tampilkanGalat(pesan: String) = Whatspett.tampilkanGalat(pesan)
}
