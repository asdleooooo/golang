package main

import (
	"fmt"
	"strconv"
)

func main() {
	// 将基本数据类型转string
	str1 := "Hello world!"
	b1 := true
	num1 := 123
	num2 := 1.23
	char := 'a'

	fmt.Printf("%T, %v", fmt.Sprintf("%d", num1), fmt.Sprintf("%d", num1))
	fmt.Printf("%T, %v", fmt.Sprintf("%f", num2), fmt.Sprintf("%f", num2))
	fmt.Printf("%T, %v", fmt.Sprintf("%t", b1), fmt.Sprintf("%t", b1))
	fmt.Printf("%T, %v", fmt.Sprintf("%s", str1), fmt.Sprintf("%s", str1))
	fmt.Printf("%T, %v", fmt.Sprintf("%c", char), fmt.Sprintf("%c", char))

	// string转
	strconv.FormatInt(int64(num1), 10)
}
