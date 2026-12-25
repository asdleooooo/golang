package main

import "fmt"

func main() {
	var num int = 300 / 11
	var ptr *int = &num
	*ptr *= 10
	print("num的地址是", *ptr, num)
	fmt.Printf("%T", num)
}
