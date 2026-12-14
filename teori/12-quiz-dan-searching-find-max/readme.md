# Teori — Pekan 12

Quiz dan Searching (Find Max)

package main

import "fmt"

type Pembalap struct {
	nama     string
	waktuLap float64
	topSpeed int
	pitStop  int
	poin     int
}

const NMAX = 100

type tabPembalap [NMAX]Pembalap

func cariEkstrim(T tabPembalap, n int) (string, string, Pembalap) {
	var idxMaxSpeed, idxMinSpeed, idxMinLap int
	var i int

	idxMaxSpeed = 0
	idxMinSpeed = 0
	idxMinLap = 0

	for i = 1; i < n; i++ {
		if T[i].topSpeed > T[idxMaxSpeed].topSpeed {
			idxMaxSpeed = i
		}
		if T[i].topSpeed < T[idxMinSpeed].topSpeed {
			idxMinSpeed = i
		}
		if T[i].waktuLap < T[idxMinLap].waktuLap {
			idxMinLap = i
		}
	}

	return T[idxMaxSpeed].nama, T[idxMinSpeed].nama, T[idxMinLap]
}

func main() {
	var data tabPembalap
	var n, i int
	var namaMaxSpeed, namaMinSpeed string
	var pembalapTercepat Pembalap

	fmt.Scan(&n)
	if n == 0 {
		fmt.Println("Data kosong")
	} else {
		for i = 0; i < n; i++ {
			fmt.Scan(&data[i].nama, &data[i].waktuLap, &data[i].topSpeed, &data[i].pitStop, &data[i].poin)
		}

		namaMaxSpeed, namaMinSpeed, pembalapTercepat = cariEkstrim(data, n)

		fmt.Println(namaMaxSpeed)
		fmt.Println(namaMinSpeed)
		fmt.Printf("%s %.2f %d %d %d\n",
			pembalapTercepat.nama,
			pembalapTercepat.waktuLap,
			pembalapTercepat.topSpeed,
			pembalapTercepat.pitStop,
			pembalapTercepat.poin)
	}
}