package main

import (
	"fmt"
)

func validasiPassword(pass string) bool {
	if len(pass) < 8 {
		return false
	}

	adaBesar := false
	adaKecil := false
	adaAngka := false

	for i := 0; i < len(pass); i++ {
		char := pass[i]

		if char >= 'A' && char <= 'Z' {
			adaBesar = true
		} else if char >= 'a' && char <= 'z' {
			adaKecil = true
		} else if char >= '0' && char <= '9' {
			adaAngka = true
		}
	}

	return adaBesar && adaKecil && adaAngka
}

func main() {
	var passwordInput string
	fmt.Print("Masukkan password: ")
	fmt.Scan(&passwordInput)

	if validasiPassword(passwordInput) {
		fmt.Println("VALID")
	} else {
		fmt.Println("TIDAK VALID")
	}
}
