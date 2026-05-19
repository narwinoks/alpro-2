package main

import "fmt"

type student struct {
	nim, name string
	grade     float64
}

const NMAXStudent = 99

type students [NMAXStudent]student

func main() {
	var cleanData students
	var countCleanData int
	var tempName, tempNim string
	var tempGrade float64

	for {
		fmt.Print("Enter student nim :")
		fmt.Scan(&tempNim)
		if tempNim == "STOP" {
			break
		}
		fmt.Print("Enter student name :")
		fmt.Scan(&tempName)
		fmt.Print("Enter student grade :")
		fmt.Scan(&tempGrade)

		isDuplicateStudent := false
		for i := 0; i < countCleanData; i++ {
			if cleanData[i].nim == tempNim && cleanData[i].name == tempName {
				isDuplicateStudent = true
			}
		}
		if isDuplicateStudent == false {
			cleanData[countCleanData].nim = tempNim
			cleanData[countCleanData].name = tempName
			cleanData[countCleanData].grade = tempGrade
			countCleanData++
		}
	}
	for i := 0; i < countCleanData; i++ {
		fmt.Printf("%s %s %g\n", cleanData[i].nim, cleanData[i].name, cleanData[i].grade)
	}
}
