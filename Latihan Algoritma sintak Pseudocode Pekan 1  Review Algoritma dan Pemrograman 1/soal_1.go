package main

import "fmt"

func main() {
	var max int
	var input int
	var n int
	var i int = 0
	fmt.Scan(&n)
	for ; i < n; i++ {
		fmt.Scan(&input)
		if i == 0 || input > max {
			max = input
		}
	}
	fmt.Println(max)
}
