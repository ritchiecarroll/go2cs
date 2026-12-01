package main

import "fmt"

func main() {
	x := interface{}(7)
	_, isInt := x.(int)
	y := interface{}(2.5)
	_, isF := y.(float64)
	z := interface{}('a')
	_, isR := z.(rune)
	fmt.Println(isInt, isF, isR, x == any(7))
}
