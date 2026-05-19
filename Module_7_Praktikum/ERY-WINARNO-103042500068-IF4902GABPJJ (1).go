package main
import "fmt"


func deretBilangan(n int){
	if n <= 0 {
		fmt.Println("0 ")
		return
	}
	deretBilangan(n-1)
    var nilai int
	if n % 3 == 0{
		nilai = n * 3
	}else{
	 nilai = n + 5
	}
	fmt.Printf("%d ",nilai)
}
func main(){
	var input int
	fmt.Scan(&input)
	deretBilangan(input)
 
}