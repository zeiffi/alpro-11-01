# <h1 align="center">Tugas Pendahuluan Modul 14 - Searching dan Sorting</h1>
<p align="center">MUHAMMAD SHEIF FAHRI - 109092600016</p>

### 1. digit puluhan

```go
package main

import "fmt"

type arrInt [100]int

func puluhan(x int) int {
	return (x / 10) % 10
}

func insertionSortPuluhan(A *arrInt, n int) {
	var i, j, temp int
	for i = 1; i < n; i++ {
		temp = A[i]
		j = i - 1
		for j >= 0 && (puluhan(A[j]) > puluhan(temp) || (puluhan(A[j]) == puluhan(temp) && A[j] > temp)) {
			A[j+1] = A[j]
			j--
		}
		A[j+1] = temp
	}
}

func cariPuluhan(A arrInt, n, d int) {
	var ketemu bool = false
	for i := 0; i < n; i++ {
		if puluhan(A[i]) == d {
			if ketemu {
				fmt.Print(" ")
			}
			fmt.Print(A[i])
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Print("tidak ada")
	}
	fmt.Println()
}

func main() {
	var A arrInt
	var n, d int

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&d)

	insertionSortPuluhan(&A, n)

	fmt.Print("Data setelah sorting:")
	for i := 0; i < n; i++ {
		fmt.Printf(" %d", A[i])
	}
	fmt.Println()

	fmt.Printf("Bilangan dengan digit puluhan %d: ", d)
	cariPuluhan(A, n, d)
}
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-searching/TP-1/output.png)


#### Deskripsi
Program digitpuluhan.go membaca jumlah elemen, deretan bilangan bulat positif, serta target digit puluhan d, lalu mengurutkan array menggunakan modifikasi Insertion Sort berdasarkan digit puluhan secara ascending (dan nilai bilangan secara ascending bila digit puluhannya sama) melalui bantuan fungsi puluhan(x). Setelah array tersusun, prosedur cariPuluhan melakukan Sequential Search untuk menampilkan seluruh bilangan yang memiliki digit puluhan sesuai d dalam satu baris, atau mencetak "tidak ada" jika tidak ditemukan.

### 2. lomba

```go
package main

import "fmt"

const NMAX int = 100

type Peserta struct {
	id, nama string
	nilai    int
	durasi   int
}

type TabPeserta [NMAX]Peserta

func selectionSortPeserta(T *TabPeserta, n int) {
	var i, j, idxMax int
	var temp Peserta

	for i = 0; i < n-1; i++ {
		idxMax = i
		for j = i + 1; j < n; j++ {
			if T[j].nilai > T[idxMax].nilai || (T[j].nilai == T[idxMax].nilai && T[j].durasi < T[idxMax].durasi) {
				idxMax = j
			}
		}
		temp = T[i]
		T[i] = T[idxMax]
		T[idxMax] = temp
	}
}

func cariID(T TabPeserta, n int, id string) int {
	for i := 0; i < n; i++ {
		if T[i].id == id {
			return i
		}
	}
	return -1
}

func main() {
	var T TabPeserta
	var n int
	var targetID string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].id, &T[i].nama, &T[i].nilai, &T[i].durasi)
	}
	fmt.Scan(&targetID)

	selectionSortPeserta(&T, n)

	fmt.Println("Data setelah diurutkan:")
	for i := 0; i < n; i++ {
		fmt.Printf("%s %s %d %d\n", T[i].id, T[i].nama, T[i].nilai, T[i].durasi)
	}

	idx := cariID(T, n, targetID)
	if idx != -1 {
		fmt.Printf("Peserta %s (%s) berada di peringkat ke-%d\n", T[idx].id, T[idx].nama, idx+1)
	} else {
		fmt.Printf("Peserta dengan ID %s tidak ditemukan\n", targetID)
	}
}

```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-searching/TP-2/output.png)


#### Deskripsi
Program lomba.go menyimpan data peserta (id, nama, nilai, dan durasi) ke dalam array bertipe TabPeserta lalu mengurutkannya menggunakan Selection Sort berdasarkan nilai secara descending, dengan tie-breaker berupa durasi terkecil (ascending) apabila nilainya sama. Selanjutnya, fungsi cariID mencari ID peserta yang diminta memakai Sequential Search dan mengembalikan indeksnya (atau -1 jika tidak ada), sehingga program utama dapat menampilkan daftar peringkat lengkap sekaligus posisi peringkat peserta yang dicari mulai dari peringkat ke-1.

## Kesimpulan
Kesimpulannya, Tugas Pendahuluan Modul 14 menerapkan kombinasi pengurutan (Insertion Sort pada digitpuluhan.go dan Selection Sort pada lomba.go) dengan aturan pembanding serta tie-breaker masing-masing, diikuti Sequential Search untuk menyaring digit puluhan atau mencari peringkat berdasarkan ID peserta, dengan ketentuan pengerjaan individu tulis tangan di kertas A4 beridentitas, penyertaan screenshot kompilasi dan eksekusi di terminal/CMD, serta kepatuhan penuh terhadap aturan No AI mata kuliah.