package main

import "fmt"

const MaxProductToInput = 100

type product struct {
	name  string
	price int
}

func readData(A *[MaxProductToInput]product, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].name, &A[i].price)
	}
}
func showData(A [MaxProductToInput]product, n int) {
	fmt.Printf("%-25s%-10s\n", "Produk", "Harga")
	for i := 0; i <= n; i++ {
		fmt.Printf("%-25s%-10d\n", A[i].name, A[i].price)
	}
}
func showMinMaxData(A [MaxProductToInput]product, n int) {
	var maxIdx int = 0
	var minIdx int = 0
	for i := 1; i < n; i++ {
		if A[i].price > A[maxIdx].price {
			maxIdx = i
		}

		if A[i].price < A[minIdx].price {
			minIdx = i
		}
	}
	fmt.Printf("Produk Termahal: %s dengan harga %d\n", A[maxIdx].name, A[maxIdx].price)
	fmt.Printf("Produk Termurah: %s dengan harga %d\n", A[minIdx].name, A[minIdx].price)
}

func main() {
	var n int
	var p [MaxProductToInput]product
	fmt.Scan(&n)
	readData(&p, n)
	showData(p, n)
	showMinMaxData(p, n)
}
