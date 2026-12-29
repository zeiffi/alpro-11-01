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

// Function untuk mencari nilai modus dari array yang sudah terurut
func cariModus(arr [maxN]int, n int) int {
	modus := arr[0]
	maxFreq := 1
	currFreq := 1

	for i := 1; i < n; i++ {
		if arr[i] == arr[i-1] {
			currFreq++
		} else {
			currFreq = 1
		}

		// Menggunakan '>' agar jika frekuensi sama, nilai yang lebih kecil tetap dipertahankan
		if currFreq > maxFreq {
			maxFreq = currFreq
			modus = arr[i]
		}
	}
	return modus
}

func main() {
	var n int
	var data [maxN]int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i])
	}

	insertionSort(&data, n)
	hasil := cariModus(data, n)
	fmt.Println(hasil)
}
