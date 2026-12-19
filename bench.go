package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"math/bits"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// Result menyimpan hasil pengukuran untuk satu ukuran input n.
type Result struct {
	N        int
	IterNs   float64 // rata-rata waktu per 1 pencarian rentang (lower+upper), nanodetik
	RecNs    float64
	IterOK   bool
	RecOK    bool
	Steps    float64 // rata-rata iterasi loop (lower bound) versi iteratif
	Depth    int     // kedalaman rekursi maksimum versi rekursif
	Log2     int     // floor(log2 n) + 1 sebagai pembanding teori
	Matches  float64 // rata-rata jumlah pelanggan yang ditemukan per query
	Searches int     // jumlah pencarian yang diukur per percobaan
}

type BenchConfig struct {
	Sizes    []int
	RunIter  bool
	RunRec   bool
	Trials   int  // berapa kali diulang lalu dirata-rata
	Queries  int  // jumlah query berbeda per n
	MinTotal int  // minimal total pencarian per percobaan (agar waktu terukur)
	LogX     bool // sumbu-x grafik skala logaritmik (untuk n geometris 2^k)
}

var sink int // mencegah compiler membuang hasil pencarian

type query struct{ min, max int }

func makeQueries(q int, seed int64) []query {
	rng := rand.New(rand.NewSource(seed))
	out := make([]query, q)
	for i := range out {
		lo := rng.Intn(73)      // tenure 0..72 bulan
		hi := lo + rng.Intn(25) // rentang 0..24 bulan, mis. 12..24
		out[i] = query{lo, hi}
	}
	return out
}

type rangeFunc func(a []int, min, max int) (int, int)

// timeAlgo mengukur total waktu menjalankan semua query sebanyak `rounds`
// putaran. Fungsi algoritma dilewatkan sebagai parameter, sehingga iteratif
// dan rekursif diukur oleh KODE PENGUKUR YANG SAMA PERSIS (adil).
func timeAlgo(f rangeFunc, keys []int, qs []query, rounds int) time.Duration {
	s := 0
	start := time.Now()
	for r := 0; r < rounds; r++ {
		for _, q := range qs {
			l, h := f(keys, q.min, q.max)
			s += h - l
		}
	}
	el := time.Since(start)
	sink += s
	return el
}

// robustMean: urutkan hasil percobaan, buang yang terkecil & terbesar
// (jika >= 5 percobaan), lalu rata-ratakan sisanya.
func robustMean(d []time.Duration) time.Duration {
	c := append([]time.Duration(nil), d...)
	sort.Slice(c, func(i, j int) bool { return c[i] < c[j] })
	if len(c) >= 5 {
		c = c[1 : len(c)-1]
	}
	var s time.Duration
	for _, v := range c {
		s += v
	}
	return s / time.Duration(len(c))
}

// RunBenchmark menjalankan pengukuran untuk setiap n.
func RunBenchmark(base []Customer, cfg BenchConfig, progress bool) []Result {
	var res []Result
	for idx, n := range cfg.Sizes {
		_, keys := GenerateDataset(base, n, 42+int64(n)) // data SAMA utk kedua algoritma
		qs := makeQueries(cfg.Queries, 7+int64(n))       // query SAMA utk kedua algoritma
		rounds := cfg.MinTotal / len(qs)
		if rounds < 1 {
			rounds = 1
		}
		total := rounds * len(qs)

		// warm-up (isi cache CPU, hindari bias percobaan pertama)
		timeAlgo(RangeIter, keys, qs, 1)
		timeAlgo(RangeRec, keys, qs, 1)

		var its, rcs []time.Duration
		for t := 0; t < cfg.Trials; t++ {
			runtime.GC()
			// selang-seling urutan agar tidak ada yang selalu diuntungkan
			if t%2 == 0 {
				if cfg.RunIter {
					its = append(its, timeAlgo(RangeIter, keys, qs, rounds))
				}
				if cfg.RunRec {
					rcs = append(rcs, timeAlgo(RangeRec, keys, qs, rounds))
				}
			} else {
				if cfg.RunRec {
					rcs = append(rcs, timeAlgo(RangeRec, keys, qs, rounds))
				}
				if cfg.RunIter {
					its = append(its, timeAlgo(RangeIter, keys, qs, rounds))
				}
			}
		}
		r := Result{N: n, IterOK: cfg.RunIter, RecOK: cfg.RunRec, Searches: total}
		// rata-rata dari percobaan, dengan nilai ekstrem (gangguan OS/VM)
		// dibuang: pakai rata-rata terpangkas (trimmed mean) di sekitar median.
		if cfg.RunIter {
			r.IterNs = float64(robustMean(its).Nanoseconds()) / float64(total)
		}
		if cfg.RunRec {
			r.RecNs = float64(robustMean(rcs).Nanoseconds()) / float64(total)
		}

		// statistik langkah (teoretis vs aktual)
		var st, found int
		for _, q := range qs {
			_, s := lowerIterCount(keys, q.min)
			st += s
			_, d := lowerRecCount(keys, q.min, 0, len(keys), 1)
			if d > r.Depth {
				r.Depth = d
			}
			l, h := RangeIter(keys, q.min, q.max)
			found += h - l
		}
		r.Steps = float64(st) / float64(len(qs))
		r.Matches = float64(found) / float64(len(qs))
		r.Log2 = bits.Len(uint(n)) // floor(log2 n)+1
		res = append(res, r)
		if progress {
			fmt.Printf("\r  mengukur... %d/%d (n=%d)        ", idx+1, len(cfg.Sizes), n)
		}
	}
	if progress {
		fmt.Print("\r" + strings.Repeat(" ", 50) + "\r")
	}
	return res
}

// ------------------------------- TABEL --------------------------------------

func PrintTable(res []Result) {
	fmt.Println()
	fmt.Println("  Waktu = rata-rata per 1 pencarian rentang tenure (lower + upper bound)")
	fmt.Println("  ┌──────────┬───────────────┬───────────────┬──────────┬────────┬─────────┬────────────┐")
	fmt.Println("  │    n     │ Iteratif (ns) │ Rekursif (ns) │ Rek/Iter │ Iterasi│ Kedalam.│ ⌊log2 n⌋+1 │")
	fmt.Println("  ├──────────┼───────────────┼───────────────┼──────────┼────────┼─────────┼────────────┤")
	for _, r := range res {
		is, rs, ratio := "-", "-", "-"
		if r.IterOK {
			is = fmt.Sprintf("%.2f", r.IterNs)
		}
		if r.RecOK {
			rs = fmt.Sprintf("%.2f", r.RecNs)
		}
		if r.IterOK && r.RecOK && r.IterNs > 0 {
			ratio = fmt.Sprintf("%.2fx", r.RecNs/r.IterNs)
		}
		fmt.Printf("  │ %8d │ %13s │ %13s │ %8s │ %6.1f │ %7d │ %10d │\n",
			r.N, is, rs, ratio, r.Steps, r.Depth, r.Log2)
	}
	fmt.Println("  └──────────┴───────────────┴───────────────┴──────────┴────────┴─────────┴────────────┘")
	fmt.Println("  Iterasi  = rata-rata putaran loop versi iteratif (lower bound)")
	fmt.Println("  Kedalam. = kedalaman rekursi maksimum versi rekursif (= stack frame terpakai)")
}

// ------------------------- ANALISIS KECOCOKAN BIG-O --------------------------

// fit y = a + b*f(n) dengan least squares, mengembalikan a, b, R^2.
func fit(res []Result, y func(Result) float64, f func(float64) float64) (a, b, r2 float64) {
	var sx, sy, sxx, sxy float64
	m := float64(len(res))
	for _, r := range res {
		x := f(float64(r.N))
		v := y(r)
		sx += x
		sy += v
		sxx += x * x
		sxy += x * v
	}
	den := m*sxx - sx*sx
	if den == 0 {
		return sy / m, 0, 0
	}
	b = (m*sxy - sx*sy) / den
	a = (sy - b*sx) / m
	mean := sy / m
	var ssr, sst float64
	for _, r := range res {
		v := y(r)
		p := a + b*f(float64(r.N))
		ssr += (v - p) * (v - p)
		sst += (v - mean) * (v - mean)
	}
	if sst == 0 {
		return a, b, 1
	}
	return a, b, 1 - ssr/sst
}

func log2f(x float64) float64 { return math.Log2(x) }
func linf(x float64) float64  { return x }

func PrintFit(res []Result) {
	if len(res) < 3 {
		return
	}
	fmt.Println()
	fmt.Println("  Uji kecocokan dengan Big-O (regresi least squares, R² mendekati 1 = cocok)")
	show := func(name string, ok bool, y func(Result) float64) {
		if !ok {
			return
		}
		a, b, r2l := fit(res, y, log2f)
		_, _, r2n := fit(res, y, linf)
		fmt.Printf("  %-9s T(n) ≈ %.2f + %.2f·log2(n) ns   R²(log n)=%.4f   R²(n)=%.4f\n", name, a, b, r2l, r2n)
	}
	show("Iteratif", res[0].IterOK, func(r Result) float64 { return r.IterNs })
	show("Rekursif", res[0].RecOK, func(r Result) float64 { return r.RecNs })
	_, b, r2 := fit(res, func(r Result) float64 { return r.Steps }, log2f)
	fmt.Printf("  Langkah   iterasi ≈ %.2f·log2(n) + c                      R²(log n)=%.4f\n", b, r2)
	if res[0].IterOK && res[0].RecOK {
		var s float64
		for _, r := range res {
			s += r.RecNs / r.IterNs
		}
		fmt.Printf("  Rata-rata rekursif %.2fx lebih lambat (faktor konstanta, BUKAN beda kelas kompleksitas)\n", s/float64(len(res)))
	}
}

// ---------------------------- GRAFIK ASCII ----------------------------------

// PrintASCIIChart menggambar grafik garis running time vs n di terminal.
func PrintASCIIChart(res []Result, logX bool) {
	const W, H = 64, 18
	if len(res) == 0 {
		return
	}
	minN, maxN := float64(res[0].N), float64(res[len(res)-1].N)
	var maxY float64
	for _, r := range res {
		if r.IterOK && r.IterNs > maxY {
			maxY = r.IterNs
		}
		if r.RecOK && r.RecNs > maxY {
			maxY = r.RecNs
		}
	}
	if maxY == 0 {
		maxY = 1
	}
	maxY *= 1.05
	grid := make([][]rune, H)
	for i := range grid {
		grid[i] = []rune(strings.Repeat(" ", W))
	}
	tx := func(v float64) float64 { return v }
	if logX {
		tx = math.Log2
	}
	px := func(n int) int {
		if maxN == minN {
			return 0
		}
		return int(math.Round((tx(float64(n)) - tx(minN)) / (tx(maxN) - tx(minN)) * float64(W-1)))
	}
	py := func(v float64) int {
		y := H - 1 - int(math.Round(v/maxY*float64(H-1)))
		if y < 0 {
			y = 0
		}
		return y
	}
	for _, r := range res {
		x := px(r.N)
		if r.IterOK {
			grid[py(r.IterNs)][x] = '*'
		}
		if r.RecOK {
			y := py(r.RecNs)
			if grid[y][x] == '*' {
				grid[y][x] = '#'
			} else {
				grid[y][x] = 'o'
			}
		}
	}
	fmt.Println()
	fmt.Println("  Grafik Running Time (ns per pencarian) vs ukuran input n")
	for i, row := range grid {
		label := "        "
		if i%3 == 0 {
			label = fmt.Sprintf("%7.1f ", maxY*float64(H-1-i)/float64(H-1))
		}
		fmt.Printf("  %s│%s\n", label, string(row))
	}
	fmt.Printf("  %s└%s\n", "        ", strings.Repeat("─", W))
	l, r := fmt.Sprint(res[0].N), fmt.Sprint(res[len(res)-1].N)
	fmt.Printf("  %s %s%s%s\n", "        ", l, strings.Repeat(" ", max(1, W-len(l)-len(r))), r)
	if logX {
		fmt.Println("           n → (sumbu-x skala log2: kurva log n tampak sebagai GARIS LURUS)")
	}
	fmt.Println("           n →        legenda:  * Iteratif   o Rekursif   # bertumpuk")
}

// PrintBarChart: bar horizontal untuk maksimal ~20 baris (disampling merata).
func PrintBarChart(res []Result) {
	const W = 46
	pick := res
	if len(res) > 20 {
		pick = nil
		for i := 0; i < 20; i++ {
			pick = append(pick, res[i*(len(res)-1)/19])
		}
	}
	var maxY float64
	for _, r := range pick {
		maxY = math.Max(maxY, math.Max(r.IterNs, r.RecNs))
	}
	if maxY == 0 {
		return
	}
	fmt.Println()
	fmt.Println("  Bar chart running time (█ Iteratif, ░ Rekursif)")
	for _, r := range pick {
		if r.IterOK {
			fmt.Printf("  %8d │%-*s %.1f\n", r.N, W, strings.Repeat("█", int(r.IterNs/maxY*W)), r.IterNs)
		}
		if r.RecOK {
			lbl := "        "
			if !r.IterOK {
				lbl = fmt.Sprintf("%8d", r.N)
			}
			fmt.Printf("  %s │%-*s %.1f\n", lbl, W, strings.Repeat("░", int(r.RecNs/maxY*W)), r.RecNs)
		}
	}
}

// ------------------------------ EKSPOR --------------------------------------

func ExportCSV(res []Result, path string) error {
	os.MkdirAll(filepath.Dir(path), 0o755)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	w.Write([]string{"n", "iteratif_ns", "rekursif_ns", "rasio_rek_iter", "iterasi_rata2", "kedalaman_rekursi", "floor_log2n_plus1", "pelanggan_ditemukan_rata2", "jumlah_pencarian_per_percobaan"})
	for _, r := range res {
		ratio := ""
		if r.IterOK && r.RecOK && r.IterNs > 0 {
			ratio = fmt.Sprintf("%.4f", r.RecNs/r.IterNs)
		}
		w.Write([]string{
			fmt.Sprint(r.N), fmtOpt(r.IterOK, r.IterNs), fmtOpt(r.RecOK, r.RecNs), ratio,
			fmt.Sprintf("%.3f", r.Steps), fmt.Sprint(r.Depth), fmt.Sprint(r.Log2),
			fmt.Sprintf("%.2f", r.Matches), fmt.Sprint(r.Searches),
		})
	}
	w.Flush()
	return w.Error()
}

func fmtOpt(ok bool, v float64) string {
	if !ok {
		return ""
	}
	return fmt.Sprintf("%.4f", v)
}

// ExportSVG membuat grafik garis (tanpa library eksternal) yang bisa dibuka
// di browser atau dimasukkan ke laporan.
func ExportSVG(res []Result, path string, logX bool) error {
	if len(res) == 0 {
		return nil
	}
	const W, H, L, R, T, B = 900, 520, 80, 30, 50, 70
	pw, ph := float64(W-L-R), float64(H-T-B)
	minN, maxN := float64(res[0].N), float64(res[len(res)-1].N)
	var maxY float64
	for _, r := range res {
		maxY = math.Max(maxY, math.Max(r.IterNs, r.RecNs))
	}
	maxY = niceCeil(maxY * 1.1)
	tx := func(v float64) float64 { return v }
	if logX {
		tx = math.Log2
	}
	X := func(n float64) float64 {
		if maxN == minN {
			return float64(L) + pw/2
		}
		return float64(L) + (tx(n)-tx(minN))/(tx(maxN)-tx(minN))*pw
	}
	Y := func(v float64) float64 { return float64(T) + ph - v/maxY*ph }
	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" font-family="Arial, sans-serif">`+"\n", W, H)
	sb.WriteString(`<rect width="100%" height="100%" fill="white"/>` + "\n")
	fmt.Fprintf(&sb, `<text x="%d" y="28" font-size="18" text-anchor="middle" font-weight="bold">Running Time Binary Search Tenure: Iteratif vs Rekursif</text>`+"\n", W/2)
	for i := 0; i <= 5; i++ {
		v := maxY * float64(i) / 5
		y := Y(v)
		fmt.Fprintf(&sb, `<line x1="%d" y1="%.1f" x2="%d" y2="%.1f" stroke="#e5e5e5"/>`+"\n", L, y, W-R, y)
		fmt.Fprintf(&sb, `<text x="%d" y="%.1f" font-size="12" text-anchor="end">%.1f</text>`+"\n", L-8, y+4, v)
	}
	for i := 0; i <= 5; i++ {
		n := minN + (maxN-minN)*float64(i)/5
		if logX {
			n = math.Round(math.Exp2(tx(minN) + (tx(maxN)-tx(minN))*float64(i)/5))
		}
		x := X(n)
		fmt.Fprintf(&sb, `<text x="%.1f" y="%d" font-size="12" text-anchor="middle">%.0f</text>`+"\n", x, H-B+20, n)
	}
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#333"/>`+"\n", L, H-B, W-R, H-B)
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#333"/>`+"\n", L, T, L, H-B)
	fmt.Fprintf(&sb, `<text x="%d" y="%d" font-size="14" text-anchor="middle">Ukuran input n (jumlah pelanggan)%s</text>`+"\n", L+int(pw/2), H-20, map[bool]string{true: " — skala log2", false: ""}[logX])
	fmt.Fprintf(&sb, `<text x="20" y="%d" font-size="14" text-anchor="middle" transform="rotate(-90 20 %d)">Waktu per pencarian (ns)</text>`+"\n", T+int(ph/2), T+int(ph/2))
	series := func(ok bool, get func(Result) float64, color string) {
		if !ok {
			return
		}
		var pts []string
		for _, r := range res {
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", X(float64(r.N)), Y(get(r))))
		}
		fmt.Fprintf(&sb, `<polyline fill="none" stroke="%s" stroke-width="2" points="%s"/>`+"\n", color, strings.Join(pts, " "))
		if len(res) >= 3 {
			a, b, _ := fit(res, get, log2f)
			var fp []string
			for i := 0; i <= 100; i++ {
				n := minN + (maxN-minN)*float64(i)/100
				if logX {
					n = math.Exp2(tx(minN) + (tx(maxN)-tx(minN))*float64(i)/100)
				}
				if n < 1 {
					n = 1
				}
				fp = append(fp, fmt.Sprintf("%.1f,%.1f", X(n), Y(a+b*math.Log2(n))))
			}
			fmt.Fprintf(&sb, `<polyline fill="none" stroke="%s" stroke-width="1.5" stroke-dasharray="6,4" opacity="0.7" points="%s"/>`+"\n", color, strings.Join(fp, " "))
		}
	}
	series(res[0].IterOK, func(r Result) float64 { return r.IterNs }, "#1f77b4")
	series(res[0].RecOK, func(r Result) float64 { return r.RecNs }, "#d62728")
	lx, ly := W-R-260, T+10
	fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="250" height="62" fill="white" stroke="#ccc"/>`+"\n", lx, ly)
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#1f77b4" stroke-width="2"/><text x="%d" y="%d" font-size="12">Iteratif (terukur)</text>`+"\n", lx+10, ly+18, lx+40, ly+18, lx+48, ly+22)
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#d62728" stroke-width="2"/><text x="%d" y="%d" font-size="12">Rekursif (terukur)</text>`+"\n", lx+10, ly+36, lx+40, ly+36, lx+48, ly+40)
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#777" stroke-dasharray="6,4"/><text x="%d" y="%d" font-size="12">Kurva teori a + b·log2(n)</text>`+"\n", lx+10, ly+54, lx+40, ly+54, lx+48, ly+58)
	sb.WriteString("</svg>\n")
	os.MkdirAll(filepath.Dir(path), 0o755)
	return os.WriteFile(path, []byte(sb.String()), 0o644)
}

func niceCeil(v float64) float64 {
	if v <= 0 {
		return 1
	}
	p := math.Pow(10, math.Floor(math.Log10(v)))
	for _, m := range []float64{1, 2, 2.5, 5, 10} {
		if m*p >= v {
			return m * p
		}
	}
	return 10 * p
}
