package main

import (
	"encoding/json"
	"fmt"
	"reflect"
)

type Name string
type Names []Name

func (n Names) String() string { return fmt.Sprint(len(n), " names") }

func main() {
	n := append(Names(nil), "c")
	fmt.Println(n)
	j, _ := json.Marshal(append(Names{}, "x"))
	fmt.Println(string(j))
	fmt.Println(reflect.TypeOf(append(Names(nil), "c")))
	var v any = append(Names{"q"}, "c")
	_, ok := v.(Names)
	fmt.Println(ok)
}
