package main

import (
	"fmt"
)

func countDigit(n int) int {
	if n < 10 {
		return 1
	}
	return 1 + countDigit(n/10)
}

func getNumber(n int, i int) int {
	if i == 1 {
		return n % 10
	}
	return getNumber(n/10, i-1)
}

func checkFirstLast(n int) bool {
	digitTerakhir := getNumber(n, 1)
	totalDigit := countDigit(n)
	digitPertama := getNumber(n, totalDigit)

	return digitPertama == digitTerakhir
}

func sumDigit(n int) int {
	if n == 0 {
		return 0
	}
	return (n % 10) + sumDigit(n/10)
}

func main() {
	var n int
	fmt.Print("Masukkan bilangan identifikasi pesawat (N): ")
	fmt.Scan(&n)

	jumlahDigit := countDigit(n)

	if n > 100 && jumlahDigit%2 != 0 {

		posisiTengah := (jumlahDigit / 2) + 1
		digitTengah := getNumber(n, posisiTengah)

		prima := digitTengah == 2 || digitTengah == 3 || digitTengah == 5 || digitTengah == 7

		if !checkFirstLast(n) {
			fmt.Println("Status: Berisiko")
		} else if !prima {
			fmt.Println("Status: Biasa")
		} else if sumDigit(n)%3 != 0 {
			fmt.Println("Status: Tidak layak terbang")
		} else {
			fmt.Println("Status: Spesial")
		}

	} else {
		fmt.Println("Error: Input tidak valid. N harus > 100 dan jumlah digit harus ganjil.")
	}
}
