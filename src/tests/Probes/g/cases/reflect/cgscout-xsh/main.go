package main

import (
	"context"
	"fmt"
	"reflect"
	"xsh/lib"
)

type AnonStruct interface{ M(lib.SX) }
type AnonIface interface{ M(lib.IF) error }
type AnonFunc interface {
	M(func(lib.SX, ...lib.IF) error) map[string]*lib.SX
}
type Ptr interface{ M(*lib.SX) }
type Var interface{ M(...lib.IF) }
type Ctx interface {
	Do(context.Context, any) (any, error)
}
type Gen[T any] interface{ Get(lib.Box[T]) []T }
type Name interface{ Name() string }
type H struct {
	A  AnonStruct
	I  AnonIface
	F  AnonFunc
	P  Ptr
	V  Var
	C  Ctx
	G  Gen[lib.SX]
	B  Name
	An interface{ M(lib.SX) }
	Al lib.Alias
	E  interface{ Error() string }
	Er error
}
type a struct{}

func (a) M(lib.SX) {}
func (a) Name() string      { return "a" }

type i struct{}

func (i) M(lib.IF) error { return nil }

type f struct{}

func (f) M(func(lib.SX, ...lib.IF) error) map[string]*lib.SX { return nil }

type p struct{}

func (p) M(*lib.SX) {}

type v struct{}

func (v) M(...lib.IF) {}

type c struct{}

func (c) Do(context.Context, any) (any, error) { return 1, nil }

type g struct{}

func (g) Get(lib.Box[lib.SX]) []lib.SX { return nil }

type e struct{}

func (e) Error() string { return "e" }

func copyInto(dst, src reflect.Value) {
	for n := 0; n < dst.NumField(); n++ {
		func() {
			defer func() {
				if r := recover(); r != nil {
					fmt.Println(dst.Type().Field(n).Name, "panic", r)
				}
			}()
			d, s := dst.Field(n), src.Field(n)
			fmt.Print(dst.Type().Field(n).Name, " ", s.Type().AssignableTo(d.Type()), " ")
			d.Set(s)
			fmt.Printf("%T %T\n", d.Interface(), s.Convert(d.Type()).Interface())
		}()
	}
}

func main() {
	src := lib.H{a{}, i{}, f{}, p{}, v{}, c{}, g{}, a{}, a{}, a{}, e{}, e{}}
	var dst H
	copyInto(reflect.ValueOf(&dst).Elem(), reflect.ValueOf(&src).Elem())
	var back lib.H
	copyInto(reflect.ValueOf(&back).Elem(), reflect.ValueOf(&dst).Elem())
	dst.An.M(lib.SX{1})
}
