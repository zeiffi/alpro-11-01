# <h1 align="center">Laporan Praktikum Modul 12 - ARRAY</h1>
<p align="center">MUHAMMAD SHEIF FAHRI - 109092600016 </p>

## Dasar Teori

### A. Struktur Data Array dalam Bahasa Pemrograman Go
Array adalah struktur data homogen yang menyimpan sekumpulan elemen bertipe sama secara berurutan di memori dan diakses menggunakan indeks dari 0 hingga N-1. Menurut Donovan dan Kernighan (2016), array di Go bersifat statis (fixed-length) dengan ukuran yang menjadi bagian dari tipe datanya sehingga membutuhkan variabel pencatat jumlah elemen efektif (n) terpisah dari kapasitas maksimum (NMAX).

### B. Operasi Dasar dan Pengiriman Array pada Subprogram di Go

#### 1. Array of Struct dan Operasi Manipulasi Data
Kombinasi array dengan tipe bentukan (struct) memungkinkan penyimpanan sekumpulan rekaman (record) yang memiliki beragam atribut dalam satu struktur. Operasi manipulasi pada array statis mencakup pencarian nilai ekstremum (min/max), pembalikan urutan secara langsung (in-place reversing), serta penghapusan elemen dengan menggeser elemen di kanannya ke kiri (shifting) diikuti pengurangan nilai n.

#### 2. Pengiriman Parameter Array (Pass by Value vs Pointer)
Secara bawaan, bahasa Go menerapkan mekanisme pass by value sehingga pengiriman array sebagai parameter biasa akan menyalin seluruh isinya dan tidak mengubah data asli (Doxsey, 2016). Untuk memodifikasi isi array secara langsung di dalam subprogram serta menghemat memori, parameter array harus dikirim menggunakan pointer (*T) dan dipanggil dengan operator alamat (&) (The Go Authors, 2024).

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. curah.go

```go
package main

import "fmt"

const NMAX int = 9999

type arrReal [NMAX]float64

// Procedure bacaData(in/out A : arrReal, in n : integer)
func bacaData(A *arrReal, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

// Procedure cetakData(in A : arrReal, in n : integer)
func cetakData(A arrReal, n int) {
	for i := 0; i < n; i++ {
		if i == n-1 {
			fmt.Printf("%.1f.\n", A[i])
		} else {
			fmt.Printf("%.1f, ", A[i])
		}
	}
}

// Procedure cariMaksMin(in A : arrReal, in n : integer, out iMaks, iMin : integer)
func cariMaksMin(A arrReal, n int, iMaks, iMin *int) {
	*iMaks = 0
	*iMin = 0
	for i := 1; i < n; i++ {
		// Menggunakan > dan < (bukan >= atau <=) agar jika ada nilai sama, indeks pertama yang diambil
		if A[i] > A[*iMaks] {
			*iMaks = i
		}
		if A[i] < A[*iMin] {
			*iMin = i
		}
	}
}

// Function rataRata(A : arrReal, n : integer) -> real
func rataRata(A arrReal, n int) float64 {
	var total float64 = 0
	for i := 0; i < n; i++ {
		total += A[i]
	}
	return total / float64(n)
}

// Procedure balikData(in/out A : arrReal, in n : integer)
func balikData(A *arrReal, n int) {
	var temp float64
	for i := 0; i < n/2; i++ {
		temp = A[i]
		A[i] = A[n-1-i]
		A[n-1-i] = temp
	}
}

func main() {
	var data arrReal
	var n, iMaks, iMin int

	// Baca banyaknya data N
	fmt.Scan(&n)

	// Validasi batas N sesuai soal (1 <= N <= 9999)
	if n >= 1 && n <= NMAX {
		// 1. Baca N data curah hujan
		bacaData(&data, n)

		// 2. Cetak data awal
		fmt.Print("Data awal: ")
		cetakData(data, n)

		// 3. Cari dan cetak nilai tertinggi & terendah beserta posisinya (indeks + 1)
		cariMaksMin(data, n, &iMaks, &iMin)
		fmt.Printf("Tertinggi: %.1f (data ke-%d)\n", data[iMaks], iMaks+1)
		fmt.Printf("Terendah: %.1f (data ke-%d)\n", data[iMin], iMin+1)

		// 4. Hitung dan cetak rata-rata (2 angka di belakang koma)
		fmt.Printf("Rata-rata: %.2f\n", rataRata(data, n))

		// 5. Balik urutan elemen tanpa array bantuan dan cetak hasilnya
		balikData(&data, n)
		fmt.Print("Data setelah dibalik: ")
		cetakData(data, n)
	}
}
```
#### Deskripsi
Program ini membaca sejumlah data curah hujan, mencari nilai tertinggi dan terendah beserta posisi pertamanya, menghitung rata-rata, serta membalik urutan elemen array secara in-place (tanpa array bantuan).


## Unguided

### 1. [nama_soal, misal: cacahuang]

```go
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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/12-array/unguided/output.png)


#### Deskripsi
Program ini menyimpan data buku dalam array of struct, menghapus buku dengan jumlah peminjaman di bawah batas X menggunakan teknik pergeseran elemen (shifting), lalu menghitung total peminjaman dan mencari buku terfavorit dari data yang tersisa.


## Kesimpulan
Berdasarkan hasil praktikum Modul 12, array di bahasa pemrograman Go memiliki ukuran tetap (fixed-size) sehingga pengelolaan data dinamis memerlukan variabel pencatat ukuran efektif (n) serta mekanisme pergeseran elemen (shifting) saat melakukan penghapusan data. Selain itu, penggunaan pointer pada parameter subprogram terbukti esensial untuk memodifikasi elemen array secara langsung (in-place) sekaligus menjaga efisiensi memori, sementara kombinasi array of struct mempermudah pengelolaan dan pencarian data terstruktur dengan kriteria ganda.
## Referensi
1. Donovan, A. A. A., & Kernighan, B. W. (2016). The Go Programming Language. New York: Addison-Wesley Professional. Diakses pada 9 Desember 2026 melalui https://www.gopl.io/
2. Doxsey, C. (2016). Introducing Go: Build Reliable, Scalable Programs. Sebastopol: O'Reilly Media. Diakses pada 9 Desember 2026 melalui https://www.oreilly.com/library/view/introducing-go/9781491941997/
3. The Go Authors. (2024). Effective Go - Arrays. Google. Diakses pada 9 Desember 2026 melalui https://go.dev/doc/effective_go#arrays
<!-- Tambahkan nomor referensi berikutnya sesuai kebutuhan -->
