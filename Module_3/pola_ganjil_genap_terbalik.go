package main

import (
	"fmt"
)

func prosesPola(n int) {
	var reversedNumber, finalResult int
	reversedNumber = reverseAngka(n)
	finalResult = ambilGabungkanTigaDigit(reversedNumber)
	fmt.Println(finalResult)
}

func reverseAngka(x int) int {
	var rev int = 0
	for x > 0 {
		rev = rev*10 + x%10
		x /= 10
	}
	return rev
}

func ambilGabungkanTigaDigit(x int) int {
	if x < 1000 {
		return reverseAngka(x)
	}

	rest := x / 1000
	last3 := x % 1000

	d1 := last3 % 10
	d2 := (last3 / 10) % 10
	d3 := (last3 / 100) % 10
	reversedLast3 := d1*100 + d2*10 + d3

	return rest*1000 + reversedLast3
}

func cekGanjilGenap(x int) {
	odd := 0
	even := 0
	temp := x

	for temp > 0 {
		digit := temp % 10
		if digit%2 == 0 {
			even++
		} else {
			odd++
		}
		temp /= 10
	}

	if odd > even {
		fmt.Println("Valid")
	} else {
		fmt.Println("Invalid")
	}
}
 	
func main() {
	var n, reversed, finalResult int

	fmt.Scan(&n)

	reversed = reverseAngka(n)
	finalResult = ambilGabungkanTigaDigit(reversed)
	prosesPola(n)
	cekGanjilGenap(finalResult)
}
