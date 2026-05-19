package main

import (
	"fmt"
)

func isPrima(bilangan int) bool {
	if bilangan <= 1 {
		return false
	}
	for i := 2; i*i <= bilangan; i++ {
		if bilangan%i == 0 {
			return false
		}
	}
	return true
}

func sumAllDigit(bilangan int) int {
	sum := 0
	temp := bilangan
	for temp > 0 {
		sum += temp % 10
		temp /= 10
	}
	return sum
}

func sumUntilBeforeLimit(bil1 int, bil2 int, limit int) int {
	for bil1+bil2 < limit {
		bil1 += bil2
	}
	return bil1
}

func main() {
	var n int

	fmt.Scan(&n)

	var bilanganBaru int

	if n < 100 {
		digitTerakhir := n % 10
		if digitTerakhir == 0 {
			digitPertama := n
			for digitPertama >= 10 {
				digitPertama /= 10
			}
			bilanganBaru = sumUntilBeforeLimit(n, digitPertama, 1000)
		} else {
			bilanganBaru = sumUntilBeforeLimit(n, digitTerakhir, 1000)
		}
	} else if n >= 100 && n < 1000 {
		jumlahSemuaDigit := sumAllDigit(n)
		bilanganBaru = sumUntilBeforeLimit(n, jumlahSemuaDigit, 10000)
	} else {
		bilanganBaru = n
	}

	fmt.Printf("%d --> %d\n", n, bilanganBaru)
	if isPrima(bilanganBaru) {
		fmt.Println("PRIMA")
	} else {
		fmt.Println("BUKAN PRIMA")
	}
}
