package main

import "fmt"

func main() {
	fmt.Println("Hello, World!")
	add := func(a, b int) int {
		return a + b
	}
	fmt.Println(add(5, 3))
	// 先声明后赋值
	var age int
	age = 31
	// 直接声明并赋值
	var name string = "tom"
	fmt.Println(name)
	// 让go自己推到类型
	age2 := 32
	fmt.Println(age2)
	// 短声明
	age3 := 33
	fmt.Println(age3)
	// 一次声明多个变量
	age4, name2 := 34, "jerry"
	fmt.Println(age4, name2)
	fmt.Println(age)
	var num int
	fmt.Println(num)
	// 多重赋值的写法
	num1, num2 := 1, 2
	num1, num2 = num2, num1
	fmt.Println(num1, num2)

	// 输入和输出的格式控制
	num3 := 3
	fmt.Println(num1, num2, num3)
	fmt.Println("num1 =", num1, "num2 =", num2, "num3 =", num3)
	fmt.Printf("num1 = %v\n", num1)
	fmt.Printf("请输入年龄：")
	fmt.Scanf("%d", &age)
	fmt.Printf("你输入的年龄是：%d\n", age)
}
