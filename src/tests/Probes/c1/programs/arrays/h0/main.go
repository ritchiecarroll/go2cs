package main

import (
	"fmt"
	"reflect"
)

func main() { fmt.Println(reflect.TypeOf([]func([2]int){})) }
