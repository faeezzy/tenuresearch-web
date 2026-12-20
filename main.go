package main

// ============================================================================
// TenureSearch versi web (server lokal)
// Tugas Besar Analisis Kompleksitas Algoritma, Topik 27
//
// Jalankan :  go run .              lalu buka http://localhost:8080
//             go run . -port 9000   kalau port 8080 sudah dipakai
// Di Vercel: terdeteksi otomatis sebagai server Go, port dibaca dari env PORT.
// ============================================================================

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"tenuresearch/app"
)

func main() {
	port := flag.Int("port", 8080, "port web lokal")
	dataPath := flag.String("data", "", "CSV Telco Customer Churn lain (opsional, default: CSV tertanam)")
	flag.Parse()

	h, a, err := app.New(*dataPath)
	if err != nil {
		log.Fatal(err)
	}
	addr := fmt.Sprintf("localhost:%d", *port)
	if p := os.Getenv("PORT"); p != "" { // di Vercel/hosting lain: port dari environment, buka ke semua alamat
		addr = ":" + p
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Port %d sudah dipakai. Coba: go run . -port %d\n", *port, *port+1)
		os.Exit(1)
	}
	fmt.Println()
	fmt.Println("  TenureSearch siap!")
	fmt.Printf("  Data   : %s (%d pelanggan, sudah diurutkan per tenure)\n", a.Source(), a.Count())
	fmt.Printf("  Buka   : http://%s\n", addr)
	fmt.Println("  Berhenti: tekan Ctrl+C")
	fmt.Println()
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.Serve(ln))
}
