package main

import "fmt"

const NMAX = 1000

type player struct {
	nickname string
	score    int
}
type tabPlayer [NMAX]player

func main() {
	var nData, skorCari, idxFound int
	fmt.Scan(&nData)
	var A tabPlayer
	inputData(&A, nData)
	fmt.Scan(&skorCari)
	idxFound = searchData(A, nData, skorCari)
	if idxFound != -1 {
		fmt.Println("Player ditemukan !")
		fmt.Printf("Nickname : %s\nScore : %d\n", A[idxFound].nickname, A[idxFound].score)
	} else {
		fmt.Printf("Player dengan skor \"%d\" tidak ditemukan !\n", skorCari)
	}
}
func inputData(A *tabPlayer, n int) {
	var i int
	for i = 0; i < n; i++ {
		fmt.Scan(&A[i].nickname, &A[i].score)
	}
}

func searchData(A tabPlayer, n int, key int) int {
	var i int
	for i = 0; i < n; i++ {
		if A[i].score == key {
			return i
		}
	}
	return -1
}
