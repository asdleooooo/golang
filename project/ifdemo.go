package main

import "fmt"

func main() {
	var b bool
	fmt.Println("请输入一个判断的bool值")
	fmt.Scanln(&b)
	if b {
		fmt.Println("b")
	} else {
		fmt.Println("!b")
	}
}
