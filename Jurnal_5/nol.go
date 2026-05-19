package main

import "fmt"

func keluarNol(n int) int {
	var digitTerakhir, sisaBilangan int
	if n == 0 {
		return 0
	}
	digitTerakhir = n % 10
	sisaBilangan = keluarNol(n / 10)
	if digitTerakhir == 0 {
		return sisaBilangan
	}
	return sisaBilangan*10 + digitTerakhir
}
func hitungNol(n int) int {
	if n == 0 {
		return 0
	}
	if n%10 == 0 {
		return 1 + hitungNol(n/10)
	}
	return hitungNol(n / 10)
}
func cekDigitPertama(n int) int {
	if n < 10 {
		return n
	}
	return cekDigitPertama(n / 10)
}
func main() {
	var n int
	fmt.Scan(&n)
	if cekDigitPertama(n) == 0 {
		fmt.Println("ANGKA TIDAK VALID")
	} else {
		fmt.Printf("Nilai baru: %d\n", keluarNol(n))
		fmt.Printf("Jumlah angka 0: %d\n", hitungNol(n))
	}
}
