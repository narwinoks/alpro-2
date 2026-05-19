package main

import (
	"fmt"
)

const N int = 10

type archer struct {
	nama  string
	hasil [N]int
}

func decider(p1, p2 archer, poin1, poin2 *int) {
	*poin1 = 0
	*poin2 = 0
	streak1 := 0
	streak2 := 0

	for i := 0; i < N; i++ {
		*poin1 += p1.hasil[i]
		*poin2 += p2.hasil[i]

		if p1.hasil[i]-p2.hasil[i] >= 6 {
			*poin1 += 3
		} else if p2.hasil[i]-p1.hasil[i] >= 6 {
			*poin2 += 3
		}

		if p1.hasil[i] >= 9 {
			streak1++
			if streak1 == 3 {
				*poin1 += 5
				streak1 = 0
			}
		} else {
			streak1 = 0
		}

		// Cek bonus beruntun >= 9 untuk archer 2
		if p2.hasil[i] >= 9 {
			streak2++
			if streak2 == 3 {
				*poin2 += 5
				streak2 = 0
			}
		} else {
			streak2 = 0
		}
	}
}

// Prosedur menampilkan format array
func printPoin(p archer) {
	fmt.Print("(")
	for i := 0; i < N; i++ {
		fmt.Print(p.hasil[i])
		if i < N-1 {
			fmt.Print(", ")
		}
	}
	fmt.Println(")")
}

func main() {
	var p1, p2 archer
	var skor1, skor2 int

	fmt.Scan(&p1.nama)
	for i := 0; i < N; i++ {
		fmt.Scan(&p1.hasil[i])
	}

	fmt.Scan(&p2.nama)
	for i := 0; i < N; i++ {
		fmt.Scan(&p2.hasil[i])
	}

	decider(p1, p2, &skor1, &skor2)

	if skor1 > skor2 {
		fmt.Printf("Pemenang : %s\n", p1.nama)
		printPoin(p1)
		fmt.Printf("Total poin : %d\n", skor1)
	} else if skor2 > skor1 {
		fmt.Printf("Pemenang : %s\n", p2.nama)
		printPoin(p2)
		fmt.Printf("Total poin : %d\n", skor2)
	} else {
		fmt.Println("Draw")
		fmt.Printf("Poin %s : %d\n", p1.nama, skor1)
		fmt.Printf("Poin %s : %d\n", p2.nama, skor2)
	}
}
