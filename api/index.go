// Package handler = fungsi serverless Vercel. Semua URL diarahkan ke sini lewat vercel.json,
// lalu diteruskan ke handler yang sama dengan server lokal.
package handler

import (
	"net/http"
	"sync"

	"tenuresearch/app"
)

var (
	once sync.Once
	h    http.Handler
	err  error
)

// Handler adalah titik masuk yang dicari Vercel.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() { h, _, err = app.New("") })
	if err != nil {
		http.Error(w, "gagal memuat data: "+err.Error(), http.StatusInternalServerError)
		return
	}
	h.ServeHTTP(w, r)
}
