package main

import "fmt"

func isZigZag(a,b,c int) bool{
	var puncak ,lembah bool
	
	puncak = a < b &&  b > c 
	lembah = a > b && b < c
	return puncak || lembah
}

func hitungZigZag(N  int) int{
	deret := make([]int,N)
	for i:= 0 ;i < N ; i++{
		fmt.Scan(&deret[i])
	}
	totalZigZag := 0
	for i:= 0 ; i< N -2 ; i ++{
		a := deret[i]
		b := deret[i+1]
		c := deret [i+2]
		
		if isZigZag(a,b,c){
           totalZigZag++
		} 
	}
	return  totalZigZag
}

func main (){
	
	var N int
	fmt.Scan(&N)
	hasil := hitungZigZag(N)
	fmt.Println(hasil)
}