package main

// ============================================================================
// search.go — inti algoritma: Binary Search (lower bound & upper bound)
//
// Data `a` adalah slice tenure (bulan) yang SUDAH TERURUT naik.
//   lowerBound(key) = indeks pertama i dengan a[i] >= key
//   upperBound(key) = indeks pertama i dengan a[i] >  key
// Maka semua pelanggan dengan tenure di [min, max] ada di indeks
//   [lowerBound(min), upperBound(max))  -> jumlahnya = selisih kedua indeks.
//
// Kompleksitas (n = banyak data):
//   Iteratif : waktu O(log n), memori tambahan O(1)
//   Rekursif : waktu O(log n), memori tambahan O(log n) (stack frame)
// ============================================================================

// ---------------------------- VERSI ITERATIF --------------------------------

//go:noinline
func LowerBoundIter(a []int, key int) int {
	lo, hi := 0, len(a) // ruang pencarian setengah-terbuka [lo, hi)
	for lo < hi {
		mid := lo + (hi-lo)/2 // hindari overflow (lo+hi)/2
		if a[mid] < key {
			lo = mid + 1 // jawaban pasti di kanan mid
		} else {
			hi = mid // mid bisa jadi jawaban, buang sisi kanan
		}
	}
	return lo
}

//go:noinline
func UpperBoundIter(a []int, key int) int {
	lo, hi := 0, len(a)
	for lo < hi {
		mid := lo + (hi-lo)/2
		if a[mid] <= key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// RangeIter mengembalikan rentang indeks [l, r) untuk tenure di [min, max].
func RangeIter(a []int, min, max int) (int, int) {
	return LowerBoundIter(a, min), UpperBoundIter(a, max)
}

// ---------------------------- VERSI REKURSIF --------------------------------
// T(n) = T(n/2) + O(1)  ->  (Master Theorem kasus 2)  T(n) = O(log n)

//go:noinline
func LowerBoundRec(a []int, key int) int { return lowerRec(a, key, 0, len(a)) }

func lowerRec(a []int, key, lo, hi int) int {
	if lo >= hi { // basis: ruang pencarian kosong
		return lo
	}
	mid := lo + (hi-lo)/2
	if a[mid] < key {
		return lowerRec(a, key, mid+1, hi)
	}
	return lowerRec(a, key, lo, mid)
}

//go:noinline
func UpperBoundRec(a []int, key int) int { return upperRec(a, key, 0, len(a)) }

func upperRec(a []int, key, lo, hi int) int {
	if lo >= hi {
		return lo
	}
	mid := lo + (hi-lo)/2
	if a[mid] <= key {
		return upperRec(a, key, mid+1, hi)
	}
	return upperRec(a, key, lo, mid)
}

func RangeRec(a []int, min, max int) (int, int) {
	return LowerBoundRec(a, min), UpperBoundRec(a, max)
}

// ------------------ VERSI BERINSTRUMEN (hitung langkah) ---------------------
// Dipakai hanya untuk menghitung jumlah perbandingan / kedalaman rekursi,
// TIDAK dipakai saat mengukur waktu supaya pengukuran tidak terganggu.

func lowerIterCount(a []int, key int) (idx, steps int) {
	lo, hi := 0, len(a)
	for lo < hi {
		steps++
		mid := lo + (hi-lo)/2
		if a[mid] < key {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo, steps
}

// depth = kedalaman pemanggilan rekursif (termasuk panggilan basis)
func lowerRecCount(a []int, key, lo, hi, depth int) (idx, maxDepth int) {
	if lo >= hi {
		return lo, depth
	}
	mid := lo + (hi-lo)/2
	if a[mid] < key {
		return lowerRecCount(a, key, mid+1, hi, depth+1)
	}
	return lowerRecCount(a, key, lo, mid, depth+1)
}
