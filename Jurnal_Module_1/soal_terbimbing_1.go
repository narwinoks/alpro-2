package main

import "fmt"

func main() {
	var kendaraan string
	var jarak float64
	var kecepatan, intervalIst, durasiIst int
	var biaya, bensin float64
	var waktu int

	fmt.Scan(&kendaraan, &jarak, &kecepatan, &intervalIst, &durasiIst)
	bensin = hitungBensin(kendaraan, jarak)
	biaya = hitungBiaya(kendaraan, bensin, jarak)
	waktu = hitungDurasi(jarak, kecepatan, intervalIst, durasiIst)
	fmt.Printf("%.2f liter\n", bensin)
	fmt.Printf("IDR %.2f\n", biaya)
	fmt.Printf("%d jam %d menit\n", waktu/60, waktu%60)

}

func hitungBensin(jenis string, jarak float64) float64 {
	var efesiensi float64
	if jenis == "minibus" {
		efesiensi = 12.0
	} else {
		efesiensi = 6.0
	}
	return jarak / efesiensi
}
func hitungBiaya(jenis string, bensin float64, jarak float64) float64 {
	var hargaBbm, tarifSupir, biayaBbm, upahSupir float64
	if jenis == "minibus" {
		hargaBbm = 10000.0
		tarifSupir = 5000.0
	} else {
		hargaBbm = 13000.0
		tarifSupir = 10000.0
	}
	biayaBbm = bensin * hargaBbm
	upahSupir = jarak * tarifSupir
	return biayaBbm + upahSupir
}
func hitungDurasi(jarak float64, kecepatan int, interval int, durasi int) int {
	var waktuJalanMenit, totalIstirahat int
	waktuJalanMenit = int(jarak/float64(kecepatan)) * 60
	var jumlahIstirahat = 0
	if interval > 0 {
		jumlahIstirahat = int(jarak-1) / interval
	}
	totalIstirahat = jumlahIstirahat * durasi
	return totalIstirahat + waktuJalanMenit
}
