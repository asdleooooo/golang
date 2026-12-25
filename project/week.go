package main

import "fmt"

func main() {
	day := 97
	week := day / 7
	mode7Day := 97 % 7

	fmt.Printf("%d星期零%d天放假", week, mode7Day)
}
