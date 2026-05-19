package main

import "fmt"

func printFactorial(n int) {
	if n <= 1 {
		fmt.Println(n)
		return
	}
	fmt.Print(n, " x ")
	printFactorial(n - 1)
}
func main() {
	// im create with recursive function not looping function
	var n int
	fmt.Scan(&n)
	printFactorial(n)
	fmt.Println()

}
