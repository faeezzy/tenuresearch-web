# TenureSearch (web)

Web lokal untuk Tugas Besar Analisis Kompleksitas Algoritma, topik 27:
**Binary Search (lower bound & upper bound), iteratif vs rekursif**, pada dataset
Telco Customer Churn (7.043 pelanggan, kunci pencarian = `tenure`).

Backend Go (`net/http`, tanpa library luar), tampilan putih-biru glass dengan maskot Sinyo.
Grafik digambar langsung di browser (SVG), jadi tidak butuh internet selain font Google (opsional).

## Cara menjalankan
```bash
go run .                 # lalu buka http://localhost:8080
go run . -port 9000      # kalau port 8080 dipakai
go test .                # uji kebenaran binary search vs pencarian linear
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
`app/` berisi semua kode: `search.go` algoritma · `data.go` baca CSV · `bench.go` pengukuran waktu · `api.go` endpoint · `server.go` rakit handler · `web/` halaman, CSS, JS · `data/` CSV (tertanam). `main.go` server lokal, `api/index.go` fungsi Vercel.
`api.go` endpoint · `main.go` server · `web/templates` halaman · `web/static` CSS & JS · `data/` CSV

## Deploy ke Vercel (auto-update setiap push)
1. Push folder ini ke repo GitHub.
2. Di vercel.com: **Add New → Project**, pilih repo itu, Framework Preset **Other**, klik **Deploy**.
3. Setelah itu setiap `git push` ke branch `main` otomatis dideploy ulang.

`vercel.json` mengarahkan semua URL ke fungsi Go `api/index.go`, yang memakai handler sama dengan server lokal (`app/`).
CSV dan file web sudah tertanam di program, jadi tidak ada file lain yang perlu diunggah.
Catatan: benchmark di Vercel jalan di CPU bersama, jadi angka nanodetiknya lebih berisik daripada di laptop sendiri.
