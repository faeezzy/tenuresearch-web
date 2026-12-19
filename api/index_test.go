package handler

import (
	"net/http/httptest"
	"testing"
)

// Simulasi Vercel: semua path diarahkan ke Handler yang sama.
func TestHandlerRoutes(t *testing.T) {
	for _, p := range []string{"/", "/cari", "/analisis", "/api/stats", "/api/search?min=12&max=24", "/static/style.css", "/static/vendor/gsap.min.js"} {
		w := httptest.NewRecorder()
		Handler(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 200 || w.Body.Len() < 100 {
			t.Fatalf("%s -> %d (%d bytes)", p, w.Code, w.Body.Len())
		}
	}
}
