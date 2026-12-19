package app

import (
	"math/rand"
	"sort"
	"testing"
)

// Bandingkan hasil binary search dengan pencarian linear (brute force).
func TestBoundsMatchLinear(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for trial := 0; trial < 2000; trial++ {
		n := rng.Intn(300)
		a := make([]int, n)
		for i := range a {
			a[i] = rng.Intn(73)
		}
		sort.Ints(a)
		for key := -2; key <= 75; key++ {
			wantL, wantU := 0, 0
			for _, v := range a {
				if v < key {
					wantL++
				}
				if v <= key {
					wantU++
				}
			}
			if g := LowerBoundIter(a, key); g != wantL {
				t.Fatalf("LowerBoundIter n=%d key=%d got %d want %d", n, key, g, wantL)
			}
			if g := LowerBoundRec(a, key); g != wantL {
				t.Fatalf("LowerBoundRec n=%d key=%d got %d want %d", n, key, g, wantL)
			}
			if g := UpperBoundIter(a, key); g != wantU {
				t.Fatalf("UpperBoundIter n=%d key=%d got %d want %d", n, key, g, wantU)
			}
			if g := UpperBoundRec(a, key); g != wantU {
				t.Fatalf("UpperBoundRec n=%d key=%d got %d want %d", n, key, g, wantU)
			}
		}
	}
}

// Benchmark bawaan Go: go test -bench . -benchmem
func BenchmarkRange(b *testing.B) {
	base, _ := LoadCustomers("data/Telco-Customer-Churn.csv") // go test jalan di folder app/
	_, keys := GenerateDataset(base, 1000000, 1)
	b.Run("Iteratif", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			RangeIter(keys, i%73, i%73+12)
		}
	})
	b.Run("Rekursif", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			RangeRec(keys, i%73, i%73+12)
		}
	})
}
