// An embedded pointer to a func variable that holds nil: each call on its own line.
package main

import "fmt"

type F func() int

func (f F) IsNil() bool   { return f == nil }
func (*F) Len() int       { return 1 }
func (_ *F) Name() string { return "F" }

type EPF struct{ *F }

type NilLen interface {
	IsNil() bool
	Len() int
}

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	fmt.Println(name, f())
}

func main() {
	var f F
	e := EPF{&f}
	try("01 e.Name()", func() string { return e.Name() })
	try("02 e.Len()", func() string { return fmt.Sprint(e.Len()) })
	try("03 e.IsNil()", func() string { return fmt.Sprint(e.IsNil()) })
	try("04 e.F.IsNil()", func() string { return fmt.Sprint(e.F.IsNil()) })
	try("05 interface of e: Len", func() string { var i NilLen = e; return fmt.Sprint(i.Len()) })
	try("06 interface of e: IsNil", func() string { var i NilLen = e; return fmt.Sprint(i.IsNil()) })
	try("07 interface of &e: IsNil", func() string { var i NilLen = &e; return fmt.Sprint(i.IsNil()) })
	try("08 method value e.IsNil", func() string { g := e.IsNil; return fmt.Sprint(g()) })
	f = func() int { return 2 }
	try("09 after the func is set", func() string { var i NilLen = e; return fmt.Sprint(i.IsNil(), e.IsNil()) })
}
