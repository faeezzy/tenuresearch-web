package app

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math/bits"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ------------------------------- helper -------------------------------------

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func intParam(r *http.Request, name string, def, lo, hi int) int {
	v, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get(name)))
	if err != nil {
		return def
	}
	return max(lo, min(hi, v))
}

type rowJSON struct {
	Index    int     `json:"index"`
	ID       string  `json:"id"`
	Tenure   int     `json:"tenure"`
	Contract string  `json:"contract"`
	Internet string  `json:"internet"`
	Monthly  float64 `json:"monthly"`
	Churn    bool    `json:"churn"`
}

func toRow(i int, c Customer) rowJSON {
	return rowJSON{i, c.ID, c.Tenure, c.Contract, c.Internet, c.Monthly, c.Churn}
}

// -------------------------------- /api/stats --------------------------------

func (a *App) handleStats(w http.ResponseWriter, r *http.Request) {
	churn := 0
	for _, c := range a.sorted {
		if c.Churn {
			churn++
		}
	}
	// histogram tenure per kelompok 9 bulan: 0–8, 9–17, ..., 63–72
	type bin struct {
		Label string `json:"label"`
		Count int    `json:"count"`
	}
	var bins []bin
	for lo := 0; lo <= 63; lo += 9 {
		hi := lo + 8
		if lo == 63 {
			hi = 72
		}
		l, h := RangeIter(a.keys, lo, hi) // histogram pun dihitung pakai binary search
		bins = append(bins, bin{fmt.Sprintf("%d–%d", lo, hi), h - l})
	}
	var sample []rowJSON
	for i := 0; i < 5 && i < len(a.original); i++ {
		sample = append(sample, toRow(i, a.original[i]))
	}
	n := len(a.keys)
	writeJSON(w, map[string]any{
		"total":     n,
		"churn":     churn,
		"minTenure": a.keys[0],
		"maxTenure": a.keys[n-1],
		"steps":     bits.Len(uint(n)), // floor(log2 n) + 1
		"bins":      bins,
		"sample":    sample,
		"file":      a.source,
	})
}

// ------------------------------- /api/search --------------------------------

// Step = satu langkah binary search untuk visualisasi.
type Step struct {
	Lo  int  `json:"lo"`
	Mid int  `json:"mid"`
	Hi  int  `json:"hi"`
	Val int  `json:"val"`
	Go  bool `json:"right"` // true: low = mid+1 (buang kiri), false: high = mid
}

// traceBound mencatat setiap langkah lower bound (upper=false) atau
// upper bound (upper=true). Logikanya sama persis dengan search.go.
func traceBound(a []int, key int, upper bool) (int, []Step) {
	lo, hi := 0, len(a)
	var steps []Step
	for lo < hi {
		mid := lo + (hi-lo)/2
		right := a[mid] < key
		if upper {
			right = a[mid] <= key
		}
		steps = append(steps, Step{lo, mid, hi, a[mid], right})
		if right {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, steps
}

// measure mengukur rata-rata waktu satu pencarian rentang (lower + upper).
// Satu pencarian terlalu cepat untuk diukur sekali (puluhan ns), jadi
// diulang berkali-kali lalu total waktunya dibagi jumlah ulangan.
func measure(f rangeFunc, keys []int, lo, hi int) float64 {
	const reps = 200_000
	f(keys, lo, hi) // warm-up
	best := 0.0
	for t := 0; t < 3; t++ { // ambil yang tercepat dari 3 percobaan (paling sedikit gangguan OS)
		s := 0
		start := time.Now()
		for i := 0; i < reps; i++ {
			l, h := f(keys, lo, hi)
			s += h - l
		}
		ns := float64(time.Since(start).Nanoseconds()) / reps
		sink += s
		if t == 0 || ns < best {
			best = ns
		}
	}
	return best
}

func (a *App) filtered(lo, hi int, q string) []int {
	q = strings.ToUpper(strings.TrimSpace(q))
	var idx []int
	for i := lo; i < hi; i++ {
		if q == "" || strings.Contains(strings.ToUpper(a.sorted[i].ID), q) {
			idx = append(idx, i)
		}
	}
	return idx
}

func (a *App) handleSearch(w http.ResponseWriter, r *http.Request) {
	tmin := intParam(r, "min", 12, 0, 72)
	tmax := intParam(r, "max", 24, 0, 72)
	if tmin > tmax {
		tmin, tmax = tmax, tmin
	}
	algo := r.URL.Query().Get("algo")
	if algo != "rec" {
		algo = "iter"
	}
	per := intParam(r, "per", 10, 1, 100)
	pg := intParam(r, "page", 1, 1, 1<<30)

	var lo, hi int
	if algo == "rec" {
		lo, hi = RangeRec(a.keys, tmin, tmax)
	} else {
		lo, hi = RangeIter(a.keys, tmin, tmax)
	}
	_, lowerSteps := traceBound(a.keys, tmin, false)
	_, upperSteps := traceBound(a.keys, tmax, true)

	idx := a.filtered(lo, hi, r.URL.Query().Get("q"))
	pages := max(1, (len(idx)+per-1)/per)
	pg = min(pg, pages)
	var rows []rowJSON
	for _, i := range idx[min(len(idx), (pg-1)*per):min(len(idx), pg*per)] {
		rows = append(rows, toRow(i, a.sorted[i]))
	}

	churn := 0
	for i := lo; i < hi; i++ {
		if a.sorted[i].Churn {
			churn++
		}
	}

	writeJSON(w, map[string]any{
		"min": tmin, "max": tmax, "algo": algo,
		"lower": lo, "upper": hi, "count": hi - lo, "churn": churn,
		"iterNs":     measure(RangeIter, a.keys, tmin, tmax),
		"recNs":      measure(RangeRec, a.keys, tmin, tmax),
		"lowerSteps": lowerSteps,
		"upperSteps": upperSteps,
		"n":          len(a.keys),
		"rows":       rows,
		"filtered":   len(idx),
		"page":       pg,
		"pages":      pages,
	})
}

// ----------------------------- /api/export.csv ------------------------------

func (a *App) handleExport(w http.ResponseWriter, r *http.Request) {
	tmin := intParam(r, "min", 12, 0, 72)
	tmax := intParam(r, "max", 24, 0, 72)
	if tmin > tmax {
		tmin, tmax = tmax, tmin
	}
	lo, hi := RangeIter(a.keys, tmin, tmax)
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="pelanggan_tenure_%d-%d.csv"`, tmin, tmax))
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"indeks", "customerID", "tenure", "contract", "internetService", "monthlyCharges", "churn"})
	for _, i := range a.filtered(lo, hi, r.URL.Query().Get("q")) {
		c := a.sorted[i]
		ch := "No"
		if c.Churn {
			ch = "Yes"
		}
		_ = cw.Write([]string{strconv.Itoa(i), c.ID, strconv.Itoa(c.Tenure), c.Contract, c.Internet, strconv.FormatFloat(c.Monthly, 'f', 2, 64), ch})
	}
	cw.Flush()
}

// ----------------------------- /api/benchmark -------------------------------

var benchMu sync.Mutex // satu benchmark pada satu waktu supaya pengukuran adil

func parseSizes(s string) []int {
	var out []int
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == ';' }) {
		f = strings.NewReplacer(".", "", "_", "").Replace(f)
		if v, err := strconv.Atoi(f); err == nil && v >= 1 {
			out = append(out, min(v, 5_000_000)) // batas memori
		}
		if len(out) >= 60 {
			break
		}
	}
	return out
}

// handleBenchmark mengirim hasil satu per satu (NDJSON) supaya progress
// bar di browser bisa bergerak sambil pengukuran berjalan.
func (a *App) handleBenchmark(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	cfg := BenchConfig{Trials: 5, Queries: 20_000, MinTotal: 200_000}
	switch q.Get("algo") {
	case "iter":
		cfg.RunIter = true
	case "rec":
		cfg.RunRec = true
	default:
		cfg.RunIter, cfg.RunRec = true, true
	}
	switch q.Get("preset") {
	case "besar":
		cfg.Sizes = presetBesar()
		cfg.Trials = 3
	case "custom":
		cfg.Sizes = parseSizes(q.Get("sizes"))
	default:
		cfg.Sizes = presetTugas()
	}
	if len(cfg.Sizes) == 0 {
		http.Error(w, "daftar n kosong", http.StatusBadRequest)
		return
	}
	if !benchMu.TryLock() {
		http.Error(w, "benchmark lain sedang berjalan, tunggu sebentar", http.StatusConflict)
		return
	}
	defer benchMu.Unlock()

	w.Header().Set("Content-Type", "application/x-ndjson")
	w.Header().Set("Cache-Control", "no-store")
	fl, _ := w.(http.Flusher)
	enc := json.NewEncoder(w)
	_ = enc.Encode(map[string]any{"type": "start", "total": len(cfg.Sizes), "queries": cfg.Queries, "rounds": cfg.MinTotal / cfg.Queries, "trials": cfg.Trials})
	if fl != nil {
		fl.Flush()
	}
	t0 := time.Now()
	for i, n := range cfg.Sizes {
		if r.Context().Err() != nil {
			return // browser ditutup / dibatalkan
		}
		one := cfg
		one.Sizes = []int{n}
		res := RunBenchmark(a.original, one, false)[0]
		_ = enc.Encode(map[string]any{
			"type": "row", "i": i + 1,
			"n": res.N, "iterNs": res.IterNs, "recNs": res.RecNs,
			"iterOK": res.IterOK, "recOK": res.RecOK,
			"steps": res.Steps, "depth": res.Depth, "log2": res.Log2, "matches": res.Matches,
		})
		if fl != nil {
			fl.Flush()
		}
	}
	_ = enc.Encode(map[string]any{"type": "done", "seconds": time.Since(t0).Seconds()})
}

// presetTugas: n = 1, 10, 20, ..., 1000 (preset tugas).
func presetTugas() []int {
	s := []int{1}
	for n := 10; n <= 1000; n += 10 {
		s = append(s, n)
	}
	return s
}

// presetBesar: n = 2^0 ... 2^22 (deret geometris, cocok untuk O(log n)).
func presetBesar() []int {
	var s []int
	for k := 0; k <= 22; k++ {
		s = append(s, 1<<k)
	}
	return s
}
