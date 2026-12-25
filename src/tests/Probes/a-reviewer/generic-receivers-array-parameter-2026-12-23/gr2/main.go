// The control for gr1: the same kinds of method, and no two generic receivers share a method name.
package main

import (
	"fmt"
	"reflect"
)

type one[V any] struct{ v V }
type plainA struct{ v int }
type plainB struct{ v int }

func (o *one[V]) only(f func([2]V)) [2][3]V { f([2]V{o.v}); return [2][3]V{} }
func (o *one[V]) res1() [2]V                { return [2]V{o.v} }
func (o *one[V]) par1(a [3]V) V             { return a[0] }
func (o one[V]) val1(a [3]V) [4]V           { return [4]V{a[0]} }
func (p *plainA) ptr() [7]int               { return [7]int{p.v} }
func (p *plainB) ptr() [8]int               { return [8]int{p.v} }
func (p plainA) res() [6]int                { return [6]int{p.v} }
func (p plainB) res() [9]int                { return [9]int{p.v} }
func (p plainA) Exp(a [2]int) [3]int        { return [3]int{a[0]} }
func free(f func([4]int) int) [5]int        { return [5]int{f([4]int{1})} }

func show(name string, x any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "| panic:", r)
		}
	}()
	t := reflect.TypeOf(x)
	s := t.String()
	n := -1
	if t.NumOut() > 0 && t.Out(0).Kind() == reflect.Array {
		n = t.Out(0).Len()
	}
	fmt.Println(name, "|", s, n)
}

func main() {
	o := &one[int]{1}
	pa, pb := plainA{4}, plainB{5}
	show("01 generic pointer, value: only", o.only)
	show("02 generic pointer, value: res1", o.res1)
	show("03 generic pointer, value: par1", o.par1)
	show("04 generic value, value: val1", o.val1)
	show("05 plain pointer, value: A.ptr", pa.ptr)
	show("06 plain pointer, value: B.ptr", pb.ptr)
	show("07 plain value, value: A.res", pa.res)
	show("08 plain value, value: B.res", pb.res)
	show("09 expression (*one[int]).only", (*one[int]).only)
	show("10 expression (*one[int]).res1", (*one[int]).res1)
	show("11 expression one[int].val1", one[int].val1)
	show("12 expression (*plainA).ptr", (*plainA).ptr)
	show("13 expression (*plainB).ptr", (*plainB).ptr)
	show("14 expression plainA.res", plainA.res)
	show("15 expression plainB.res", plainB.res)
	show("16 free function", free)
	m, _ := reflect.TypeOf(pa).MethodByName("Exp")
	show("17 exported method by name", m.Func.Interface())
	fmt.Println("18", m.Type)
}
