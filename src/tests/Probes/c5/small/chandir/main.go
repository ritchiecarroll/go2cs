package main

import "fmt"

func main() {
	ch := make(chan int, 1)
	var v any = (<-chan int)(ch)
	_, ok := v.(chan int)
	fmt.Println(ok)
	fmt.Printf("%T\n", v)
	s := append([]<-chan int{}, ch)
	fmt.Printf("%T\n", any(s[0]))
	var w any = ch
	fmt.Println(v == w)
}
