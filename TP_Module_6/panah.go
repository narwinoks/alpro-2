package main

import "fmt"

func cetakSpasi(n int) string {
	if n <= 0 {
		return ""
	}
	return " " + cetakSpasi(n-1)
}

func cetakBaris(spasi int) string {
	return cetakSpasi(spasi) + ">>\n"
}

func turun(curr, n int) string {
	if curr > n {
		return ""
	}
	return cetakBaris(curr) + turun(curr+1, n)
}

func naik(curr, n int) string {
	if curr < n {
		return ""
	}
	return cetakBaris(curr) + naik(curr-1, n)
}

func main() {
	var n int
	fmt.Scan(&n)

	if n > 1 {
		fmt.Print(turun(0, n-1))
		fmt.Print(naik(n-2, 0))
	}
}
