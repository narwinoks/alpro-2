package main

import "fmt"

const MAXINPUTMAHASISWA = 99

type student struct {
	name      string
	ipk       float64
	predicate string
}
type students [MAXINPUTMAHASISWA]student

func showDataPredicateIpk(arr *students, n int) {
	if n <= 0 {
		return
	}

	for i := 0; i < n; i++ {
		if arr[i].ipk >= 3.91 {
			arr[i].predicate = "Summa Cumlaude"
		} else if arr[i].ipk >= 3.51 {
			arr[i].predicate = "Cumlaude"
		} else if arr[i].ipk >= 3.00 {
			arr[i].predicate = "Biasa"
		} else {
			arr[i].predicate = "Rendah"
		}
	}

	fmt.Printf("%-10s %-7s %s\n", "Nama", "IPK", "predicate")

	for i := 0; i < n; i++ {
		fmt.Printf("%-10s %-7.2f %s\n", arr[i].name, arr[i].ipk, arr[i].predicate)
	}

	idxMax := 0
	idxMin := 0

	for i := 1; i < n; i++ {
		if arr[i].ipk > arr[idxMax].ipk {
			idxMax = i
		}
		if arr[i].ipk < arr[idxMin].ipk {
			idxMin = i
		}
	}

	fmt.Println()
	fmt.Printf("IPK Tertinggi: %s (%.2f)\n", arr[idxMax].name, arr[idxMax].ipk)
	fmt.Printf("IPK Terendah : %s (%.2f)\n", arr[idxMin].name, arr[idxMin].ipk)
}
func main() {
	var n int
	var data students
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Scan(&data[i].name, &data[i].ipk)
	}
	showDataPredicateIpk(&data, n)
}
