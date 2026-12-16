# <h1 align="center">Laporan Praktikum Modul 14 - Searching dan Sorting </h1>
<p align="center">MUHAMMAD SHEIF FAHRI - 109092600016 </p>

## Dasar Teori

### A. Algoritma Pengurutan (Sorting): Insertion Sort dan Selection Sort
Pengurutan (sorting) adalah proses menyusun sekumpulan elemen data ke dalam urutan tertentu, seperti menaik (ascending) atau menurun (descending), berdasarkan kunci nilai tertentu agar data lebih terstruktur dan mudah diolah. Pada praktikum ini digunakan dua algoritma pengurutan berbasis perbandingan:

Insertion Sort bekerja dengan membangun bagian array yang terurut secara bertahap dari kiri ke kanan. Setiap elemen baru diambil lalu disisipkan ke posisi yang tepat pada bagian array yang telah terurut dengan menggeser elemen yang lebih besar ke kanan. Algoritma ini memiliki kompleksitas waktu terburuk dan rata-rata $O(n^2)$, tetapi mencapai $O(n)$ pada data yang sudah atau hampir terurut.

   Selection Sort bekerja dengan membagi array menjadi dua bagian (terurut dan belum terurut), lalu pada setiap iterasi mencari elemen minimum (untuk urutan menaik) pada bagian yang belum terurut dan menukarkannya ke posisi awal bagian yang belum terurut. Kompleksitas waktunya konsisten berada pada $O(n^2)$ untuk kasus terbaik, rata-rata, maupun terburuk.   

### B. Algoritma Pencarian (Searching) dan Struktur Data di Go

#### 1. Binary Search dan Perhitungan Langkah Pencarian
Binary Search adalah algoritma pencarian pada larik (array) yang sudah terurut menggunakan pendekatan pembagian ruang pencarian menjadi dua bagian secara berulang. Algoritma ini menetapkan batas kiri = 0 dan kanan = n - 1, menghitung indeks tengah tengah = (kiri + kanan) / 2 (pembagian bilangan bulat), lalu membandingkan nilai target dengan elemen di indeks tengah. Jika nilai tengah lebih kecil dari target, batas kiri digeser menjadi tengah + 1; jika lebih besar, batas kanan digeser menjadi tengah - 1; proses berhenti saat data ditemukan atau kiri > kanan. Setiap perhitungan dan perbandingan indeks tengah dihitung sebagai satu langkah pencarian, dengan kompleksitas waktu $O(\log n)$.

#### 2. Array, Struct, dan Passing Parameter di Bahasa Go
alam bahasa Go, array memiliki ukuran tetap yang merupakan bagian dari tipe datanya ([N]T), sedangkan struct digunakan untuk mengelompokkan beberapa field dengan tipe data berbeda menjadi satu tipe bentukan (seperti data penonton yang memuat ID, nama, dan nomor kursi). Menurut Donovan dan Kernighan (2015), argumen pada fungsi atau prosedur di Go secara bawaan dilewatkan secara pass-by-value (menyalin nilai), sehingga untuk mengubah isi array atau variabel pemanggil secara langsung di dalam subprogram digunakan pointer (*arrInt, *arrPenonton, atau *int).

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. urutcari.go

```go
package main

import "fmt"

const MAX int = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Print("Data terurut:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()
}

func insertionSortAsc(A *arrInt, n int) {
	for i := 1; i < n; i++ {
		temp := A[i]
		j := i - 1
		for j >= 0 && A[j] > temp {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func binarySearch(A arrInt, n, x int, langkah *int) int {
	kiri := 0
	kanan := n - 1
	*langkah = 0

	for kiri <= kanan {
		*langkah++
		tengah := (kiri + kanan) / 2
		if A[tengah] == x {
			return tengah
		} else if A[tengah] < x {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var A arrInt
	var n, q, x, langkah int

	fmt.Scan(&n)
	inputData(&A, n)
	insertionSortAsc(&A, n)
	printData(A, n)

	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&x)
		idx := binarySearch(A, n, x, &langkah)
		if idx != -1 {
			fmt.Printf("%d ditemukan pada indeks ke-%d (%d langkah)\n", x, idx, langkah)
		} else {
			fmt.Printf("%d tidak ditemukan (%d langkah)\n", x, langkah)
		}
	}
}
```
#### Deskripsi
Berikut adalah kode program dalam bahasa Go (Golang) untuk Tugas Praktikum Terbimbing dan Tugas Praktikum Mandiri sesuai dengan spesifikasi, subprogram, dan format keluaran pada dokumen modul.

## Unguided

### 1. [nama_soal, misal: cacahuang]

```go
package main

import "fmt"

const NMAX int = 100

type Penonton struct {
	ID         int
	Nama       string
	NomorKursi int
}

type arrPenonton [NMAX]Penonton

func selectionSortKursi(T *arrPenonton, n int) {
	for i := 0; i < n-1; i++ {
		idxMin := i
		for j := i + 1; j < n; j++ {
			if T[j].NomorKursi < T[idxMin].NomorKursi {
				idxMin = j
			}
		}
		temp := T[i]
		T[i] = T[idxMin]
		T[idxMin] = temp
	}
}

func cariKursi(T arrPenonton, n, k int) int {
	kiri := 0
	kanan := n - 1

	for kiri <= kanan {
		tengah := (kiri + kanan) / 2
		if T[tengah].NomorKursi == k {
			return tengah
		} else if T[tengah].NomorKursi < k {
			kiri = tengah + 1
		} else {
			kanan = tengah - 1
		}
	}
	return -1
}

func main() {
	var T arrPenonton
	var n, q, k int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].ID, &T[i].Nama, &T[i].NomorKursi)
	}

	selectionSortKursi(&T, n)

	fmt.Println("=== DAFTAR PENONTON (URUT NOMOR KURSI) ===")
	for i := 0; i < n; i++ {
		fmt.Printf("Kursi %d: %s (ID %d)\n", T[i].NomorKursi, T[i].Nama, T[i].ID)
	}

	fmt.Println("=== HASIL PENCARIAN ===")
	fmt.Scan(&q)
	for i := 0; i < q; i++ {
		fmt.Scan(&k)
		idx := cariKursi(T, n, k)
		if idx != -1 {
			fmt.Printf("Kursi %d ditempati %s\n", k, T[idx].Nama)
		} else {
			fmt.Printf("Kursi %d kosong\n", k)
		}
	}
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-searching/unguided/penonton14/output.png)


#### Deskripsi
Program penonton.go berfungsi untuk mengelola data penonton konser yang mencakup ID, nama, dan nomor kursi guna memudahkan pengecekan ketersediaan tempat duduk di pintu masuk. Pertama, program akan mengurutkan data penonton secara menaik berdasarkan nomor kursi menggunakan algoritma Selection Sort dan menampilkan daftar penonton yang telah terurut. Selanjutnya, program akan memproses sejumlah pertanyaan nomor kursi dengan menerapkan metode Binary Search untuk memastikan apakah kursi tersebut sudah ditempati oleh penonton tertentu atau masih kosong.


## Kesimpulan
Praktikum Modul 14 tentang Searching dan Sorting dalam bahasa Go berhasil melatih penerapan modularitas subprogram (fungsi dan prosedur) untuk mengolah data terstruktur dan larik secara sistematis. Melalui implementasi Insertion Sort dan Selection Sort, data dapat diurutkan secara menaik sebelum diproses oleh Binary Search yang mampu menemukan elemen atau mendeteksi ketidaktersediaan data secara efisien dengan menghitung jumlah langkah iterasi pencarian secara akurat.

## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2015). The Go Programming Language. Boston: Addison-Wesley Professional. Diakses pada 14 Desember 2026 melalui https://edu.anarcho-copy.org/Programming%20Languages/Go/The%20Go%20Programming%20Language%20-%20Donovan,%20Alan%20A.%20A.%20_%20Kernigha_6127.pdf  
2. Garg, E. (t.t.). go-ds: Data Structures and Algorithms Implementation in Golang. Diakses pada 14 Desember 2026 melalui https://ektagarg.github.io/go-ds/
