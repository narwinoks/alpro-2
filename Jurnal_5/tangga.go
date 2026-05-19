package main

import "fmt"

func cetakSpasi(jumlah int) {
	if jumlah <= 0 {
		return
	}
	fmt.Print(" ")
	cetakSpasi(jumlah - 1)
}
func helperTangga(n int, tingkatSaatIni int) {
	var jumlahSpasi int
	if tingkatSaatIni > n {
		return
	}
	if tingkatSaatIni == 1 {
		fmt.Println("__")
	} else {
		jumlahSpasi = (tingkatSaatIni - 1) * 2
		cetakSpasi(jumlahSpasi)
		fmt.Println("|_")
	}
	helperTangga(n, tingkatSaatIni+1)
}
func polaTangga(n int) {
	helperTangga(n, 1)
}
func main() {
	var n int
	fmt.Scan(&n)
	polaTangga(n)
}
