# VieUnicorn 26

Bahasa pemrograman buatan Indonesia dengan compiler bootstrap berbasis Go dan VM IR portabel (`.uobj`).

> **Status: tahap pengembangan (bootstrap).** Compiler, VM, dan matriks target sudah berjalan, tetapi banyak modul pustaka standar masih parsial dan backend native masih terbatas. Lihat [`docs/RILIS.md`](docs/RILIS.md) untuk catatan rilis.

## Fitur

- **Compiler bootstrap Go** tanpa dependensi pihak ketiga.
- **IR portabel `.uobj`** yang dijalankan oleh VM, dengan `dump-ir` untuk inspeksi.
- **Matriks target** Linux, Android, Windows, macOS, BSD, dan WebAssembly (`unicorn26 targets`).
- **Backend native** Linux x86-64/ARM64 untuk subset cetak teks literal; fitur lain memakai VM.
- **Pustaka standar berbahasa Indonesia** (`standar.*`): teks, larik, peta, berkas, JSON, HTTP/server SSE, waktu, jaringan, dan lainnya (status parsial per modul: `unicorn26 modules`).
- **Native Host ABI C11** dengan capability sandbox (`native/hostabi`).

## Pasang

Binary siap pakai tersedia di [`dist/`](dist) (mis. `unicorn26-android-arm64`) beserta `SHA256SUMS`:

```sh
sha256sum -c SHA256SUMS
chmod +x unicorn26-*
```

## Bangun dari sumber

Butuh Go 1.23+ dan (untuk tes native) compiler C11.

```sh
make build        # build/unicorn26
make test         # tes Go + tes Native Host ABI
make examples     # periksa & jalankan contoh bahasa
make vet          # go vet ./...
```

Semua target: `make help`.

## Pakai

```sh
unicorn26 version
unicorn26 check contoh/halo.un
unicorn26 run contoh/halo.un
unicorn26 build contoh/halo.un -o halo.uobj
unicorn26 run halo.uobj
unicorn26 dump-ir contoh/halo.un
unicorn26 targets
unicorn26 modules
```

Contoh program (Gaya A):

```un
program "Halo"
    cetak "Halo, dunia!"
selesai
akhir
```

Panduan lengkap: [`docs/SINTAKS.md`](docs/SINTAKS.md), [`docs/PUSTAKA.md`](docs/PUSTAKA.md), [`docs/PLATFORM.md`](docs/PLATFORM.md), [`docs/ARSITEKTUR.md`](docs/ARSITEKTUR.md).

## Struktur repositori

| Jalur | Isi |
| --- | --- |
| `cmd/`, `internal/` | Compiler, frontend, IR, runtime Go |
| `native/` | CFIR runner dan Host ABI (C11) |
| `pustaka/` | Manifest dan sumber pustaka standar |
| `bibit/` | Program seed dalam bahasa VieUnicorn |
| `contoh/` | Contoh program |
| `docs/` | Dokumentasi bahasa, platform, arsitektur, rilis |
| `dist/` | Binary rilis dan checksum |
| `tools/` | Skrip Termux dan alat bantu |

## Lisensi

Proyek ini dilisensikan di bawah **GNU GPL v3.0 (only)** - lihat [`LICENSE`](LICENSE).

## Kontribusi

Lihat [`CONTRIBUTING.md`](CONTRIBUTING.md). CI menjalankan `make test`, `make vet`, `make build`, `make examples`, dan `make build-native-runner`.
