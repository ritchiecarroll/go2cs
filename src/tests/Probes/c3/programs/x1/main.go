package main

import (
	"fmt"
	"reflect"
)

func main() {
	src := [][2]int{{1, 2}}
	dst := make([][2]int, 1)
	reflect.Copy(reflect.ValueOf(dst), reflect.ValueOf(src))
	src[0][0] = 9
	fmt.Println(dst, src)
}
