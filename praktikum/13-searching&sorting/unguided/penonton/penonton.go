package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID         int
	Nama       string
	NomorKursi int
}

type arrPenonton [NMAX]Penonton

func idxGanjilMin(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 != 0 && (idx == -1 || T[i].NomorKursi < T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func idxGenapMax(T arrPenonton, n int) int {
	idx := -1
	for i := 0; i < n; i++ {
		if T[i].NomorKursi%2 == 0 && (idx == -1 || T[i].NomorKursi > T[idx].NomorKursi) {
			idx = i
		}
	}
	return idx
}

func cetakPenonton(p Penonton) {
	fmt.Printf("ID: %d | Nama: %s | Kursi: %d\n", p.ID, p.Nama, p.NomorKursi)
}

func main() {
	var T arrPenonton
	var n int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	ganjilIdx := idxGanjilMin(T, n)
	genapIdx := idxGenapMax(T, n)

	fmt.Println("=== KURSI GANJIL (NOMOR TERKECIL) ===")
	if ganjilIdx != -1 {
		cetakPenonton(T[ganjilIdx])
	} else {
		fmt.Println("Tidak ada penonton kursi ganjil")
	}

	fmt.Println("=== KURSI GENAP (NOMOR TERBESAR) ===")
	if genapIdx != -1 {
		cetakPenonton(T[genapIdx])
	} else {
		fmt.Println("Tidak ada penonton kursi genap")
	}
}