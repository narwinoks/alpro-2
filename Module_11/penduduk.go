package main

import "fmt"

type resident struct {
	name         string
	yearOfBirth  int
	placeOfBirth string
}
type residents [10000]resident

func main() {
	var residents residents
	var n, yearSearch int
	fmt.Print("Input Many Data :")
	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Println("Name   --  Year Of Birth -- PlaceOfBirth")
		fmt.Scan(&residents[i].name, &residents[i].yearOfBirth, &residents[i].placeOfBirth)
	}
	fmt.Print("Search Year :")
	fmt.Scan(&yearSearch)
	low := 0
	hight := n - 1
	foundIndex := -1
	for low <= hight {
		mid := (low + hight) / 2
		if residents[mid].yearOfBirth == yearSearch {
			foundIndex = mid
			break
		} else if residents[mid].yearOfBirth < yearSearch {
			low = mid + 1
		} else {
			hight = mid - 1
		}
	}
	if foundIndex != -1 {
		foundData := residents[foundIndex]
		fmt.Println(foundData.name)
		fmt.Println(foundData.yearOfBirth)
		fmt.Println(foundData.placeOfBirth)
		fmt.Println("ditemukan di index ", foundIndex)
	} else {
		fmt.Println("Data Tidak Ditemukan")
	}
}
