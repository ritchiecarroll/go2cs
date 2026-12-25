package main

import "fmt"
import "reflect"

func main() {
	defer func() { fmt.Println(recover()) }()
	x := 1
	v := reflect.ValueOf(&x)
	fmt.Println(v.CanConvert(reflect.TypeOf((*float64)(nil))))
	fmt.Println(v.Convert(reflect.TypeOf((*float64)(nil))).Type())
}
