# Kontribusi VieUnicorn 26

## Status

Proyek masih tahap pengembangan (bootstrap). Perubahan besar sebaiknya didiskusikan lebih dulu lewat issue sebelum dikirim sebagai pull request.

## Lingkungan

- Go 1.23 atau lebih baru (lihat `go.mod`)
- Compiler C11 (untuk tes Native Host ABI dan CFIR runner)
- `make` dan `git`

## Alur kerja

```sh
git clone <repo> && cd unicorn
make test          # tes Go + Native Host ABI (wajib lulus)
make vet           # go vet (wajib bersih)
make build         # compiler di build/unicorn26
make examples      # contoh bahasa harus berjalan
```

## Aturan kode

- Format Go dengan `gofmt` (`make fmt`).
- Tambahkan tes untuk setiap perubahan perilaku (`go test ./...`).
- Dokumentasi dan pesan pengguna memakai Bahasa Indonesia yang baku.
- Jangan meng-commit artefak build (`build/`), berkas sementara, atau salinan `.bak`.
- Jangan menambahkan dependensi pihak ketiga tanpa diskusi.

## Pull request

1. Satu PR untuk satu perubahan logis.
2. Sertakan ringkasan, alasan, dan cara menguji.
3. Pastikan CI hijau: `make test`, `make vet`, `make build`, `make examples`, `make build-native-runner`.

## Lisensi kontribusi

Dengan mengirim kontribusi, Anda menyetujui kontribusi tersebut dilisensikan di bawah GNU GPL v3.0 (only), sama seperti proyek ini.
