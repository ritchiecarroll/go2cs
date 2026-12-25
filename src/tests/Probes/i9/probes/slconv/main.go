package main

import (
	"fmt"
	"unsafe"
)

// What k8s conversion-gen emits between an internal type and a versioned one.
type EnvA struct{ Name, Value string }
type EnvB struct{ Name, Value string }
type Str string
type NumA struct{ N, M int }
type NumB struct{ N, M int }
type DeepA struct {
	E []EnvA
	P *EnvA
}
type DeepB struct {
	E []EnvB
	P *EnvB
}
type InA struct {
	Args  []string
	Env   []EnvA
	Nums  []NumA
	Strs  []Str
	Ptrs  []*EnvA
	Deep  []DeepA
	Map   map[string][]string
	Envs  map[string]EnvA
	Bytes []byte
	One   *EnvA
	Data  EnvA
}

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func rows(tag string, in *InA) {
	try(tag+" []string", func() any { return *(*[]string)(unsafe.Pointer(&in.Args)) })
	try(tag+" []byte", func() any { return *(*[]byte)(unsafe.Pointer(&in.Bytes)) })
	try(tag+" map[string][]string", func() any { return *(*map[string][]string)(unsafe.Pointer(&in.Map)) })
	try(tag+" []EnvB", func() any { v := *(*[]EnvB)(unsafe.Pointer(&in.Env)); return fmt.Sprint(v, len(v), v == nil) })
	try(tag+" []NumB", func() any { v := *(*[]NumB)(unsafe.Pointer(&in.Nums)); return fmt.Sprint(v, len(v), v == nil) })
	try(tag+" []Str as []string", func() any { v := *(*[]string)(unsafe.Pointer(&in.Strs)); return fmt.Sprint(v, len(v), v == nil) })
	try(tag+" []string as []Str", func() any { v := *(*[]Str)(unsafe.Pointer(&in.Args)); return fmt.Sprint(v, len(v), v == nil) })
	try(tag+" []*EnvB", func() any { v := *(*[]*EnvB)(unsafe.Pointer(&in.Ptrs)); return fmt.Sprint(len(v), v == nil, len(v) > 0 && v[0].Name == "p") })
	try(tag+" []DeepB", func() any { v := *(*[]DeepB)(unsafe.Pointer(&in.Deep)); return fmt.Sprint(len(v), v == nil, len(v) > 0 && v[0].E[0].Name == "d") })
	try(tag+" map[string]EnvB", func() any { v := *(*map[string]EnvB)(unsafe.Pointer(&in.Envs)); return fmt.Sprint(v, v == nil) })
	try(tag+" *EnvB", func() any { v := (*EnvB)(unsafe.Pointer(in.One)); return fmt.Sprint(v == nil, v != nil && v.Name == "o") })
	try(tag+" EnvB", func() any { return *(*EnvB)(unsafe.Pointer(&in.Data)) })
}

func main() {
	rows("nil", &InA{})
	e := EnvA{"p", "1"}
	in := &InA{[]string{"a"}, []EnvA{{"n", "v"}, {"m", "w"}}, []NumA{{1, 2}, {3, 4}}, []Str{"s"}, []*EnvA{&e}, []DeepA{{[]EnvA{{"d", "e"}}, &e}},
		map[string][]string{"k": {"v"}}, map[string]EnvA{"k": {"x", "y"}}, []byte("b"), &EnvA{"o", "q"}, EnvA{"f", "g"}}
	rows("live", in)

	// In Go the two slices share one array.
	try("shared []EnvB", func() any { v := *(*[]EnvB)(unsafe.Pointer(&in.Env)); v[1].Value = "written"; return in.Env[1].Value })
	try("shared []NumB", func() any { v := *(*[]NumB)(unsafe.Pointer(&in.Nums)); v[1].M = 9; return in.Nums[1].M })
	try("cap and append", func() any { v := *(*[]EnvB)(unsafe.Pointer(&in.Env)); v = append(v[:1], EnvB{"z", "z"}); return in.Env[1].Name })
	local := []EnvA{{"l", "l"}}
	try("local []EnvB", func() any { return *(*[]EnvB)(unsafe.Pointer(&local)) })
}
