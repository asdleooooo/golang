package main

import "fmt"

func main() {
	var s byte = 'a'
	println(s + 10)
	add()
	c4 := 22269
	fmt.Printf("%c", s)
	c3 := "123"
	fmt.Println(c3)
	fmt.Printf("%c", c4)
	var b bool
	println(b)
	address := "北京长城在哪里" + "啊"
	address1 := `aaa`
	println(address, address1)
}

func add() {
	aaa := 123
	println(aaa)
}
