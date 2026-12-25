package main

import (
	"fmt"
	"reflect"
	"strings"
)

type user struct {
	Name string
	Age  int
}

func main() {
	f, ok := reflect.TypeOf(user{}).FieldByNameFunc(func(s string) bool { return strings.EqualFold(s, "name") })
	fmt.Println(f.Name, ok)
	v := reflect.ValueOf(user{"ann", 5}).FieldByNameFunc(func(s string) bool { return s == "Age" })
	fmt.Println(v.Int())
}
