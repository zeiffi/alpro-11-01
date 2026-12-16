package main

import "fmt"

const NMAX = 50

type mataKuliah struct {
	kodeMK int
	nama   string
	sks    int
	kelas  string
}

type tabMK [NMAX]mataKuliah

func sortByKodeMK(T *tabMK, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].kodeMK < T[idxMin].kodeMK {
				idxMin = j
			}
		}
		if idxMin != i {
			T[i], T[idxMin] = T[idxMin], T[i]
		}
	}
}

func cetakJadwal(T tabMK, n int) {
	fmt.Println("================================================")
	fmt.Println("Daftar Mata Kuliah")
	fmt.Println("================================================")
	for i := 0; i < n; i++ {
		fmt.Printf("%d %s %d SKS %s\n", T[i].kodeMK, T[i].nama, T[i].sks, T[i].kelas)
	}
}

func binarySearchKode(T tabMK, n, kodeCari int) int {
	low := 0
	high := n - 1
	for low <= high {
		mid := (low + high) / 2
		if T[mid].kodeMK == kodeCari {
			return mid
		} else if kodeCari < T[mid].kodeMK {
			high = mid - 1
		} else {
			low = mid + 1
		}
	}
	return -1
}

func prosesQuery(T tabMK, n, q int, queries [NMAX]int) {
	fmt.Println("================================================")
	fmt.Println("Hasil Pencarian")
	fmt.Println("================================================")
	for i := 0; i < q; i++ {
		kodeCari := queries[i]
		idx := binarySearchKode(T, n, kodeCari)
		if idx != -1 {
			fmt.Printf("%d %s: %d SKS - Kelas %s\n", T[idx].kodeMK, T[idx].nama, T[idx].sks, T[idx].kelas)
		} else {
			fmt.Printf("%d: Kode MK tidak ditemukan\n", kodeCari)
		}
	}
	fmt.Println("================================================")
}

func main() {
	var T tabMK
	var queries [NMAX]int
	var n, q int

	fmt.Scan(&n, &q)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].kodeMK, &T[i].nama, &T[i].sks, &T[i].kelas)
	}
	for i := 0; i < q; i++ {
		fmt.Scan(&queries[i])
	}

	sortByKodeMK(&T, n)
	cetakJadwal(T, n)
	prosesQuery(T, n, q, queries)
}