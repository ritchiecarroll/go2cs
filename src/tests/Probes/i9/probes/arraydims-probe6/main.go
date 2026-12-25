package main

import (
	"fmt"
	"os"
	"reflect"
)

type quad [4]int32

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s recovered: %v\n", os.Args[1], r)
		}
	}()
	var t reflect.Type
	switch os.Args[1] {
	case "localunnamed":
		var p *[4]int32
		t = reflect.TypeOf(p).Elem()
	case "localnamedelem":
		var p *[2]quad
		t = reflect.TypeOf(p).Elem()
	case "convunnamed":
		t = reflect.TypeOf((*[4]int32)(nil)).Elem()
	case "convnamedelem":
		t = reflect.TypeOf((*[2]quad)(nil)).Elem()
	}
	fmt.Printf("%s %v len=%d\n", os.Args[1], t, reflect.Zero(t).Len())
}
