package main

import (
	"fmt"
	"os"
	"reflect"
)

type quad [4]int32

// One arm per process: an uncatchable failure must not hide the arms after it.
func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s recovered: %v\n", os.Args[1], r)
		}
	}()
	q := reflect.TypeOf(quad{})
	var t reflect.Type
	switch os.Args[1] {
	case "typefor":
		t = reflect.TypeFor[[2]quad]()
	case "value":
		t = reflect.TypeOf([2]quad{})
	case "arrayof":
		t = reflect.ArrayOf(2, q)
	case "slicevalue":
		t = reflect.TypeOf([][2]quad{{}}).Elem()
	}
	if len(os.Args) > 2 && os.Args[2] == "zero" {
		fmt.Printf("%s zero len=%d\n", os.Args[1], reflect.Zero(t).Len())
		return
	}
	fmt.Printf("%s new len=%d elem0len=%d\n", os.Args[1], reflect.New(t).Elem().Len(), reflect.New(t).Elem().Index(0).Len())
}
