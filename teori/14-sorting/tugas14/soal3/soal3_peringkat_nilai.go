package main

import "fmt"

const maxMhs = 100

type Mahasiswa struct {
	nama       string
	uts        int
	uas        int
	tugas      int
	nilaiAkhir float64
}

// Function untuk menghitung nilai akhir
func hitungNilaiAkhir(u, a, g int) float64 {
	return 0.3*float64(u) + 0.4*float64(a) + 0.3*float64(g)
}

// Procedure untuk mengurutkan array Mahasiswa menggunakan Insertion Sort
// Descending berdasarkan nilaiAkhir, jika sama ascending berdasarkan nama
func insertionSortMahasiswa(arr *[maxMhs]Mahasiswa, n int) {
	for i := 1; i < n; i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && (arr[j].nilaiAkhir < key.nilaiAkhir || (arr[j].nilaiAkhir == key.nilaiAkhir && arr[j].nama > key.nama)) {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

func main() {
	var n int
	var data [maxMhs]Mahasiswa

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].uts, &data[i].uas, &data[i].tugas)
		data[i].nilaiAkhir = hitungNilaiAkhir(data[i].uts, data[i].uas, data[i].tugas)
	}

	insertionSortMahasiswa(&data, n)

	for i := 0; i < n; i++ {
		fmt.Printf("%s %g\n", data[i].nama, data[i].nilaiAkhir)
	}
}
