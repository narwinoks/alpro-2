package main

import "fmt"

func printMap(N, M int) {
	forbiddenCount := 0

	for i := 1; i <= N; i++ {
		for j := 1; j <= M; j++ {
			if (j*j)-(i*i) > N {
				fmt.Print("X ")
				forbiddenCount++
			} else {
				fmt.Printf("%d ", i*j)
			}
		}
		fmt.Println()
	}

	fmt.Printf("Ada %d wilayah terlarang\n", forbiddenCount)
}

func printLocation(a, b, Y int) {
	for i := 1; i <= a; i++ {
		for j := 1; j <= b; j++ {
			isForbidden := (j*j)-(i*i) > a

			if !isForbidden && (i*j) >= Y {
				fmt.Printf("(%d,%d), ", i, j)
			}
		}
	}
	fmt.Println()
}

func main() {
	var N, M, Y int

	fmt.Scan(&N, &M, &Y)
	printMap(N, M)
	fmt.Println("Wilayah yang dapat dikunjungi:")
	printLocation(N, M, Y)
}
