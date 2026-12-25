package main

import "fmt"

type Floats []float64
type F32 []float32

func show(v any) { fmt.Printf("%T %v\n", v, v) }
func try(s string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(s, "PANIC")
		}
	}()
	fmt.Print(s, " ")
	show(f())
}

func main() {
	try(`7/2, 9%4`, func() any { return append(Floats{}, 7/2, 9%4) })
	try(`3/2`, func() any { return append(Floats{}, 3/2) })
	try(`1/2.0`, func() any { return append(Floats{}, 1/2.0) })
	try(`1<<3`, func() any { return append(Floats{}, 1<<3) })
	try(`7%4`, func() any { return append(Floats{}, 7%4) })
	try(`6&3`, func() any { return append(Floats{}, 6&3) })
	try(`-(7/2)`, func() any { return append(Floats{}, -(7/2)) })
	try(`(3/2)*2`, func() any { return append(Floats{}, (3/2)*2) })
	try(`3/2+0.5`, func() any { return append(Floats{}, 3/2+0.5) })
	try(`1+2`, func() any { return append(Floats{}, 1+2) })
	try(`-5`, func() any { return append(Floats{}, -5) })
	try(`'a'+1`, func() any { return append(Floats{}, 'a'+1) })
	try(`5`, func() any { return append(Floats{}, 5) })
	try(`1<<2+1`, func() any { return append(Floats{}, 1<<2+1) })
	try(`7/2*1.5`, func() any { return append(Floats{}, 7/2*1.5) })
	try(`f32 3/2`, func() any { return append(F32{}, 3/2) })
	try(`f32 1+2`, func() any { return append(F32{}, 1+2) })
	try(`f32 7%4`, func() any { return append(F32{}, 7%4) })
}
