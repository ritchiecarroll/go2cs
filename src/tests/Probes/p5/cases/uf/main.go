package main

import (
	"fmt"
	"unsafe"

	jsoniter "github.com/json-iterator/go"
	sjson "github.com/segmentio/encoding/json"
)

type embedded struct {
	E1 int    `json:"e1"`
	E2 string `json:"e2,omitempty"`
}
type a struct {
	A int    `json:"a"`
	B string `json:"b,omitempty"`
}
type b struct {
	embedded
	N string `json:"n"`
}
type c struct {
	X int      `json:"x"`
	M embedded `json:"m"`
	*embedded
	S []embedded `json:"s,omitempty"`
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	vals := []any{&a{1, "x"}, a{2, ""}, &b{embedded{3, "y"}, "n"}, b{embedded{4, ""}, "n"}, &c{X: 5, embedded: &embedded{6, "z"}, S: []embedded{{7, "w"}, {8, ""}}}, c{X: 9}}
	for i, v := range vals {
		try(fmt.Sprint("segment ", i), func() { o, err := sjson.Marshal(v); fmt.Println("segment", i, string(o), err) })
		try(fmt.Sprint("jsoniter ", i), func() {
			o, err := jsoniter.ConfigCompatibleWithStandardLibrary.Marshal(v)
			fmt.Println("jsoniter", i, string(o), err)
		})
	}
	y := &b{embedded{3, "y"}, "n"}
	p := unsafe.Pointer(y)
	off := unsafe.Offsetof(y.embedded) + unsafe.Offsetof(y.embedded.E2)
	try("add", func() { fmt.Println("add", *(*string)(unsafe.Add(p, off))) })
	try("uintptr", func() { fmt.Println("uintptr", *(*string)(unsafe.Pointer(uintptr(p) + off))) })
	try("write", func() { *(*string)(unsafe.Pointer(uintptr(p) + off)) = "new"; fmt.Println("write", y.E2) })
	f := func(q unsafe.Pointer, o uintptr) unsafe.Pointer { return unsafe.Pointer(uintptr(q) + o) }
	try("func", func() { fmt.Println("func", *(*string)(f(p, off)), *(*string)(f(p, unsafe.Offsetof(y.N)))) })
	var i any = y
	q := (*[2]unsafe.Pointer)(unsafe.Pointer(&i))[1]
	try("iface", func() { fmt.Println("iface", *(*string)(f(q, off))) })
	var in c
	try("dec", func() { fmt.Println("dec", sjson.Unmarshal([]byte(`{"x":3,"m":{"e1":4,"e2":"q"},"e1":5,"e2":"r","s":[{"e1":6,"e2":"t"}]}`), &in), in.X, in.M, *in.embedded, in.S) })
	var in2 c
	try("dec2", func() { fmt.Println("dec2", jsoniter.Unmarshal([]byte(`{"x":3,"m":{"e1":4,"e2":"q"},"e1":5,"e2":"r","s":[{"e1":6,"e2":"t"}]}`), &in2), in2.X, in2.M, *in2.embedded, in2.S) })
}
