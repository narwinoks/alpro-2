package main

import "fmt"

const NMAXINPUT = 1001

type students [NMAXINPUT]string

func main() {
	var inputStudents students
	var n int
	var search string

	fmt.Scan(&n)
	for i := 0; i < n; i++ {
		fmt.Println("Input Student Name : ")
		fmt.Scan(&inputStudents[i])
	}
	fmt.Println("Input Student Search Value :")
	fmt.Scan(&search)
	low := 0
	high := n - 1
	foundIndex := -1
	for low <= high {
		mid := (low + high) / 2
		if inputStudents[mid] == search {
			foundIndex = mid
			break
		} else if inputStudents[mid] < search {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}
	if foundIndex != -1 {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", foundIndex+1)
	} else {
		fmt.Println("Murid tidak terdaftar")
	}
}
