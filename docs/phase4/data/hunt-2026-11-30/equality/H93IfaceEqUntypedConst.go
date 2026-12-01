package main

import "fmt"

func main() {
	var y any = 2
	if y == 2 {
		fmt.Println("if == ok")
	} else {
		fmt.Println("if == missed")
	}
	if y != 2 {
		fmt.Println("if != wrong")
	} else {
		fmt.Println("if != ok")
	}
	b := y == 2
	fmt.Println(b, y == 2, 2 == y)
	var s any = "a"
	fmt.Println(s == "a", s != "b")
	var f any = 2.5
	fmt.Println(f == 2.5, f == 2)
	var r any = 'a'
	fmt.Println(r == 'a', r == 97)
	var i32 any = int32(2)
	fmt.Println(i32 == 2)
	var n any
	fmt.Println(n == nil)
	ok := y == 2 && s == "a"
	fmt.Println(ok)
}
