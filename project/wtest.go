package main

import "fmt"

func main() {
	var w float32
	fmt.Println("请问你现在℉温度是多少?")
	fmt.Scanf("%f", &w)
	fmt.Println("现在摄氏温度为:", (w-100)/9*5, "°C")
}
