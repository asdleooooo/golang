package main

func main() {
	var a int = 100
	println(&a)
	var pre *int = &a
	println(*pre)
}
