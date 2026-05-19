
package main
import "fmt"
func isSolvable(x int) bool{
	n := x
	for i := 0 ; i <= 100; i ++{
	  	n = n + reverseNumber(n)
		n = n % 9
		if n == 1{
			return true
		}
	}
	return false
}
func reverseNumber(x int) int{
	rev := 0 
	for x > 0{
		sisaBagi := x % 10;
		rev = (rev * 10) + sisaBagi
		x= x /10
	}
	return rev
} 

func main(){
	var n  int
	fmt.Scan(&n)
	hasil := isSolvable(n)
	fmt.Println(hasil)
	
}