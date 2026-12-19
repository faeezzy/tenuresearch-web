package app

// server.go: merakit semua halaman + API menjadi satu http.Handler.
// Handler yang sama dipakai oleh server lokal (main.go) dan fungsi Vercel (api/index.go).

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strings"
)

//go:embed web/templates/*.html
var templateFS embed.FS

//go:embed web/static
var staticFS embed.FS

//go:embed data/Telco-Customer-Churn.csv
var embeddedCSV []byte

// App menyimpan data yang dimuat sekali saat program dimulai.
type App struct {
	original []Customer // urutan asli CSV (untuk contoh data di Dashboard)
	sorted   []Customer // sudah diurutkan berdasarkan tenure (stabil)
	keys     []int      // tenure sejajar dengan sorted -> array yang dicari
	source   string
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

// New membuat handler. csvPath kosong = pakai CSV yang tertanam di program.
func New(csvPath string) (http.Handler, *App, error) {
	var cs []Customer
	var err error
	a := &App{source: "data/Telco-Customer-Churn.csv (tertanam)"}
	if csvPath == "" {
		cs, err = LoadCustomersFrom(strings.NewReader(string(embeddedCSV)))
	} else {
		cs, err = LoadCustomers(csvPath)
		a.source = csvPath
	}
	if err != nil {
		return nil, nil, fmt.Errorf("gagal membaca data: %w", err)
	}
	a.original = append([]Customer(nil), cs...)
	a.sorted = cs
	a.keys = SortByTenure(a.sorted) // O(n log n), sekali saja
	if err := a.loadTemplates(); err != nil {
		return nil, nil, err
	}

	mux := http.NewServeMux()
	static, _ := fs.Sub(staticFS, "web/static")
	mux.Handle("/static/", http.StripPrefix("/static/", cacheStatic(http.FileServer(http.FS(static)))))
	for _, p := range pages {
		p := p
		route := "GET " + p.Path
		if p.Path == "/" {
			route = "GET /{$}"
		}
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) { a.render(w, p) })
	}
	mux.HandleFunc("GET /api/stats", a.handleStats)
	mux.HandleFunc("GET /api/search", a.handleSearch)
	mux.HandleFunc("GET /api/export.csv", a.handleExport)
	mux.HandleFunc("GET /api/benchmark", a.handleBenchmark)
	return logRequests(mux), a, nil
}

// Count = jumlah pelanggan yang dimuat (untuk pesan start).
func (a *App) Count() int { return len(a.keys) }

// Source = asal data.
func (a *App) Source() string { return a.source }

func cacheStatic(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if os.Getenv("VERCEL") != "" {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		h.ServeHTTP(w, r)
	})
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
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s", r.Method, r.URL.RequestURI())
		}
		h.ServeHTTP(w, r)
	})
}
