package main

import "fmt"

func isPeak(n int) bool {
	var digitKanan, digitKiri, digitTengah int
	if n < 100 {
		return false
	}
	digitKanan = n % 10
	digitTengah = (n / 10) % 10
	digitKiri = (n / 100) % 10
	if digitTengah > digitKiri && digitTengah > digitKanan {
		return true
	}
	return false
}
func main() {
	var n int
	fmt.Scan(&n)
	if isPeak(n) {
		fmt.Println("TRUE")
	} else {
		fmt.Println("FALSE")
	}
}
