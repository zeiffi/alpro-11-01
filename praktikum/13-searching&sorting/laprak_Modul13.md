# <h1 align="center">Laporan Praktikum Modul 13 - Find Min Max</h1>
<p align="center">MUHAMMAD SHEIF FAHRI - 109092600016 </p>

## Dasar Teori

### A. Pencarian Nilai Ekstrem (Find Min Max) pada Array
Pencarian nilai ekstrem (Find Min Max) merupakan algoritma dasar untuk menemukan elemen dengan nilai terkecil (minimum) atau terbesar (maksimum) dari sekumpulan data terstruktur seperti array. Menurut Cormen et al. (2022), pencarian elemen minimum maupun maksimum pada larik tidak terurut berukuran $n$ membutuhkan tepat $n - 1$ kali perbandingan secara sekuensial (linear scan) dengan kompleksitas waktu $\mathcal{O}(n)$, karena setiap elemen harus diperiksa setidaknya satu kali untuk memastikan tidak ada nilai yang lebih ekstrem. Dalam praktiknya, hasil pencarian dapat berupa nilai elemen secara langsung maupun indeks posisinya di dalam array.

### B. Teknik Implementasi Algoritma Find Min Max di Bahasa Go

#### 1. Pencarian Berdasarkan Indeks dan Kondisi Tertentu
Alih-alih langsung menyimpan nilai elemennya, algoritma Find Min Max sering kali menyimpan posisi indeks elemen ekstrem (misalnya diawali dari indeks ke-0). Pendekatan berbasis indeks ini mempermudah akses ke atribut lain apabila elemen array bertipe bentukan (struct). Selain itu, ketika pencarian disertai syarat tertentu (seperti mencari nilai terkecil pada bilangan ganjil saja), variabel indeks dapat diinisialisasi dengan nilai penanda seperti -1 sebelum perulangan dimulai guna mendeteksi kondisi apabila tidak ada satu pun elemen yang memenuhi syarat (Sedgewick & Wayne, 2011).

#### 2. Pencarian Nilai Ekstrem Kedua Tanpa Pengurutan
Untuk mendapatkan nilai terkecil kedua atau terbesar kedua tanpa mengubah urutan asli array (in-place sorting), penelusuran dilakukan dengan membandingkan setiap elemen terhadap batas nilai ekstrem pertama yang sudah ditemukan sebelumnya. Menurut Munir (2016), pemisahan logika pencarian menggunakan fungsi dan prosedur dengan parameter keluaran (pass-by-pointer di Go) menjaga modularitas program sekaligus memastikan kasus khusus—seperti seluruh elemen bernilai sama—dapat ditangani secara akurat menggunakan variabel penanda boolean.

<!-- Tambahkan poin A, B, C, ... atau sub-topik 1, 2, 3, ... sesuai kebutuhan modul -->

## Guided

### 1. minmax.go

```go
package main

import "fmt"

const MAX = 9999

type arrInt [MAX]int

func inputData(A *arrInt, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i])
	}
}

func printData(A arrInt, n int) {
	fmt.Println("Data:")
	for i := 0; i < n; i++ {
		if i > 0 {
			fmt.Print(" ")
		}
		fmt.Print(A[i])
	}
	fmt.Println()
}

func idxMin(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] < A[idx] {
			idx = i
		}
	}
	return idx
}

func idxMax(A arrInt, n int) int {
	idx := 0
	for i := 1; i < n; i++ {
		if A[i] > A[idx] {
			idx = i
		}
	}
	return idx
}

func keduaTerkecil(A arrInt, n int, min int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] > min {
			if !*ada || A[i] < *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func keduaTerbesar(A arrInt, n int, maks int, ada *bool, nilai *int) {
	*ada = false
	for i := 0; i < n; i++ {
		if A[i] < maks {
			if !*ada || A[i] > *nilai {
				*nilai = A[i]
				*ada = true
			}
		}
	}
}

func main() {
	var n int
	var A arrInt

	fmt.Scan(&n)
	if n < 1 || n > MAX {
		return
	}

	inputData(&A, n)
	printData(A, n)

	minIdx := idxMin(A, n)
	maxIdx := idxMax(A, n)
	minVal := A[minIdx]
	maxVal := A[maxIdx]

	fmt.Printf("Nilai terkecil: %d (indeks ke-%d)\n", minVal, minIdx)
	fmt.Printf("Nilai terbesar: %d (indeks ke-%d)\n", maxVal, maxIdx)

	var adaKeduaMin, adaKeduaMax bool
	var keduaMin, keduaMax int

	keduaTerkecil(A, n, minVal, &adaKeduaMin, &keduaMin)
	if adaKeduaMin {
		fmt.Printf("Terkecil kedua: %d\n", keduaMin)
	} else {
		fmt.Println("Terkecil kedua: tidak ada")
	}

	keduaTerbesar(A, n, maxVal, &adaKeduaMax, &keduaMax)
	if adaKeduaMax {
		fmt.Printf("Terbesar kedua: %d\n", keduaMax)
	} else {
		fmt.Println("Terbesar kedua: tidak ada")
	}
}
```
#### Deskripsi
Program ini mencari nilai terkecil, terbesar, terkecil kedua, dan terbesar kedua tanpa melakukan pengurutan (sorting) pada array.


## Unguided

### 1. penonton.go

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
```

##### Output
<!-- Path relatif dari readme.md ke folder unguided/[nama_soal]/output.png, contoh: -->
![Screenshot Output Unguided](/praktikum/13-searching/unguided/penonton/output.png)


#### Deskripsi
Program ini mencari penonton kursi ganjil dengan nomor kursi terkecil dan penonton kursi genap dengan nomor kursi terbesar menggunakan inisialisasi indeks -1.




## Kesimpulan
Berdasarkan praktikum Modul 13 yang telah dilakukan, algoritma pencarian nilai ekstrem (Find Min Max) berbasis penelusuran sekuensial dan penyimpanan indeks terbukti efektif untuk menemukan nilai minimum, maksimum, serta nilai ekstrem kedua tanpa perlu mengurutkan elemen array. Penggunaan nilai penanda -1 pada pencarian bersyarat dan parameter pointer pada prosedur di bahasa Go juga berhasil menangani kondisi batas secara akurat, seperti ketika tidak ditemukan elemen yang memenuhi kriteria atau ketika seluruh elemen dalam array bernilai identik.
## Referensi
1. Cormen, T. H., Leiserson, C. E., Rivest, R. L., & Stein, C. (2022). Introduction to Algorithms (4th ed.). Cambridge: MIT Press. Diakses pada 9 Desember 2026 melalui https://mitpress.mit.edu/9780262046305/introduction-to-algorithms/

2. Munir, R. (2016). Algoritma dan Pemrograman dalam Bahasa Pascal, C, dan C++ (Edisi Keenam). Bandung: Informatika. Diakses pada 9 Desember 2026 melalui https://informatika.stei.itb.ac.id/~rinaldi.munir/Buku/Algoritma%20dan%20Pemrograman/

3. Sedgewick, R., & Wayne, K. (2011). Algorithms (4th ed.). Boston: Addison-Wesley Professional. Diakses pada 9 Desember 2026 melalui https://algs4.cs.princeton.edu/home/
