package main

import "fmt"

func primeSeries(n int) {
	if n == 1 || n == 0 {
		return
	}
	primeSeries(n - 1)
	if isPrime(n, 2) {
		fmt.Print(n, " ")
	}
}
func isPrime(n int, i int) bool {
	if n < 2 {
		return false
	}
	if i*i > n {
		return true
	}
	if n%i == 0 {
		return false
	}
	return isPrime(n, i+1)
}
func main() {
	var n int
	fmt.Scan(&n)
	primeSeries(n)
}
