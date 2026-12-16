package main

import "fmt"

const NMAX = 100

type coder struct {
	name  string
	score int
}

type coders [NMAX]coder

func insertSorted(A *coders, idx int, newCoder coder) {
	j := idx - 1
	for j >= 0 && A[j].score < newCoder.score {
		A[j+1] = A[j]
		j--
	}
	A[j+1] = newCoder
}

func printLeaderboard(A coders, filled, N int) {
	fmt.Printf("TOP %d CODERS\n", N)
	for i := 0; i < N; i++ {
		if i < filled {
			fmt.Printf("%d. %s (score %d)\n", i+1, A[i].name, A[i].score)
		} else {
			fmt.Printf("%d. - (score 0)\n", i+1)
		}
	}
}

func main() {
	var A coders
	var n int
	var newCoder coder

	fmt.Scan(&n)
	fmt.Println("======================================")
	for i := 0; i < n; i++ {
		fmt.Scan(&newCoder.name, &newCoder.score)
		insertSorted(&A, i, newCoder)
		fmt.Println("======================================")
		fmt.Printf("Leaderboard setelah input ke-%d:\n", i+1)
		printLeaderboard(A, i+1, n)
		fmt.Println("======================================")
	}
}