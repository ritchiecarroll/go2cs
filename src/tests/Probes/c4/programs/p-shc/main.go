package main

import "fmt"

func main() {
	x := 1
	fmt.Println(x<<1., x<<(1+0i), x<<(1.<<x), x<<((1+0i)<<x))
}
