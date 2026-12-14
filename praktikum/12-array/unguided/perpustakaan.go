package main

import "fmt"

const NMAX int = 100

type book struct {
	code, title     string
	borrowed, pages int
}

type books [NMAX]book

func bacaData(T *books, n *int) {
	var kode string
	*n = 0
	fmt.Scan(&kode)
	for kode != "SELESAI" && *n < NMAX {
		T[*n].code = kode
		fmt.Scan(&T[*n].title, &T[*n].borrowed, &T[*n].pages)
		*n++
		fmt.Scan(&kode)
	}
}

func cetakData(T books, n int) {
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].code, T[i].title, T[i].borrowed, T[i].pages)
	}
}

func hapusBuku(T *books, n *int, x int) {
	i := 0
	for i < *n {
		if T[i].borrowed < x {
			// Menggeser elemen setelahnya ke kiri
			for j := i; j < *n-1; j++ {
				T[j] = T[j+1]
			}
			*n--
			// Tidak menaikkan i agar elemen baru di posisi i ikut diperiksa
		} else {
			i++
		}
	}
}

func totalPinjam(T books, n int) int {
	total := 0
	for i := 0; i < n; i++ {
		total += T[i].borrowed
	}
	return total
}

func idxFavorit(T books, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if T[i].borrowed > T[idx].borrowed {
			idx = i
		} else if T[i].borrowed == T[idx].borrowed && T[i].pages < T[idx].pages {
			idx = i
		}
	}
	return idx
}

func main() {
	var data books
	var n, x int

	bacaData(&data, &n)
	fmt.Scan(&x)

	fmt.Println("Data awal:")
	cetakData(data, n)

	hapusBuku(&data, &n, x)
	fmt.Printf("Data setelah penghapusan (peminjaman >= %d):\n", x)

	if n == 0 {
		fmt.Println("Tidak ada buku tersisa")
	} else {
		cetakData(data, n)
		fmt.Printf("Total peminjaman: %d\n", totalPinjam(data, n))

		fav := idxFavorit(data, n)
		fmt.Println("Buku paling sering dipinjam:")
		fmt.Printf("%s %s %d %d\n", data[fav].code, data[fav].title, data[fav].borrowed, data[fav].pages)
	}
}