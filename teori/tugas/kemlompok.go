package main

import "fmt"

const NMAX = 100

type tabInt [NMAX]int

// sequentialSearch mencari target di T pada indeks 0 sampai batas-1
func sequentialSearch(T tabInt, batas int, target int) bool {
	i := 0
	ketemu := false

	for i < batas && !ketemu {
		if T[i] == target {
			ketemu = true
		}
		i++
	}
	return ketemu
}

// validHimpunan mengembalikan true jika semua elemen T[0..n-1] unik
func validHimpunan(T tabInt, n int) bool {
	i := 1
	valid := true

	// Jika n == 0 (kosong) atau n == 1 (satu elemen), loop dilewati dan langsung return true
	for i < n && valid {
		// Cari T[i] hanya di posisi 0 sampai i - 1
		if sequentialSearch(T, i, T[i]) {
			valid = false // Hentikan proses ketika ditemukan duplikat
		}
		i++
	}
	return valid
}

func main() {
	// 1. Uji contoh valid: [11, 28, 33, 64]
	t1 := tabInt{11, 28, 33, 64}
	fmt.Println("Valid [11, 28, 33, 64]:", validHimpunan(t1, 4)) // true

	// 2. Uji duplikat pada elemen terakhir: [11, 28, 33, 28]
	t2 := tabInt{11, 28, 33, 28}
	fmt.Println("Duplikat akhir [11, 28, 33, 28]:", validHimpunan(t2, 4)) // false

	// 3. Uji array kosong
	t3 := tabInt{}
	fmt.Println("Array kosong []:", validHimpunan(t3, 0)) // true

	// 4. Uji satu elemen
	t4 := tabInt{11}
	fmt.Println("Satu elemen [11]:", validHimpunan(t4, 1)) // true
}