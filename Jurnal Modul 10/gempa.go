package main

import "fmt"

type earthquake struct {
	name      string
	year      int
	magnitude float64
}
type earthquakes [12000]earthquake

func searchEarthquakes(A earthquakes, nInput int, search float64) {
	var countDataEarthquakes int = 0
	for i := 0; i < nInput; i++ {
		if A[i].magnitude == search {
			fmt.Printf("%s %d %g\n", A[i].name, A[i].year, A[i].magnitude)
			countDataEarthquakes++
		}
	}
	if countDataEarthquakes > 0 {
		fmt.Println("Data ditemukan!")
		fmt.Printf("Terdapat %d gempa dengan nilai magnitudo\n%g\n", countDataEarthquakes, search)
	} else {
		fmt.Println("Data tidak ditemukan!")
	}
}
func inputEarthquakes(A *earthquakes, n int) {
	for i := 0; i < n; i++ {
		fmt.Scan(&A[i].name, &A[i].year, &A[i].magnitude)
	}
}
func main() {
	var earthquakes earthquakes
	var nInput int
	var search float64
	fmt.Scan(&nInput)
	inputEarthquakes(&earthquakes, nInput)
	fmt.Scan(&search)
	searchEarthquakes(earthquakes, nInput, search)
}
