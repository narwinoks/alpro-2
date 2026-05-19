package main

import "fmt"

func countDigit(n int) int {
	if n < 10 {
		return 1
	}
	return 1 + countDigit(n/10)
}

func pangkat(x, p int) int {
	if p == 0 {
		return 1
	}
	return x * pangkat(x, p-1)
}

func armstrongCounter(n, d int) int {
	if n < 10 {
		return pangkat(n, d)
	}
	return pangkat(n%10, d) + armstrongCounter(n/10, d)
}

func sumDigit(n int) int {
	if n < 10 {
		return n
	}
	return (n % 10) + sumDigit(n/10)
}

func main() {
	var n int
	fmt.Scan(&n)

	jmlDigit := countDigit(n)
	totalArmstrong := armstrongCounter(n, jmlDigit)
	totalSum := sumDigit(n)

	isArmstrong := n == totalArmstrong
	isHarshad := n%totalSum == 0

	fmt.Printf("Bilangan Armstrong: %t\n", isArmstrong)
	fmt.Printf("Bilangan Harshad: %t\n", isHarshad)
	fmt.Println()

	if isArmstrong && isHarshad {
		fmt.Printf("Frekuensi layak pakai pada channel %d\n", totalSum)
	} else {
		fmt.Println("Frekuensi tidak layak pakai.")
	}
}
