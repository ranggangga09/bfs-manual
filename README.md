# BFS Manual Checkout

Fork pribadi dari [alimsk/bfs](https://github.com/alimsk/bfs), dengan perubahan utama: **program hanya menyiapkan checkout dan tidak mengirim pesanan otomatis**.

## Alur manual-confirmation
Kedua mode (`cmd/bfs` interaktif dan `cmd/bfs-simple`) menjalankan refresh item jika diperlukan, validasi checkout, lalu request persiapan checkout (`CheckoutGetQuick`). Program berhenti sesudah itu.

**Tidak ada pemanggilan `PlaceOrder()` pada kedua mode.** Tahap persiapan bukan jaminan stok atau harga akan tetap tersedia dan bukan berarti pesanan sudah dibuat. Periksa lagi produk/varian, alamat, voucher, ongkir, metode pembayaran, dan total di aplikasi atau situs Shopee. Konfirmasi pesanan dilakukan sendiri hanya jika semuanya benar.

## Build
Butuh Go 1.18 atau lebih baru.

Mode interaktif:
```bash
go build -o bfs ./cmd/bfs
```

Mode simple:
```bash
go build -o bfs-simple ./cmd/bfs-simple
```

Jalankan `./bfs` atau `./bfs-simple`.

Argumen: `-state` untuk file state interaktif, `-f` untuk file cookie mode simple, `-d` untuk jeda sebelum persiapan checkout, dan `-sub` untuk offset waktu flash sale.

Subcommand: `./bfs info "URL_PRODUK"` dan `./bfs version`.

## Keamanan
- Jangan commit file `cookie`, `bfs_state.json`, token, atau kredensial.
- Simpan file cookie hanya di perangkat sendiri dan batasi permission (misalnya `chmod 600 cookie`).
- Jangan kirim cookie/state ke chat, issue, atau log publik.
- Jalankan dengan wajar; fork ini tidak menjamin bebas pembatasan akun.

## Upstream
Kode dasar dibuat oleh [alimsk](https://github.com/alimsk). Lihat [LICENSE](LICENSE) untuk ketentuan penggunaan.
