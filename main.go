package main

// ============================================================================
// TenureSearch versi web
// Tugas Besar Analisis Kompleksitas Algoritma, Topik 27
// Binary Search (lower bound & upper bound) iteratif vs rekursif pada
// Telco Customer Churn, disajikan lewat web lokal memakai Go net/http.
//
// Jalankan :  go run .              lalu buka http://localhost:8080
//             go run . -port 9000   kalau port 8080 sudah dipakai
// ============================================================================

import (
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"time"
)

//go:embed web/templates/*.html
var templateFS embed.FS

//go:embed web/static
var staticFS embed.FS

// App menyimpan data yang dimuat sekali saat program dimulai.
type App struct {
	original []Customer // urutan asli CSV (untuk contoh data di Dashboard)
	sorted   []Customer // sudah diurutkan berdasarkan tenure (stabil)
	keys     []int      // tenure sejajar dengan sorted -> array yang dicari
	path     string
	pages    map[string]*template.Template
}

type page struct {
	File  string // nama file template isi halaman
	Path  string // URL
	Nav   string // label di navbar
	Title string
}

var pages = []page{
	{"beranda.html", "/", "Beranda", "Beranda"},
	{"panduan.html", "/panduan", "Panduan", "Panduan"},
	{"dashboard.html", "/dashboard", "Dashboard", "Dashboard"},
	{"cari.html", "/cari", "Cari", "Cari Pelanggan"},
	{"analisis.html", "/analisis", "Analisis", "Analisis Running Time"},
	{"teori.html", "/teori", "Teori", "Teori"},
}

func main() {
	port := flag.Int("port", 8080, "port web lokal")
	dataPath := flag.String("data", "", "lokasi CSV Telco Customer Churn (opsional)")
	flag.Parse()

	path := *dataPath
	if path == "" {
		path = findDataFile()
	}
	if path == "" {
		log.Fatal("CSV tidak ditemukan. Taruh Telco-Customer-Churn.csv di folder data/ atau pakai -data <path>.")
	}
	cs, err := LoadCustomers(path)
	if err != nil {
		log.Fatalf("gagal membaca %s: %v", path, err)
	}
	app := &App{original: append([]Customer(nil), cs...), path: path}
	app.sorted = cs
	app.keys = SortByTenure(app.sorted) // O(n log n), sekali saja

	if err := app.loadTemplates(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "web/static")
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(static))))
	for _, p := range pages {
		p := p
		mux.HandleFunc("GET "+p.Path+func() string {
			if p.Path == "/" {
				return "{$}"
			}
			return ""
		}(), func(w http.ResponseWriter, r *http.Request) { app.render(w, p) })
	}
	mux.HandleFunc("GET /api/stats", app.handleStats)
	mux.HandleFunc("GET /api/search", app.handleSearch)
	mux.HandleFunc("GET /api/export.csv", app.handleExport)
	mux.HandleFunc("GET /api/benchmark", app.handleBenchmark)

	addr := fmt.Sprintf("localhost:%d", *port)
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Port %d sudah dipakai. Coba: go run . -port %d\n", *port, *port+1)
		os.Exit(1)
	}
	fmt.Println()
	fmt.Println("  TenureSearch siap!")
	fmt.Printf("  Data   : %s (%d pelanggan, sudah diurutkan per tenure)\n", path, len(app.keys))
	fmt.Printf("  Buka   : http://%s\n", addr)
	fmt.Println("  Berhenti: tekan Ctrl+C")
	fmt.Println()
	srv := &http.Server{Handler: logRequests(mux), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.Serve(ln))
}

func (a *App) loadTemplates() error {
	a.pages = map[string]*template.Template{}
	funcs := template.FuncMap{
		"navItems": func() []page { return pages },
		"dict": func(kv ...string) map[string]string {
			m := map[string]string{}
			for i := 0; i+1 < len(kv); i += 2 {
				m[kv[i]] = kv[i+1]
			}
			return m
		},
	}
	for _, p := range pages {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(templateFS, "web/templates/layout.html", "web/templates/"+p.File)
		if err != nil {
			return fmt.Errorf("template %s: %w", p.File, err)
		}
		a.pages[p.File] = t
	}
	return nil
}

func (a *App) render(w http.ResponseWriter, p page) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := map[string]any{"Page": p, "Total": len(a.keys)}
	if err := a.pages[p.File].Execute(w, data); err != nil {
		log.Println("render:", err)
	}
}

func logRequests(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.URL.Path) > 4 && r.URL.Path[:5] == "/api/" {
			log.Printf("%s %s", r.Method, r.URL.RequestURI())
		}
		h.ServeHTTP(w, r)
	})
}
