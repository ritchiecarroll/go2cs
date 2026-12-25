package main

import (
	"fmt"
	"strings"
	"unsafe"

	jsoniter "github.com/json-iterator/go"
	"github.com/modern-go/reflect2"
)

type eface struct{ typ, data unsafe.Pointer }
type one struct{ P *int }
type holder struct{ V any }
type named map[string]int

func try(name string, f func() any) {
	defer func() {
		if e := recover(); e != nil {
			s := fmt.Sprint(e)
			if len(s) > 110 {
				s = s[:110]
			}
			fmt.Println(name, "PANIC", s)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	n := 7
	vals := []struct {
		name string
		v    any
	}{
		{"nil map", map[string]int(nil)}, {"nil map[int]bool", map[int]bool(nil)}, {"nil named map", named(nil)},
		{"nil chan", chan int(nil)}, {"nil func", (func())(nil)}, {"[1]*int{nil}", [1]*int{}}, {"one{nil}", one{}},
		{"nil unsafe.Pointer", unsafe.Pointer(nil)}, {"[1]map nil", [1]map[string]int{}},
		{"nil <-chan", (<-chan int)(nil)}, {"nil chan<-", (chan<- string)(nil)}, {"[1]*[3]int nil", [1]*[3]int{}},
		{"live map", map[string]int{"a": 1}}, {"empty map", map[string]int{}}, {"live chan", make(chan int)},
		{"live func", func() {}}, {"[1]*int", [1]*int{&n}}, {"one", one{&n}}, {"nil slice", []int(nil)}, {"nil *int", (*int)(nil)},
	}
	for _, c := range vals {
		c := c
		try("word nil: "+c.name, func() any { return (*eface)(unsafe.Pointer(&c.v)).data == nil })
		try("round trip: "+c.name, func() any {
			var out any
			w := *(*eface)(unsafe.Pointer(&c.v))
			*(*eface)(unsafe.Pointer(&out)) = w
			return fmt.Sprintf("%T", out) == fmt.Sprintf("%T", c.v) && reflect2.IsNil(out) == reflect2.IsNil(c.v)
		})
		try("round trip type: "+c.name, func() any {
			var out any
			*(*eface)(unsafe.Pointer(&out)) = *(*eface)(unsafe.Pointer(&c.v))
			return fmt.Sprintf("%T", out)
		})
		try("IsNil: "+c.name, func() any { return reflect2.IsNil(c.v) })
	}
	for _, c := range vals {
		c := c
		if strings.Contains(c.name, "chan") || c.name == "nil func" || c.name == "live func" || c.name == "nil unsafe.Pointer" {
			continue
		}
		m := func(v any) func() any {
			return func() any { b, err := jsoniter.Marshal(v); return fmt.Sprint(string(b), " ", err) }
		}
		try("marshal "+c.name, m(c.v))
		try("marshal any field "+c.name, m(holder{c.v}))
		try("marshal []any "+c.name, m([]any{c.v}))
	}
	var nm map[string]int
	try("marshal &nilMap", func() any { b, err := jsoniter.Marshal(&nm); return fmt.Sprint(string(b), " ", err) })
	try("marshal field nilMap", func() any { b, err := jsoniter.Marshal(struct{ M map[string]int }{}); return fmt.Sprint(string(b), " ", err) })
	try("LikePtr map", func() any { return reflect2.TypeOf(nm).LikePtr() })
}
