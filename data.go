package main

import (
	"encoding/csv"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Customer = satu baris penting dari Telco Customer Churn Dataset.
type Customer struct {
	ID       string
	Gender   string
	Tenure   int // lama berlangganan (bulan) -> KUNCI pencarian
	Contract string
	Internet string
	Monthly  float64
	Churn    bool
}

// LoadCustomers membaca CSV Telco Customer Churn (kolom dicari lewat header,
// jadi tetap jalan walau urutan kolom versi Kaggle sedikit berbeda).
func LoadCustomers(path string) ([]Customer, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("CSV kosong")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF")))] = i
	}
	need := []string{"customerid", "tenure"}
	for _, k := range need {
		if _, ok := col[k]; !ok {
			return nil, fmt.Errorf("kolom %q tidak ditemukan", k)
		}
	}
	get := func(r []string, k string) string {
		if i, ok := col[k]; ok && i < len(r) {
			return strings.TrimSpace(r[i])
		}
		return ""
	}
	var out []Customer
	for _, r := range rows[1:] {
		t, err := strconv.Atoi(get(r, "tenure"))
		if err != nil {
			continue // lewati baris rusak
		}
		m, _ := strconv.ParseFloat(get(r, "monthlycharges"), 64)
		out = append(out, Customer{
			ID: get(r, "customerid"), Gender: get(r, "gender"), Tenure: t,
			Contract: get(r, "contract"), Internet: get(r, "internetservice"),
			Monthly: m, Churn: strings.EqualFold(get(r, "churn"), "yes"),
		})
	}
	return out, nil
}

// SortByTenure mengurutkan pelanggan (stabil) dan mengembalikan slice kunci
// tenure yang sejajar dengan slice pelanggan. Sorting = O(n log n), dilakukan
// SEKALI sebagai pra-proses, tidak dihitung dalam waktu pencarian.
func SortByTenure(cs []Customer) []int {
	sort.SliceStable(cs, func(i, j int) bool { return cs[i].Tenure < cs[j].Tenure })
	keys := make([]int, len(cs))
	for i, c := range cs {
		keys[i] = c.Tenure
	}
	return keys
}

// GenerateDataset membangkitkan data uji berukuran n dari dataset asli:
//
//	n <= jumlah data asli : sampel acak tanpa pengembalian
//	n >  jumlah data asli : sampel acak DENGAN pengembalian (bootstrap),
//	                         ID diberi akhiran agar unik
//
// Distribusi tenure tetap mengikuti data asli. Seed tetap -> data sama
// untuk kedua algoritma (adil) dan hasil bisa diulang.
func GenerateDataset(base []Customer, n int, seed int64) ([]Customer, []int) {
	rng := rand.New(rand.NewSource(seed))
	out := make([]Customer, n)
	if n <= len(base) {
		perm := rng.Perm(len(base))
		for i := 0; i < n; i++ {
			out[i] = base[perm[i]]
		}
	} else {
		for i := 0; i < n; i++ {
			c := base[rng.Intn(len(base))]
			c.ID = fmt.Sprintf("%s#%d", c.ID, i)
			out[i] = c
		}
	}
	return out, SortByTenure(out)
}

// findDataFile mencari CSV di beberapa lokasi umum.
func findDataFile() string {
	cands := []string{
		"data/Telco-Customer-Churn.csv",
		"data/WA_Fn-UseC_-Telco-Customer-Churn.csv",
		"Telco-Customer-Churn.csv",
		"WA_Fn-UseC_-Telco-Customer-Churn.csv",
	}
	for _, c := range cands {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return ""
}
