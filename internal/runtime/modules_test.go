package runtime

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"unicorn26/internal/frontend"
)

func runSource(t *testing.T, src string) error {
	t.Helper()
	tokens, err := frontend.Lex("uji.un", src)
	if err != nil {
		return err
	}
	p, err := frontend.Parse(tokens)
	if err != nil {
		return err
	}
	if err := frontend.Analyze(p); err != nil {
		return err
	}
	return New().Run(p)
}

func TestBersamaSharedDefine(t *testing.T) {
	src := `program "Bersama"
    bersama penghitung = 0
    fungsi tambah(x)
        ubah penghitung = penghitung + x
        kembalikan penghitung
    tutup fungsi
    jika tambah(2) bukan 2
        gagal 91
    tutup jika
    jika tambah(3) bukan 5
        gagal 92
    tutup jika
    fungsi buat_bersama()
        bersama dibuat_di_fungsi = 41
        kembalikan dibuat_di_fungsi + 1
    tutup fungsi
    jika buat_bersama() bukan 42
        gagal 93
    tutup jika
    jika dibuat_di_fungsi bukan 41
        gagal 94
    tutup jika
selesai
akhir
`
	if err := runSource(t, src); err != nil {
		t.Fatalf("program bersama gagal: %v", err)
	}
}

func callBuiltin(t *testing.T, r *Runtime, name string, args ...any) any {
	t.Helper()
	fn := r.builtins[name]
	if fn == nil {
		t.Fatalf("bawaan %q tidak terdaftar", name)
	}
	got, err := fn(args)
	if err != nil {
		t.Fatalf("%s(%v): %v", name, args, err)
	}
	return got
}

func TestNomorProsesDanBerkasEksklusif(t *testing.T) {
	r := New()
	if got := callBuiltin(t, r, "nomor_proses"); got != int64(os.Getpid()) {
		t.Fatalf("nomor_proses = %v, mau %d", got, os.Getpid())
	}
	lock := filepath.Join(t.TempDir(), "sesi.lock")
	if got := callBuiltin(t, r, "buat_berkas_eksklusif", lock); got != int64(1) {
		t.Fatalf("buat pertama = %v, mau 1", got)
	}
	if got := callBuiltin(t, r, "buat_berkas_eksklusif", lock); got != int64(0) {
		t.Fatalf("buat kedua = %v, mau 0", got)
	}
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	if got := callBuiltin(t, r, "buat_berkas_eksklusif", lock); got != int64(1) {
		t.Fatalf("buat setelah hapus = %v, mau 1", got)
	}
}

func TestJalurBuiltins(t *testing.T) {
	r := New()
	tests := []struct {
		name string
		args []any
		want string
	}{
		{"gabung_jalur", []any{"/tmp", "a/b.txt"}, "/tmp/a/b.txt"},
		{"induk_jalur", []any{"/tmp/a/b.txt"}, "/tmp/a"},
		{"nama_dari_jalur", []any{"/tmp/a/b.txt"}, "b.txt"},
		{"akhiran_jalur", []any{"/tmp/a/b.txt"}, ".txt"},
		{"akhiran_jalur", []any{"/tmp/a/b"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := callBuiltin(t, r, tc.name, tc.args...)
			if got != tc.want {
				t.Fatalf("%s(%v) = %v, mau %q", tc.name, tc.args, got, tc.want)
			}
		})
	}
}

func TestDirektoriDanPindahBerkas(t *testing.T) {
	r := New()
	dir := t.TempDir()
	if got := callBuiltin(t, r, "buat_direktori", dir+"/lama"); got != int64(1) {
		t.Fatalf("buat_direktori = %v", got)
	}
	if got := callBuiltin(t, r, "tulis_berkas", dir+"/lama/isi.txt", "halo"); got != int64(1) {
		t.Fatalf("tulis_berkas = %v", got)
	}
	if got := callBuiltin(t, r, "pindah_berkas", dir+"/lama", dir+"/baru"); got != int64(1) {
		t.Fatalf("pindah_berkas = %v", got)
	}
	names := callBuiltin(t, r, "daftar_direktori", dir).([]any)
	if len(names) != 1 || names[0] != "baru" {
		t.Fatalf("daftar_direktori = %v", names)
	}
	if got := callBuiltin(t, r, "baca_berkas", dir+"/baru/isi.txt"); got != "halo" {
		t.Fatalf("baca_berkas setelah pindah = %v", got)
	}
	if got := callBuiltin(t, r, "daftar_direktori", dir+"/tidak-ada").([]any); len(got) != 0 {
		t.Fatalf("daftar_direktori yang tidak ada = %v", got)
	}
}

func TestJSONBuiltins(t *testing.T) {
	r := New()
	doc := `{"type":"response.completed","response":{"id":"resp_9","output":[{"text":"halo"}]},"n":3,"ok":true}`
	tests := []struct {
		name string
		args []any
		want any
	}{
		{"json_sah", []any{doc}, int64(1)},
		{"json_sah", []any{"{bukan}"}, int64(0)},
		{"json_ada", []any{doc, "response.id"}, int64(1)},
		{"json_ada", []any{doc, "response.tidak"}, int64(0)},
		{"json_teks", []any{doc, "type"}, "response.completed"},
		{"json_teks", []any{doc, "response.id"}, "resp_9"},
		{"json_teks", []any{doc, "response.output.0.text"}, "halo"},
		{"json_teks", []any{doc, "tidak"}, ""},
		{"json_angka", []any{doc, "n"}, int64(3)},
		{"json_angka", []any{doc, "tidak"}, int64(0)},
		{"json_ambil", []any{doc, "response.id"}, "resp_9"},
		{"json_panjang", []any{doc, "response.output"}, int64(1)},
		{"json_panjang", []any{doc, "tidak"}, int64(0)},
		{"json_kutip", []any{"baris\n\"kutip\""}, `"baris\n\"kutip\""`},
	}
	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s_%v", tc.name, tc.args), func(t *testing.T) {
			got := callBuiltin(t, r, tc.name, tc.args...)
			if got != tc.want {
				t.Fatalf("%s(%v) = %#v, mau %#v", tc.name, tc.args, got, tc.want)
			}
		})
	}
}

func TestHTTPStreamingBuiltins(t *testing.T) {
	r := New()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Method != http.MethodPost {
			t.Errorf("metode = %s, mau POST", req.Method)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer rahasia" {
			t.Errorf("Authorization = %q", got)
		}
		if got := req.Header.Get("Accept"); got != "text/event-stream" {
			t.Errorf("Accept = %q", got)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, line := range []string{
			`data: {"type":"response.output_text.delta","delta":"Halo"}`,
			``,
			`data: {"type":"response.completed","response":{"id":"resp_1"}}`,
			``,
		} {
			fmt.Fprintln(w, line)
		}
	}))
	defer server.Close()

	handle := callBuiltin(t, r, "http_buka_post", server.URL, `{"input":[]}`, "rahasia")
	if got := callBuiltin(t, r, "http_status", handle); got != int64(200) {
		t.Fatalf("status = %v", got)
	}
	var lines []string
	for callBuiltin(t, r, "http_akhir", handle) == int64(0) {
		lines = append(lines, callBuiltin(t, r, "http_baris", handle).(string))
	}
	if got := callBuiltin(t, r, "http_tutup", handle); got != int64(1) {
		t.Fatalf("http_tutup = %v", got)
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, `"delta":"Halo"`) || !strings.Contains(joined, `"id":"resp_1"`) {
		t.Fatalf("baris SSE tidak lengkap: %q", joined)
	}
}

func TestJaringanBuiltins(t *testing.T) {
	r := New()
	listener := callBuiltin(t, r, "dengar", int64(0))
	port := callBuiltin(t, r, "port_dengar", listener).(int64)
	if port == 0 {
		t.Fatal("port_dengar = 0, mau port acak yang nyata")
	}

	done := make(chan string, 1)
	go func() {
		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		if err != nil {
			done <- err.Error()
			return
		}
		defer conn.Close()
		fmt.Fprint(conn, "ping\n")
		balasan, _ := bufio.NewReader(conn).ReadString('\n')
		done <- balasan
	}()

	koneksi := callBuiltin(t, r, "terima", listener)
	if got := callBuiltin(t, r, "baca_koneksi", koneksi); got != "ping" {
		t.Fatalf("baca_koneksi = %v, mau ping", got)
	}
	if got := callBuiltin(t, r, "kirim_koneksi", koneksi, "halo\n"); got != int64(5) {
		t.Fatalf("kirim_koneksi = %v", got)
	}
	if got := callBuiltin(t, r, "tutup_koneksi", koneksi); got != int64(1) {
		t.Fatalf("tutup_koneksi koneksi = %v", got)
	}
	if got := callBuiltin(t, r, "tutup_koneksi", listener); got != int64(1) {
		t.Fatalf("tutup_koneksi pendengar = %v", got)
	}
	if got := <-done; got != "halo\n" {
		t.Fatalf("balasan klien = %q", got)
	}
}

func TestSambungBuiltin(t *testing.T) {
	r := New()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	done := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			done <- err.Error()
			return
		}
		defer conn.Close()
		baris, _ := bufio.NewReader(conn).ReadString('\n')
		fmt.Fprint(conn, "ok\n")
		done <- baris
	}()

	port := int64(ln.Addr().(*net.TCPAddr).Port)
	handle := callBuiltin(t, r, "sambung", "127.0.0.1", port)
	callBuiltin(t, r, "kirim_koneksi", handle, "ping\n")
	if got := callBuiltin(t, r, "baca_koneksi", handle); got != "ok" {
		t.Fatalf("baca_koneksi = %v", got)
	}
	callBuiltin(t, r, "tutup_koneksi", handle)
	if got := <-done; got != "ping\n" {
		t.Fatalf("server menerima %q", got)
	}
}

func TestHTTPNonStreamingBuiltins(t *testing.T) {
	r := New()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		fmt.Fprint(w, `{"ok":true}`)
	}))
	defer server.Close()

	if got := callBuiltin(t, r, "permintaan_get", server.URL); got != `{"ok":true}` {
		t.Fatalf("permintaan_get = %v", got)
	}
	if got := callBuiltin(t, r, "permintaan_post", server.URL, `{}`, ""); got != `{"ok":true}` {
		t.Fatalf("permintaan_post = %v", got)
	}
}
