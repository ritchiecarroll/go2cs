package main

import (
	"crypto/sha256"
	"fmt"
	"reflect"
)

type HashFunc = func([]byte) [32]byte

type Options struct {
	Hash HashFunc
	Name string
}

func try(name string, f func()) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	f()
}

func apply(o *Options, opts ...any) {
	v := reflect.ValueOf(o).Elem()
	for _, x := range opts {
		for i := 0; i < v.NumField(); i++ {
			if v.Field(i).Type() == reflect.TypeOf(x) {
				v.Field(i).Set(reflect.ValueOf(x))
			}
		}
	}
}

func main() {
	var h HashFunc = sha256.Sum256
	var o Options
	apply(&o, h, "n")
	fmt.Println(o.Hash != nil, o.Name)
	lit := HashFunc(func(b []byte) (r [32]byte) { r[0] = byte(len(b)); return })
	try("set", func() {
		reflect.ValueOf(&o).Elem().Field(0).Set(reflect.ValueOf(lit))
		fmt.Println("set", o.Hash([]byte("abc"))[0])
	})
	ft := reflect.TypeOf(o).Field(0).Type
	fmt.Println("field", ft, ft == reflect.TypeOf(h), ft == reflect.TypeOf(lit), reflect.TypeOf(h) == reflect.TypeOf(lit), reflect.TypeOf(o.Hash) == ft)
	fmt.Println("assignable", reflect.TypeOf(lit).AssignableTo(ft), ft.AssignableTo(reflect.TypeOf(lit)), reflect.TypeOf(lit).ConvertibleTo(ft))
	reg := map[reflect.Type]string{reflect.TypeFor[HashFunc](): "hash"}
	fmt.Printf("reg %q %q\n", reg[reflect.TypeOf(h)], reg[reflect.TypeOf(lit)])
	try("append", func() {
		s := reflect.Append(reflect.ValueOf([]HashFunc{}), reflect.ValueOf(lit))
		fmt.Println("append", s.Len())
	})
	try("map", func() {
		m := map[string]HashFunc{}
		reflect.ValueOf(m).SetMapIndex(reflect.ValueOf("k"), reflect.ValueOf(lit))
		fmt.Println("map", len(m))
	})
	try("call", func() {
		out := reflect.ValueOf(func(f HashFunc) int { return int(f([]byte("ab"))[0]) }).Call([]reflect.Value{reflect.ValueOf(lit)})
		fmt.Println("call", out[0])
	})
	fmt.Println("deep", reflect.DeepEqual(Options{Name: "a"}, Options{Name: "a"}), reflect.DeepEqual([]any{HashFunc(nil)}, []any{HashFunc(nil)}))
	fmt.Println("eq", ft.Out(0), ft.Out(0) == reflect.TypeOf([32]byte{}))
}
