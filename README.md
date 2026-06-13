# Golang, GORM, & MySQL Timezone Benchmark

![Go Timezone Illustration](docs/illustration_go_timezone.png)

Proyek ini adalah eksperimen untuk menguji behavior *timezone* pada Go (menggunakan GORM) dengan database MySQL, khususnya saat mengolah tipe data waktu (`TIMESTAMP` / `DATETIME`) menggunakan berbagai skenario koneksi dan inisialisasi.

## Latar Belakang

Seringkali terjadi kebingungan saat menyimpan dan menarik data `time.Time` dari database menggunakan GORM. Hal ini sangat dipengaruhi oleh parameter koneksi DSN (`parseTime=true` & `loc=Local`) serta urutan pemanggilan `time.LoadLocation` pada level aplikasi.

Kondisi *environment* pengujian:
- Database dan Host MySQL berjalan di zona waktu **UTC** (`TZ=UTC`).
- Aplikasi Go berjalan dan men-set zona waktu globalnya ke **Asia/Jakarta (UTC+7)**.

## Skenario Uji Coba

Terdapat 3 variasi inisialisasi aplikasi:

### 1. App 1 (Tanpa `loc=Local`)
- **DSN**: Menggunakan `parseTime=true` (tanpa `loc=Local`).
- **Urutan**: `gorm.Open()` dipanggil lebih dulu, baru `time.Local` diatur ke `Asia/Jakarta`.
- **Hasil**: 
  - Saat membaca data, driver MySQL **selalu mengembalikan nilai `time.Time` dalam bentuk UTC**, karena tanpa `loc`, default behavior-nya adalah mengurai (parse) ke UTC.
  - (Catatan: Jika `parseTime=true` sama sekali tidak digunakan, maka GORM akan *error* saat mencoba membaca kolom karena MySQL akan mengembalikan raw string byte `[]uint8` alih-alih `time.Time`).

### 2. App 2 (Inisiasi Terlambat)
- **DSN**: Menggunakan `parseTime=true&loc=Local`.
- **Urutan**: `gorm.Open()` dipanggil **sebelum** `time.Local` diatur ke `Asia/Jakarta`.
- **Hasil**: 
  - Saat `gorm.Open()` berjalan, driver langsung membaca variabel global `time.Local`. Karena `time.Local` saat itu masih bernilai default (UTC), maka parameter `loc=Local` pada DSN dianggap sebagai UTC.
  - Saat membaca data, driver tetap mengembalikan objek `time.Time` dengan zona waktu **UTC**, seolah-olah tidak ada efek dari penggantian zona waktu aplikasi. Ini adalah *pitfall* umum!

### 3. App 3 (Inisiasi Benar)
- **DSN**: Menggunakan `parseTime=true&loc=Local`.
- **Urutan**: `time.Local` diatur ke `Asia/Jakarta` **sebelum** `gorm.Open()` dipanggil.
- **Hasil**: 
  - Driver membaca variabel global `time.Local` yang sudah benar (`Asia/Jakarta`).
  - Saat membaca data dari database, driver dengan pintar me-mapping nilai yang diambil ke dalam `time.Time` lokal yang memuat offset **+07:00**.

## Contoh Perbandingan Data (Sample Output)

Berikut adalah ilustrasi ketika ketiga aplikasi memasukkan data dengan perintah `time.Now()` secara bersamaan (misal: saat jam sistem menunjukkan pukul **20:30:45 WIB** / `UTC+7`), lalu ditarik kembali menggunakan endpoint GET:

| Aplikasi | DSN `loc` | Inisiasi `time.Local` | Input `time.Now()` (Aplikasi) | Data Fisik di Kolom MySQL (Raw) | Hasil Response JSON GET GORM (`Timestamp`) | Nilai Setelah `.Local()` | Status Setup |
|---|---|---|---|---|---|---|---|
| **App 1** | Tidak Ada | Setelah DB | `2026-06-12T20:30:45+07:00` | `2026-06-12 13:30:45` | `2026-06-12T13:30:45Z` (UTC) | `2026-06-12T20:30:45+07:00` | Akurat via `.Local()` |
| **App 2** | `Local` | Setelah DB | `2026-06-12T20:30:45+07:00` | `2026-06-12 13:30:45` | `2026-06-12T13:30:45Z` (UTC) | `2026-06-12T20:30:45+07:00` | Akurat via `.Local()` |
| **App 3** | `Local` | Sebelum DB | `2026-06-12T20:30:45+07:00` | `2026-06-12 20:30:45` | `2026-06-12T20:30:45+07:00` (UTC+7) | `2026-06-12T20:30:45+07:00` | Tampak Benar, Namun Fisik DB Korup |

*(Perhatikan bahwa di App 3, meskipun GORM berhasil me-render JSON dengan format waktu `+07:00`, data yang tersimpan secara fisik di MySQL justru bergeser menjadi jam `20:30:45 (UTC)`!)*

> **Catatan Tambahan:** Skenario pada **App 3** ini sangat cocok digunakan sebagai *workaround* untuk *legacy app* yang sedari awal sudah salah dalam penggunaan tipe data `TIMESTAMP`. Yaitu ketika aplikasi lama sudah terlanjur secara konsisten menulis waktu lokal (`UTC+7`) langsung ke database, padahal tipe kolomnya adalah `TIMESTAMP` (yang seharusnya menerima/menyimpan `UTC`). Dengan setup seperti App 3, GORM dapat "diakali" agar membaca kembali angka mentah tersebut seolah-olah itu adalah waktu lokal (`+07:00`) yang benar.

## Masalah Korupsi Zona Waktu Database (Peringatan Penting)

Meskipun **App 3** sukses melakukan *mapping* di sisi memori Go, skenario penyimpanan (`INSERT`) pada tipe kolom `TIMESTAMP` memiliki kelemahan di skenario ini:

MySQL tipe `TIMESTAMP` murni bertugas mengubah jam lokal menjadi UTC saat penyimpanan, dan mengubahnya kembali berdasarkan zona waktu sesi *database*. 
Karena MySQL-nya berjalan pada sesi **UTC**, maka ketika App 3 mengirim data pukul `20:30:00` (waktu Jakarta), MySQL menerimanya tanpa tahu bahwa itu berasal dari zona waktu +07:00. MySQL secara paksa menyimpannya sebagai `20:30:00 UTC` ke dalam *disk*. Secara fisik, waktu yang tersimpan di disk korup sejauh 7 jam ke masa depan!

## Kesimpulan & Best Practices

Berdasarkan pengujian ini, ada 2 pendekatan yang paling aman jika aplikasi dan database berada di zona waktu yang berbeda:

### Pendekatan 1: Simpan Semua Sebagai UTC (Paling Direkomendasikan)
- **DSN**: Gunakan `parseTime=true&loc=UTC` (atau biarkan default UTC).
- **Go**: Konversikan `time.Now().UTC()` saat menyimpan data.
- **Tipe MySQL**: Gunakan `TIMESTAMP` atau `DATETIME`.
- Saat membaca data untuk di-*render* ke frontend atau bisnis logik, gunakan method eksplicit `.Local()` atau `.In(loc)`. Hal ini menjamin integritas data 100% universal.

### Pendekatan 2: Tetap Menggunakan Format Waktu Lokal Aplikasi
Jika terpaksa ingin database membaca raw data mentah lokal aplikasi (contoh: untuk *reporting/debugging* visual via SQL Client):
- **Go**: Lakukan setup *persis* seperti **App 3** (`time.Local` dipanggil **sebelum** inisiasi DB).
- **Tipe MySQL**: WAJIB menggunakan tipe data **`DATETIME`** (bukan `TIMESTAMP`). Karena `DATETIME` tidak melakukan konversi UTC di belakang layar.
- **Atau (Jika harus pakai TIMESTAMP)**: WAJIB menambahkan sinkronisasi sesi timezone pada DSN (contoh penambahan: `&time_zone=%2B07%3A00`).
