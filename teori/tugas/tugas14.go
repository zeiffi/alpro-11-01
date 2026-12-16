package main

import "fmt"

const NMAX int = 100

type Monster struct {
	nama    string
	hp      int
	attack  int
	defense int
	speed   int
}

type tabMonster [NMAX]Monster

func prosesDataMonster(T tabMonster, n int, x string, maxNama, minNama *string, idxKetemu *int) {
	var i, maxIdx, minIdx int

	maxIdx = 0
	minIdx = 0
	*idxKetemu = -1

	for i = 0; i < n; i++ {
		if T[i].hp > T[maxIdx].hp {
			maxIdx = i
		}
		if T[i].hp < T[minIdx].hp {
			minIdx = i
		}
		if T[i].nama == x {
			*idxKetemu = i
		}
	}

	*maxNama = T[maxIdx].nama
	*minNama = T[minIdx].nama
}

func main() {
	var data tabMonster
	var n, i, idx int
	var cariNama, namaMax, namaMin string

	// Input jumlah monster
	fmt.Scan(&n)

	// Input data n monster
	for i = 0; i < n; i++ {
		fmt.Scan(&data[i].nama, &data[i].hp, &data[i].attack, &data[i].defense, &data[i].speed)
	}

	// Input nama monster yang dicari (x)
	fmt.Scan(&cariNama)

	// Panggil prosedur
	prosesDataMonster(data, n, cariNama, &namaMax, &namaMin, &idx)

	// Cetak keluaran sesuai format soal
	fmt.Println(namaMax)
	fmt.Println(namaMin)
	if idx != -1 {
		fmt.Println(data[idx].nama, data[idx].hp, data[idx].attack, data[idx].defense, data[idx].speed)
	} else {
		fmt.Println("Monster tidak ditemukan")
	}
}