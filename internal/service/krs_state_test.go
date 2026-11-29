package service

import "testing"

func TestTransisiStatus(t *testing.T) {
	ok := []struct{ dari, aksi, want string }{
		{"DRAFT", AksiAjukan, "DIAJUKAN"},
		{"DIAJUKAN", AksiSetujui, "DISETUJUI_TERKUNCI"},
		{"DIAJUKAN", AksiMintaRevisi, "REVISI"},
		{"REVISI", AksiAjukan, "DIAJUKAN"},
		{"DISETUJUI_TERKUNCI", AksiBukaPerubahan, "MASA_PERUBAHAN"},
		{"MASA_PERUBAHAN", AksiKunciFinal, "TERKUNCI_FINAL"},
	}
	for _, c := range ok {
		got, err := TransisiStatus(c.dari, c.aksi)
		if err != nil || got != c.want {
			t.Errorf("%s + %s = %q, %v; want %q", c.dari, c.aksi, got, err, c.want)
		}
	}

	bad := []struct{ dari, aksi string }{
		{"TERKUNCI_FINAL", AksiAjukan},
		{"DRAFT", AksiSetujui},
		{"DIAJUKAN", AksiAjukan},
	}
	for _, c := range bad {
		if _, err := TransisiStatus(c.dari, c.aksi); err == nil {
			t.Errorf("%s + %s should fail", c.dari, c.aksi)
		}
	}
}
