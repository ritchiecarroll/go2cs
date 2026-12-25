package main

import (
	"fmt"
	"reflect"
)

func main() {
	c := make(chan [2]int)
	close(c)
	var ro <-chan [2]int = c
	x, ok := reflect.ValueOf(ro).Recv()
	fmt.Println(x.Len(), x.Interface(), ok)
	y, ok := reflect.ValueOf((<-chan [2]int)(c)).Recv()
	fmt.Println(y.Len(), y.Interface(), ok)
}
