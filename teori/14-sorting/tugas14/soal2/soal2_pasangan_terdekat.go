package main

import "fmt"

const maxN = 1000

// Procedure untuk mengurutkan array secara ascending menggunakan Insertion Sort
func insertionSort(arr *[maxN]int, n int) {
	for i := 1; i < n; i++ {
		key := arr[i]
		j := i - 1
		for j >= 0 && arr[j] > key {
			arr[j+1] = arr[j]
			j--
		}
		arr[j+1] = key
	}
}

// Procedure untuk mencari pasangan titik dengan jarak terdekat
func cariPasanganTerdekat(arr [maxN]int, n int, t1, t2, minJarak *int) {
	*t1 = arr[0]
	*t2 = arr[1]
	*minJarak = arr[1] - arr[0]

	for i := 1; i < n-1; i++ {
		jarak := arr[i+1] - arr[i]
		// Menggunakan '<' agar jika jarak sama, pasangan dengan titik pertama paling kecil tetap dipilih
		if jarak < *minJarak {
			*minJarak = jarak
			*t1 = arr[i]
			*t2 = arr[i+1]
		}
	}
}

func main() {
	var n int
	var titik [maxN]int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&titik[i])
	}

	insertionSort(&titik, n)

	var t1, t2, jarak int
	cariPasanganTerdekat(titik, n, &t1, &t2, &jarak)
	fmt.Println(t1, t2, jarak)
}
