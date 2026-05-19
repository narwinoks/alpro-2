package main

import "fmt"

type Item struct {
	Nama  string
	Harga int
}

func main() {
	var n int
	fmt.Scan(&n)
	if n <= 0 {
		return
	}
	items := make([]Item, n)
	for i := 0; i < n; i++ {
		fmt.Print("Nama item: ")
		fmt.Scan(&items[i].Nama)

		fmt.Print("Harga item: ")
		fmt.Scan(&items[i].Harga)
	}
	idxTermahal := 0
	idxTermurah := 0
	fmt.Printf("\n%-20s %s\n", "Nama Item", "Harga")
	for i := 0; i < n; i++ {
		fmt.Printf("%-20s %d\n", items[i].Nama, items[i].Harga)

		if items[i].Harga > items[idxTermahal].Harga {
			idxTermahal = i
		}

		if items[i].Harga < items[idxTermurah].Harga {
			idxTermurah = i
		}
	}
	fmt.Println()
	fmt.Printf("Item termahal %s\n", items[idxTermahal].Nama)
	fmt.Printf("Item termurah %s\n", items[idxTermurah].Nama)
}
