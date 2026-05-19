package main

import "fmt"

func validateNumber(x int) {
	var d int
	var seen3, seen5, seen2 bool
	isValid := true

	for x > 0 && isValid {
		d = x % 10

		if (d == 7 && seen3) || (d == 0 && seen5) || (d == 6 && seen2) {
			isValid = false
		}

		if d == 3 {
			seen3 = true
		} else if d == 5 {
			seen5 = true
		} else if d == 2 {
			seen2 = true
		}

		x = x / 10
	}

	if isValid {
		fmt.Println("BILANGAN VALID")
	} else {
		fmt.Println("BILANGAN TIDAK VALID")
	}
}

func main() {
	var n int
	fmt.Scan(&n)
	validateNumber(n)
}
