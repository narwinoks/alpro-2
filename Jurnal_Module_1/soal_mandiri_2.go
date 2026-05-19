package main

import "fmt"

func binaryToDecimal(binary int) int {
	if binary == 0 {
		return 0
	}
	return (binary % 10) + 2*binaryToDecimal(binary/10)
}
func main() {
	var binary, decimal int
	fmt.Scan(&binary)
	decimal = binaryToDecimal(binary)
	fmt.Println(decimal)
}
