package main

import (
	"fmt"
	"reflect"
)

func main() {
	fmt.Println("start")
	fmt.Println(reflect.TypeOf(1).NumField())
}
