package main

import "fmt"

func validSolution(x int) bool {
	var digitsSeen [10]bool

	for i := 0; i < 9; i++ {
		currentDigit := x % 10

		if currentDigit == 0 || digitsSeen[currentDigit] {
			return false
		}

		digitsSeen[currentDigit] = true
		x = x / 10
	}
	return true
}

func main() {
	var n int

	fmt.Scan(&n)

	fmt.Println(validSolution(n))
}
