package main

import "fmt"
import "reflect"

func main() {
	m := map[string][2]int{"a": {1, 2}}
	v := reflect.ValueOf(m)
	fmt.Println(v.MapIndex(reflect.ValueOf("a")).Type())
	it := v.MapRange()
	it.Next()
	fmt.Println(it.Value().Type(), it.Value().Len())
}
