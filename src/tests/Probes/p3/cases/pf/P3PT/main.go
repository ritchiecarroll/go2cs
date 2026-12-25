package main

import (
	"encoding/json"
	"fmt"
	"reflect"

	"P3PT/lib"
)

type W struct{ lib.Over2 }
type S struct {
	lib.Q
	W
}

type Whoer interface{ Who() string }

func main() {
	s := S{lib.NewQ("q"), W{lib.NewOver2("over2")}}
	fmt.Println(1, s.Label, s.Count, s.Who())
	var w Whoer = s
	var pw Whoer = &s
	fmt.Println(2, w.Who(), pw.Who(), W{lib.NewOver2("o")}.Who())
	t := reflect.TypeOf(s)
	f, ok := t.FieldByName("Label")
	fmt.Println(3, ok, f.Index, f.Name)
	f2, ok2 := reflect.TypeOf(s.W).FieldByName("Count")
	fmt.Println(4, ok2, f2.Index)
	v := reflect.ValueOf(&s).Elem()
	v.FieldByName("Label").SetString("set")
	fmt.Println(5, s.Label, s.Q.Label, s.W.Label, v.FieldByName("Count").Int())
	fmt.Println(6, t.NumField(), t.Field(0).Name, t.Field(1).Name, t.Field(1).Type.Field(0).Name, t.Field(1).Type.Field(0).Type.NumField())
	m, ok3 := t.MethodByName("Who")
	fmt.Println(7, ok3, m.Name, t.NumMethod(), reflect.TypeOf(s.W.Over2).NumMethod())
	fmt.Printf("8 %+v\n", s)
	b, err := json.Marshal(s)
	fmt.Println(9, string(b), err)
	var back S
	err = json.Unmarshal([]byte(`{"Label":"j","Count":7}`), &back)
	fmt.Println(10, back.Q.Label, back.Q.Count, back.W.Label, err)
	fs := reflect.VisibleFields(t)
	for _, x := range fs {
		if x.Name == "Label" || x.Name == "Count" {
			fmt.Println(11, x.Name, x.Index)
		}
	}
}
