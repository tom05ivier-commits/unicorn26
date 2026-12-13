package runtime

import "testing"

func TestLiteralBulatPresisiSaatJalan(t *testing.T) {
	src := `program "Presisi"
    jika 9007199254740993 - 9007199254740992 bukan 1
        gagal 91
    tutup jika
    jika 9223372036854775807 bukan 9223372036854775806 + 1
        gagal 92
    tutup jika
selesai
`
	if err := runSource(t, src); err != nil {
		t.Fatalf("presisi literal bulat gagal: %v", err)
	}
}
