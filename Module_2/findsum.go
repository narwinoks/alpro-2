package main

import (
	"fmt"
)

func findSum(x int, target int, d1 *int, d2 *int, found *bool) {
	*found = false
	var digits []int
	var temp int
	temp = x

	for temp > 0 {
		digits = append(digits, temp%10)
		temp = temp / 10
	}

	for i := 0; i < len(digits); i++ {
		for j := i + 1; j < len(digits); j++ {
			if digits[i]+digits[j] == target {
				*d1 = digits[i]
				*d2 = digits[j]
				*found = true
				return
			}
		}
	}
}

func main() {
	var x, target int
	fmt.Scan(&x, &target)

	var d1, d2 int
	var found bool

	findSum(x, target, &d1, &d2, &found)

	if found {
		fmt.Printf("%d %d\n", d1, d2)
	} else {
		fmt.Println("Tidak ada pasangan digit yang memenuhi.")
	}
}
