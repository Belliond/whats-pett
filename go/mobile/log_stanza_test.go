package mobile

import (
	"strings"
	"testing"

	waLog "go.mau.fi/whatsmeow/util/log"
)

// Stanza status harus tersalin ke jejak /status — termasuk lewat Sub,
// karena jalur aslinya memakai sub-logger "Recv". Stanza lain tidak
// boleh membanjiri jejak.
func TestLogStanzaMenyalinHanyaStanzaStatus(t *testing.T) {
	b := &Bridge{}
	recv := logStanza{b: b, base: waLog.Noop}.Sub("Recv")
	recv.Debugf("%s", "receipt from=status@broadcast id=ABC")
	recv.Debugf("%s", "receipt from=6281234567890@s.whatsapp.net id=XYZ")

	if len(b.catatan) != 1 {
		t.Fatalf("catatan = %d baris, mau 1: %v", len(b.catatan), b.catatan)
	}
	if !strings.Contains(b.catatan[0], "status@broadcast") {
		t.Fatalf("baris salah tersalin: %q", b.catatan[0])
	}
}
