package main

import "fmt"
import "reflect"

func main() {
	a := [][2]int{{1, 1}}
	b := make([][2]int, 1)
	reflect.Copy(reflect.ValueOf(b), reflect.ValueOf(a))
	a[0][0] = 9
	fmt.Println(b)
}
