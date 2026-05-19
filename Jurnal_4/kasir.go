package main

import (
	"fmt"
)

const NMAX int = 100

type Barang struct {
	nama     string
	harga    int
	qty      int
	subtotal int
}

type TabBarang [NMAX]Barang

func inputTransaksi(T *TabBarang, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&T[i].nama, &T[i].harga, &T[i].qty)
		T[i].subtotal = T[i].harga * T[i].qty
	}
}

func cetakStruk(T TabBarang, n int) {
	var grandTotal int = 0

	fmt.Println("Struk Belanja")
	fmt.Printf("%-20s | %-12s | %-5s | %s\n", "Nama Barang", "Harga Satuan", "Qty", "Total Harga")
	fmt.Println("---------------------+--------------+-------+-------------")

	for i := 0; i < n; i++ {
		fmt.Printf("%-20s | Rp. %8d | %5d | Rp. %7d\n", T[i].nama, T[i].harga, T[i].qty, T[i].subtotal)
		grandTotal += T[i].subtotal
	}

	fmt.Println("---------------------+--------------+-------+-------------")
	fmt.Printf("Total Bayar: Rp.%d\n", grandTotal)
}

func main() {
	var keranjang TabBarang
	var nBarang int

	fmt.Scan(&nBarang)

	inputTransaksi(&keranjang, nBarang)
	cetakStruk(keranjang, nBarang)
}
