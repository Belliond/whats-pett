package mobile

import "testing"

// Laporan tanda terima datang berulang: setiap anggota grup mengirim
// laporan "dibaca" untuk pesan yang sama. Hanya laporan yang benar-benar
// menaikkan status yang boleh dianggap perubahan, karena setiap
// perubahan memicu muat ulang percakapan dan daftar chat.
func TestNaikkanStatusMelaporkanPerubahan(t *testing.T) {
	st := storeUji(t)
	if _, err := st.simpanPesan(Pesan{
		ChatJID: "c", ID: "m1", DariSaya: true, Jenis: "teks", Teks: "hai", Waktu: 1,
	}, false); err != nil {
		t.Fatalf("simpanPesan: %v", err)
	}

	naik, err := st.naikkanStatus("c", "m1", 1)
	if err != nil {
		t.Fatalf("naikkanStatus(1): %v", err)
	}
	if !naik {
		t.Fatal("status 0 -> 1 seharusnya dilaporkan berubah")
	}

	naik, err = st.naikkanStatus("c", "m1", 1)
	if err != nil {
		t.Fatalf("naikkanStatus(1) kedua: %v", err)
	}
	if naik {
		t.Fatal("laporan ulang dengan status sama tidak boleh dianggap berubah")
	}

	naik, err = st.naikkanStatus("c", "m1", 3)
	if err != nil {
		t.Fatalf("naikkanStatus(3): %v", err)
	}
	if !naik {
		t.Fatal("status 1 -> 3 seharusnya dilaporkan berubah")
	}

	naik, err = st.naikkanStatus("c", "m1", 2)
	if err != nil {
		t.Fatalf("naikkanStatus(2): %v", err)
	}
	if naik {
		t.Fatal("status tidak boleh turun dari 3 ke 2")
	}

	naik, err = st.naikkanStatus("c", "tidak-ada", 2)
	if err != nil {
		t.Fatalf("naikkanStatus pesan asing: %v", err)
	}
	if naik {
		t.Fatal("pesan yang tidak ada tidak boleh dilaporkan berubah")
	}
}
