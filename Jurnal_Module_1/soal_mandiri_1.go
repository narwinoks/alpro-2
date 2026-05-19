package main

import "fmt"

func main() {
	var panjangKaki, lebarKaki, tinggiKaki int
	var pInci, lInci, tInci, volume, luasPermukaan, rusuk float64
	fmt.Scan(&panjangKaki, &lebarKaki, &tinggiKaki)

	pInci = konversiKakiKeInci(panjangKaki)
	lInci = konversiKakiKeInci(lebarKaki)
	tInci = konversiKakiKeInci(tinggiKaki)

	volume = hitungVolume(pInci, lInci, tInci)
	luasPermukaan = hitungLuasPermukaan(pInci, lInci, tInci)
	rusuk = hitungRusuk(pInci, lInci, tInci)

	fmt.Printf("Panjang = %.2f inci\n", pInci)
	fmt.Printf("Lebar = %.2f inci\n", lInci)
	fmt.Printf("Tinggi = %.2f inci\n", tInci)
	fmt.Printf("Volume = %.2f inci^3\n", volume)
	fmt.Printf("Luas Permukaan = %.2f inci^2\n", luasPermukaan)
	fmt.Printf("Rusuk = %.2f inci\n", rusuk)
}

func konversiKakiKeInci(kaki int) float64 {
	var cm float64
	cm = float64(kaki) * 32.74
	return cm / 2.54
}

func hitungVolume(panjang, lebar, tinggi float64) float64 {
	return panjang * lebar * tinggi
}

func hitungLuasPermukaan(panjang, lebar, tinggi float64) float64 {
	return 2 * ((panjang * lebar) + (panjang * tinggi) + (lebar * tinggi))
}

func hitungRusuk(panjang, lebar, tinggi float64) float64 {
	return 4 * (panjang + lebar + tinggi)
}
