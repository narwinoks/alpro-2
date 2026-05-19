package main

import (
	"fmt"
)

func hitungPoin(belanja int) int {
	if belanja < 50000 {
		return 0
	} else if belanja < 100000 {
		return 5
	} else if belanja < 200000 {
		return 10
	} else {
		return 20
	}
}

func prosesTransaksi(transaksiKe int, totalPoin int) {
	var belanja int

	fmt.Scan(&belanja)

	if belanja == 0 {
		fmt.Printf("Total Poin: %d\n", totalPoin)
		return
	}

	poin := hitungPoin(belanja)
	fmt.Printf("Transaksi %d: Belanja Rp %d, Poin: %d\n", transaksiKe, belanja, poin)

	prosesTransaksi(transaksiKe+1, totalPoin+poin)
}

func main() {
	prosesTransaksi(1, 0)
}
