package main

import "fmt"

const NMAX = 99

type Report struct {
	matkul string
	nilai  int
}
type TabReport [NMAX]Report

func main() {
	var data TabReport
	var n, x int
	var found bool = false
	fmt.Print("Masukan Banyak Mata Kuliah : ")
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Println("Mata Kuliah  ---- Nilai")
		fmt.Scan(&data[i].matkul, &data[i].nilai)
	}
	fmt.Print("Masukan Nilai Yang Dicari :")
	fmt.Scan(&x)
	//cari data
	for i := 0; i <= n; i++ {
		if data[i].nilai == x {
			fmt.Printf("%s %d\n", data[i].matkul, data[i].nilai)
			found = true
		}
	}
	if found {
		fmt.Println("Data ditemukan!")
	} else {
		fmt.Println("Data tidak ditemukan")
	}
}
