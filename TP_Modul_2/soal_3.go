package main

import "fmt"

func main() {
	var search int
	fmt.Scan(&search)
	var number int
	var position int = 1
	var isFound bool = false
	var returnPosition int

	for {
		fmt.Scan(&number)
		if number == 0 {
			break
		}
		if !isFound && number == search {
			isFound = true
			returnPosition = position
		}
		position++
	}
	if isFound {
		fmt.Println(returnPosition)
	} else {
		fmt.Println("TIDAK ADA")
	}
}
