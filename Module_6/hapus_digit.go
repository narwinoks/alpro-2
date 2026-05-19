package main

import "fmt"

func jumlahDigit(n int) int {
	if n < 10 {
		return 1
	}
	return 1 + jumlahDigit(n/10)
}
func hapusGanjil(n int, curr int, del int) int {
	var digitTerakhir int
	if n == 0 {
		return 0

	}
	digitTerakhir = n % 10

	if curr == del {
		return hapusGanjil(n/10, curr-1, del)
	}
	return hapusGanjil(n/10, curr-1, del)*10 + digitTerakhir

}

func hapusGenap(n int, curr int, del1 int, del2 int) int {
	var digitTerakhir int
	if n == 0 {
		return 0
	}
	digitTerakhir = n % 10
	if curr == del1 || curr == del2 {
		return hapusGenap(n/10, curr-1, del1, del2)
	}
	return hapusGenap(n/10, curr-1, del1, del2)*10 + digitTerakhir
}
func main() {
	var n, hasil, panjang, posisiHapus, posisiHapus1, posisiHapus2 int
	fmt.Scan(&n)
	panjang = jumlahDigit(n)
	if panjang <= 2 {
		fmt.Println("INPUT ERROR")
	} else if panjang%2 != 0 {
		posisiHapus = (panjang + 1) / 2
		hasil = hapusGanjil(n, panjang, posisiHapus)
		fmt.Println(hasil)
	} else {
		posisiHapus1 = panjang / 2
		posisiHapus2 = posisiHapus1 + 1
		hasil = hapusGenap(n, panjang, posisiHapus1, posisiHapus2)
		fmt.Println(hasil)
	}
}
