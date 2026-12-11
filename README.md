# BFS Manual Checkout

Fork dari [alimsk/bfs](https://github.com/alimsk/bfs) dengan fokus pada persiapan checkout yang berhenti sebelum pengiriman pesanan.

> **Penting:** build dari source repository ini. Jangan memakai binary/release upstream jika tujuanmu adalah mode manual, karena binary upstream tidak membawa perubahan fork ini. Saat ini fork ini belum menyediakan release binary sendiri.

## Perilaku mode manual

Mode interaktif (`cmd/bfs`) dan Simple CLI (`cmd/bfs-simple`) menjalankan alur berikut:

1. Mengambil atau me-refresh informasi produk bila diperlukan.
2. Menjalankan validasi checkout.
3. Mengirim request persiapan checkout (`CheckoutGetQuick`).
4. Berhenti tanpa memanggil `PlaceOrder()`.

Program tidak membuat pesanan dan tidak otomatis membuka halaman checkout Shopee. Request persiapan yang berhasil juga bukan jaminan stok, harga, voucher, ongkir, atau ketersediaan checkout tetap valid. Periksa seluruh detail langsung di Shopee dan lakukan konfirmasi sendiri hanya jika sudah benar.

## Fitur dasar

- Tidak menggunakan webdriver atau Selenium.
- Mendukung Linux dan Android melalui Termux jika dibangun untuk platform tersebut.
- Interactive CLI dan Simple CLI.
- Subcommand informasi produk (`info`) dan versi (`version`).

## Build dari source

Membutuhkan Go 1.18 atau lebih baru.

Mode interaktif:

```bash
go build -o bfs ./cmd/bfs
```

Simple CLI:

```bash
go build -o bfs-simple ./cmd/bfs-simple
```

Jalankan:

```bash
./bfs
# atau
./bfs-simple
```

## Penggunaan

Mode interaktif meminta data akun dan pilihan produk melalui CLI. Untuk Simple CLI, siapkan file cookie lokal menggunakan format yang didukung program, lalu jalankan:

```bash
./bfs-simple -f cookie
```

Untuk melihat informasi produk:

```bash
./bfs info "URL_PRODUK"
./bfs-simple info "URL_PRODUK"
```

Untuk melihat versi:

```bash
./bfs version
./bfs-simple version
```

## Argumen CLI

- `-state`: nama file state untuk mode interaktif (default mengikuti konfigurasi program).
- `-f`: file cookie untuk Simple CLI (default: `cookie`).
- `-d`: jeda sebelum request persiapan checkout; bukan interval untuk mengirim order.
- `-sub`: offset waktu flash sale, misalnya `1s`, `500ms`, atau `2m`.

## Keamanan akun

- Jangan commit file `cookie`, file state, token, atau kredensial.
- Simpan cookie hanya di perangkat sendiri dan batasi permission, misalnya `chmod 600 cookie`.
- Jangan mengirim cookie atau file state ke chat, issue, atau log publik.
- Gunakan request secara wajar. Fork ini tidak menjamin akun bebas dari pembatasan Shopee.

## Upstream dan kontribusi

Kode dasar dibuat oleh [alimsk](https://github.com/alimsk). Periksa [LICENSE](LICENSE) untuk ketentuan penggunaan. Kontribusi dan laporan bug dapat diajukan melalui issue atau pull request di repository fork ini.
