package app

// ============================================================================
// terminal.go: versi terminal (menu teks) dari aplikasi yang sama.
// Memakai algoritma, data, dan pengukur waktu yang sama dengan versi web.
//
// Jalankan :  go run . -terminal      (menu interaktif)
//             go run . -auto          (benchmark n = 1, 10, 20, ..., 1000)
//             go run . -auto -large   (benchmark n = 2^0 ... 2^22)
// ============================================================================

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

var in = bufio.NewScanner(os.Stdin)

func prompt(msg string) string {
	fmt.Print(msg)
	if !in.Scan() {
		fmt.Println()
		os.Exit(0)
	}
	return strings.TrimSpace(in.Text())
}

func promptInt(msg string, def int) int {
	for {
		s := prompt(msg)
		if s == "" {
			return def
		}
		v, err := strconv.Atoi(strings.ReplaceAll(s, ".", ""))
		if err == nil {
			return v
		}
		fmt.Println("  ⚠ Masukkan angka bulat.")
	}
}

// AutoBenchmark menjalankan benchmark laporan tanpa menu: 200.000 query acak
// berbeda dan 9 ulangan per n, lalu menyimpan CSV dan SVG ke folder output/.
func (a *App) AutoBenchmark(large bool) {
	cfg := BenchConfig{Sizes: presetTugas(), RunIter: true, RunRec: true, Trials: 9, Queries: 200000, MinTotal: 200000}
	name := "tugas"
	if large {
		cfg.Sizes, cfg.LogX, name = presetBesar(), true, "besar"
	}
	runAndReport(a.original, cfg, name)
}

// RunTerminal menampilkan menu utama sampai pengguna memilih keluar.
func (a *App) RunTerminal() {
	for {
		banner(len(a.sorted), a.source)
		fmt.Println("  1. Cari pelanggan berdasarkan rentang tenure  — ITERATIF")
		fmt.Println("  2. Cari pelanggan berdasarkan rentang tenure  — REKURSIF")
		fmt.Println("  3. Analisis running time (pilih algoritma & input size n)")
		fmt.Println("  4. Info dataset & distribusi tenure")
		fmt.Println("  5. Penjelasan algoritma & kompleksitas")
		fmt.Println("  0. Keluar")
		switch prompt("\n  Pilih menu > ") {
		case "1":
			searchMenu(a.sorted, a.keys, false)
		case "2":
			searchMenu(a.sorted, a.keys, true)
		case "3":
			benchMenu(a.original)
		case "4":
			infoMenu(a.sorted, a.keys)
		case "5":
			explain()
		case "0", "q", "Q":
			fmt.Println("  Sampai jumpa! 👋")
			return
		default:
			fmt.Println("  ⚠ Pilihan tidak dikenal.")
		}
		prompt("\n  [Enter] untuk kembali ke menu...")
	}
}

func banner(n int, path string) {
	fmt.Println()
	fmt.Println("  ╔══════════════════════════════════════════════════════════════╗")
	fmt.Println("  ║   BINARY SEARCH TENURE — Telco Customer Churn Analytics      ║")
	fmt.Println("  ║   Tugas Besar AKA: Iteratif vs Rekursif  •  O(log n)         ║")
	fmt.Println("  ╚══════════════════════════════════════════════════════════════╝")
	fmt.Printf("  Dataset: %s (%d pelanggan, sudah diurutkan by tenure)\n\n", path, n)
}

// ------------------------- MENU 1 & 2: PENCARIAN ----------------------------

func searchMenu(cs []Customer, keys []int, recursive bool) {
	name := "ITERATIF"
	if recursive {
		name = "REKURSIF"
	}
	fmt.Printf("\n  — Pencarian %s —  (tenure 0..72 bulan)\n", name)
	lo := promptInt("  Tenure minimum (bulan) [12] : ", 12)
	hi := promptInt("  Tenure maksimum (bulan) [24]: ", 24)
	if lo > hi {
		lo, hi = hi, lo
	}
	var l, r int
	start := time.Now()
	const reps = 100000 // diulang agar waktu nanodetik terbaca stabil
	for i := 0; i < reps; i++ {
		if recursive {
			l, r = RangeRec(keys, lo, hi)
		} else {
			l, r = RangeIter(keys, lo, hi)
		}
	}
	el := time.Since(start)
	_, steps := lowerIterCount(keys, lo)
	_, depth := lowerRecCount(keys, lo, 0, len(keys), 1)

	cnt := r - l
	fmt.Printf("\n  lowerBound(%d) = indeks %d,  upperBound(%d) = indeks %d\n", lo, l, hi, r)
	fmt.Printf("  ➜ Ditemukan %d pelanggan dengan tenure %d–%d bulan (dari %d)\n", cnt, lo, hi, len(keys))
	fmt.Printf("  ➜ Waktu rata-rata: %.1f ns per pencarian (diulang %d kali)\n", float64(el.Nanoseconds())/reps, reps)
	if recursive {
		fmt.Printf("  ➜ Kedalaman rekursi: %d panggilan  (≈ log2(%d) = %.1f)\n", depth, len(keys), log2f(float64(len(keys))))
	} else {
		fmt.Printf("  ➜ Jumlah iterasi loop: %d  (≈ log2(%d) = %.1f)\n", steps, len(keys), log2f(float64(len(keys))))
	}
	if cnt == 0 {
		return
	}
	churn, month := 0, 0.0
	contract := map[string]int{}
	for _, c := range cs[l:r] {
		if c.Churn {
			churn++
		}
		month += c.Monthly
		contract[c.Contract]++
	}
	fmt.Printf("\n  📊 Insight segmen: churn rate %.1f%%, rata-rata tagihan $%.2f/bulan\n", 100*float64(churn)/float64(cnt), month/float64(cnt))
	for _, k := range []string{"Month-to-month", "One year", "Two year"} {
		if contract[k] > 0 {
			fmt.Printf("     • %-15s %5d pelanggan\n", k, contract[k])
		}
	}
	show := 10
	if cnt < show {
		show = cnt
	}
	fmt.Printf("\n  %d pelanggan pertama di rentang ini:\n", show)
	fmt.Println("  ┌────────────┬────────┬────────┬────────────────┬──────────┬───────┐")
	fmt.Println("  │ CustomerID │ Gender │ Tenure │ Contract       │ Monthly$ │ Churn │")
	fmt.Println("  ├────────────┼────────┼────────┼────────────────┼──────────┼───────┤")
	for _, c := range cs[l : l+show] {
		ch := "No"
		if c.Churn {
			ch = "Yes"
		}
		fmt.Printf("  │ %-10s │ %-6s │ %6d │ %-14s │ %8.2f │ %-5s │\n", c.ID, c.Gender, c.Tenure, c.Contract, c.Monthly, ch)
	}
	fmt.Println("  └────────────┴────────┴────────┴────────────────┴──────────┴───────┘")
}

// ------------------------- MENU 3: BENCHMARK --------------------------------

func benchMenu(base []Customer) {
	fmt.Println("\n  — Analisis Running Time —")
	fmt.Println("  Algoritma yang diukur:")
	fmt.Println("    1. Iteratif saja")
	fmt.Println("    2. Rekursif saja")
	fmt.Println("    3. Bandingkan keduanya")
	cfg := BenchConfig{Trials: 5, Queries: 200000, MinTotal: 200000}
	switch prompt("  Pilih [3] > ") {
	case "1":
		cfg.RunIter = true
	case "2":
		cfg.RunRec = true
	default:
		cfg.RunIter, cfg.RunRec = true, true
	}

	fmt.Println("\n  Input size n (data pelanggan dibangkitkan otomatis dari dataset):")
	fmt.Println("    1. Satu nilai n")
	fmt.Println("    2. Rentang n (awal, akhir, langkah)")
	fmt.Println("    3. Preset tugas: 1, 10, 20, ..., 1000")
	fmt.Println("    4. Preset skala besar: 1, 2, 4, ..., 2^22 (≈4,2 juta)")
	choice := prompt("  Pilih [3] > ")
	name := "custom"
	switch choice {
	case "1":
		n := promptInt("  n = ", 1000)
		cfg.Sizes = []int{max(1, n)}
	case "2":
		a := max(1, promptInt("  n awal   [10]  : ", 10))
		b := promptInt("  n akhir  [1000]: ", 1000)
		st := max(1, promptInt("  langkah  [10]  : ", 10))
		for n := a; n <= b; n += st {
			cfg.Sizes = append(cfg.Sizes, n)
		}
		if len(cfg.Sizes) == 0 {
			cfg.Sizes = []int{a}
		}
	case "4":
		cfg.Sizes, cfg.LogX, name = presetBesar(), true, "besar"
	default:
		cfg.Sizes, name = presetTugas(), "tugas"
	}
	cfg.Trials = max(1, promptInt("  Ulangan per n untuk dirata-rata [5]: ", 5))
	if cfg.Sizes[len(cfg.Sizes)-1] > 5_000_000 {
		fmt.Println("  ⚠ n dibatasi maks 5.000.000 agar memori aman.")
		for i := range cfg.Sizes {
			cfg.Sizes[i] = min(cfg.Sizes[i], 5_000_000)
		}
	}
	runAndReport(base, cfg, name)
}

func runAndReport(base []Customer, cfg BenchConfig, name string) {
	fmt.Printf("\n  Mengukur %d ukuran input × %d ulangan × %d pencarian per ulangan...\n", len(cfg.Sizes), cfg.Trials, max(1, cfg.MinTotal/cfg.Queries)*cfg.Queries)
	t0 := time.Now()
	res := RunBenchmark(base, cfg, true)
	fmt.Printf("  Selesai dalam %.1f detik.\n", time.Since(t0).Seconds())
	PrintTable(res)
	PrintFit(res)
	if len(res) > 1 {
		PrintASCIIChart(res, cfg.LogX)
		PrintBarChart(res)
	}
	csvPath := fmt.Sprintf("output/hasil_%s.csv", name)
	svgPath := fmt.Sprintf("output/grafik_%s.svg", name)
	if err := ExportCSV(res, csvPath); err == nil {
		fmt.Println("\n  💾 Tabel disimpan ke", csvPath)
	}
	if len(res) > 1 {
		if err := ExportSVG(res, svgPath, cfg.LogX); err == nil {
			fmt.Println("  🖼  Grafik disimpan ke", svgPath, "(buka di browser)")
		}
	}
}

// ------------------------- MENU 4 & 5: INFO ---------------------------------

func infoMenu(cs []Customer, keys []int) {
	fmt.Printf("\n  Total pelanggan: %d   tenure min %d, max %d bulan\n", len(cs), keys[0], keys[len(keys)-1])
	fmt.Println("  Distribusi tenure (per 6 bulan) — dihitung pakai binary search:")
	for a := 0; a <= 72; a += 6 {
		b := a + 5
		if a == 72 {
			b = 72
		}
		l, r := RangeIter(keys, a, b)
		bar := strings.Repeat("█", (r-l)/40)
		fmt.Printf("   %2d–%2d bln │%-35s %d\n", a, b, bar, r-l)
	}
}

func explain() {
	fmt.Print(`
  BINARY SEARCH pada data yang sudah terurut berdasarkan tenure.
  Setiap langkah membandingkan elemen tengah, lalu membuang setengah data.
  n → n/2 → n/4 → ... → 1   ⇒  banyak langkah ≈ log2(n)

  lowerBound(x) = posisi pertama tenure >= x
  upperBound(x) = posisi pertama tenure >  x
  Pelanggan dengan tenure di [a, b] = indeks [lowerBound(a), upperBound(b))

  ITERATIF : loop while lo < hi           T(n) = O(log n), ruang O(1)
  REKURSIF : T(n) = T(n/2) + c            T(n) = O(log n), ruang O(log n)
             (Master Theorem: a=1, b=2, f(n)=Θ(1) = Θ(n^log_b a) → kasus 2)

  Keduanya SATU kelas kompleksitas. Rekursif lebih lambat dengan faktor
  konstanta karena biaya pemanggilan fungsi (stack frame, parameter,
  return) dan Go tidak melakukan tail-call optimization.
  Kedalaman rekursi hanya ~log2(n) (≈20 untuk 1 juta data) → aman dari
  stack overflow, beda dengan algoritma O(2^n) / rekursi linear.
`)
}
