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
`search.go` algoritma · `data.go` baca CSV & bangkitkan data n · `bench.go` pengukuran waktu ·
`api.go` endpoint · `main.go` server · `web/templates` halaman · `web/static` CSS & JS · `data/` CSV
