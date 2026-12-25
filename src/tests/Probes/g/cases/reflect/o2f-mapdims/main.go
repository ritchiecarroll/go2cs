package main

import (
	"fmt"
	"reflect"
)

type PHolder struct {
	M map[string][2]int
	K map[[3]int]int
}

func main() {
	p := PHolder{M: map[string][2]int{"a": {1, 2}}, K: map[[3]int]int{{1, 2, 3}: 4}}
	v := reflect.ValueOf(p)
	fmt.Println("plain index:", v.Field(0).MapIndex(reflect.ValueOf("a")).Type(), v.Field(0).MapIndex(reflect.ValueOf("a")).Len())
	fmt.Println("plain keys:", v.Field(1).MapKeys()[0].Type(), v.Field(1).MapKeys()[0].Len())
	it := v.Field(0).MapRange()
	for it.Next() {
		fmt.Println("plain range:", it.Key().Type(), it.Value().Type(), it.Value().Index(1))
	}
	m := reflect.ValueOf(map[[2]string][2][3]int{{"x", "y"}: {}})
	fmt.Println("plain nested:", m.MapKeys()[0].Type(), m.MapIndex(m.MapKeys()[0]).Type())
}
