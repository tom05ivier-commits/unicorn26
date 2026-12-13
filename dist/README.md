# Artefak rilis VieUnicorn 26

Isi direktori ini adalah binary siap pakai dan checksum-nya.

| Berkas | Keterangan |
| --- | --- |
| `unicorn26-android-arm64` | Compiler/VM bootstrap untuk Android ARM64 |
| `vu-cfir-runner` | Native CFIR runner (C11) |
| `native-examples/` | Contoh hasil build native (Linux ARM64 & x86-64) |
| `legacy/` | Arsip bootstrap lama |
| `SHA256SUMS` | Checksum SHA-256 semua binary |

Verifikasi integritas sebelum dipakai:

```sh
sha256sum -c SHA256SUMS
chmod +x unicorn26-* vu-cfir-runner
```

Matriks target lengkap: `unicorn26 targets` (setelah binary dijalankan).
Catatan rilis: [`../docs/RILIS.md`](../docs/RILIS.md).
