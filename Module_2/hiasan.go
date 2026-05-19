package main

import (
	"fmt"
	"math"
)

func hitungLuasDaerah(panjang float64, luasSegitiga *float64, luasTotal *float64) {
	var luasPersegi,luasLingkaran float64
	luasPersegi = panjang * panjang

	*luasSegitiga = (3.0 * math.Sqrt(3.0) / 16.0) * luasPersegi

	luasLingkaran = (11.0 / 14.0) * luasPersegi

	*luasTotal = luasPersegi + *luasSegitiga + luasLingkaran
}
func main() {
	var n float64

	fmt.Scan(&n)

	var luasSegitiga, luasTotal float64

	hitungLuasDaerah(n, &luasSegitiga, &luasTotal)

	fmt.Printf("%.2f %.2f\n", luasSegitiga, luasTotal)
}
