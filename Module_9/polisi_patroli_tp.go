package main

import "fmt"

type game struct {
	nama     string
	populasi float64
	nilai    int
}
type tabGame [20]game

func main() {
	var n, k int
	fmt.Scan(&n, &k)
	var cities tabGame
	for i := 0; i < n; i++ {
		var cityName string
		fmt.Scan(&cityName)

		pendudukKota := k / 10

		k = k - pendudukKota

		last3Digits := pendudukKota % 1000

		tingkatKejahatan := float64(last3Digits) * 0.025

		cities[i].nama = cityName
		cities[i].nilai = pendudukKota
		cities[i].populasi = tingkatKejahatan
	}

	for i := 0; i < n; i++ {
		if cities[i].populasi > 5.0 {
			fmt.Printf("%s dengan tingkat kejahatan: %.2f%%\n", cities[i].nama, cities[i].populasi)
		}
	}
}
