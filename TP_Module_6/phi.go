package main

import "fmt"

func leibniz(batas, i int) float64 {
	if i == batas {
		return 0
	} else if i%2 == 0 {
		return 4/(2*float64(i)+1) + leibniz(batas, i+1)
	} else {
		return -4/(2*float64(i)+1) + leibniz(batas, i+1)
	}
}

func main() {
	var n int
	fmt.Scan(&n)
	fmt.Printf("%.6f", leibniz(n, 0))
}
