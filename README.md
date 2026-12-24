# TenureSearch

Aplikasi web dan terminal untuk Tugas Besar Analisis Kompleksitas Algoritma, topik 27:
**Binary Search (lower bound & upper bound), iteratif vs rekursif**, pada dataset
Telco Customer Churn (7.043 pelanggan, kunci pencarian = `tenure`).

Backend Go (`net/http`, tanpa library luar), tampilan putih-biru glass dengan maskot Sinyo.
Grafik digambar langsung di browser (SVG), jadi tidak butuh internet selain font Google (opsional).

## Cara menjalankan
```bash
go run .                 # lalu buka http://localhost:8080
go run . -port 9000      # kalau port 8080 dipakai
go run . -terminal       # versi terminal (menu teks), tanpa browser
go run . -auto           # benchmark laporan n = 1, 10, 20, ..., 1000 (hasil ke output/)
go run . -auto -large    # benchmark laporan n = 2^0 ... 2^22
go test ./...            # uji kebenaran binary search vs pencarian linear
```
Butuh Go 1.22+.

## Halaman
| URL | Isi |
|---|---|
| `/` | Beranda + Sinyo (kepala dan mata mengikuti kursor) |
| `/panduan` | Cara pakai 4 langkah |
| `/dashboard` | Ringkasan dataset, histogram tenure, contoh data |
| `/cari` | Cari rentang tenure, visualisasi low/mid/high per langkah, tabel + filter + export CSV |
| `/analisis` | Benchmark iteratif vs rekursif langsung dari browser, grafik, tabel, kesimpulan, unduh CSV/PNG |
| `/teori` | Lower/upper bound, Big-O, rekurens, pseudocode |

## API (JSON)
`/api/stats`, `/api/search?min=12&max=24&algo=iter|rec&page=1&q=`, `/api/export.csv?min=&max=`,
`/api/benchmark?algo=iter|rec|both&preset=tugas|besar|custom&sizes=1,10,100` (stream NDJSON).

## Struktur
| Lokasi | Isi |
|---|---|
| `main.go` | Titik masuk: server web (lokal dan Vercel) atau mode terminal |
| `app/search.go` | Algoritma lower/upper bound, iteratif dan rekursif |
| `app/search_test.go` | Uji kebenaran terhadap pencarian linear |
| `app/data.go` | Baca CSV, urutkan per tenure, bangkitkan data uji ukuran n |
| `app/bench.go` | Pengukuran waktu, tabel, regresi, grafik ASCII, ekspor CSV/SVG |
| `app/terminal.go` | Menu versi terminal |
| `app/api.go`, `app/server.go` | Endpoint JSON dan perakitan server web |
| `app/web/` | Halaman HTML, CSS, JavaScript |
| `app/data/` | CSV Telco Customer Churn (tertanam di program) |
| `hasil/` | Data running time yang dipakai di laporan |

Angka di laporan berasal dari `go run . -auto` (200.000 query berbeda, 9 ulangan per n).
Halaman Analisis di web memakai pengaturan lebih ringan (20.000 query diputar 10 kali, 3–5 ulangan)
supaya cepat selesai, jadi angkanya tidak akan sama persis.

## Deploy ke Vercel (auto-update setiap push)
1. Push folder ini ke repo GitHub.
2. Di vercel.com: **Add New → Project**, pilih repo itu, Framework Preset **Other**, klik **Deploy**.
3. Setelah itu setiap `git push` ke branch `main` otomatis dideploy ulang.

Vercel mendeteksi `main.go` sebagai server Go (tanpa `vercel.json`) dan memberi port lewat env `PORT`, yang dibaca `main.go`.
CSV dan file web sudah tertanam di program, jadi tidak ada file lain yang perlu diunggah.
Catatan: benchmark di Vercel jalan di CPU bersama, jadi angka nanodetiknya lebih berisik daripada di laptop sendiri.
