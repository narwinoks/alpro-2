package main

import "fmt"

func hariKerja(hariMulai int, jumlahHari int) int {
	var hariBesok int
	if jumlahHari == 0 {
		return 0
	}
	hariBesok = hariMulai + 1
	if hariBesok > 7 {
		hariBesok = 1
	}
	//range senin sambai sabtu
	if hariMulai >= 1 && hariMulai <= 5 {
		return 1 + hariKerja(hariBesok, jumlahHari-1)
	}
	return hariKerja(hariBesok, jumlahHari-1)
}
func main() {
	var awal, total, hasil int
	fmt.Scan(&awal, &total)
	hasil = hariKerja(awal, total)
	fmt.Println(hasil)
}
