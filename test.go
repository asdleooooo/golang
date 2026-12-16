package main

import (
	"fmt"
	"unsafe"
)

// 算数运算符(熟悉)
// 加减乘除(整除)以及取余

func main() {
	a := 10
	b := 3

	fmt.Println(a + b)
	fmt.Println(a - b)
	fmt.Println(a * b)
	fmt.Println(a / b)
	fmt.Println(a % b)
	fmt.Printf("bit大小%d", unsafe.Sizeof(a))
}

// 位运算符(不熟悉)
// 按位与 &
// 按位或 \|
// 按位异或 ^
// 按位清除 &^
// 左移 <<
// 右移 >>
// 比较运算符(熟悉)

// 逻辑运算符(熟悉)

// 赋值运算符(不熟悉)
