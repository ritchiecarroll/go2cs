// The type of every method, read through reflect: channel directions and array lengths.
package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"rk1/lib"
)

type one[T any] struct{ v T }
type two[V any] struct{ v V }
type three[K comparable, V any] struct {
	k K
	v V
}

func (p *one[T]) Send(c chan<- T, a [2]int) [3]T { return [3]T{} }
func (p *two[V]) Send(c <-chan V, a [4]int) [5]V { return [5]V{} }
func (p *three[K, V]) Send(c chan<- K, a [6]V, b [7]K) (r <-chan V) {
	return
}

func (p *one[T]) Deferred(c <-chan T, a [8]T) (r [9]int) {
	defer func() { r[0] = len(a) }()
	return
}

func (p *two[V]) Deferred(c chan<- V, a [10]V) (r [11]int) {
	defer func() { r[0] = len(a) }()
	return
}

func (p one[T]) Val(c <-chan T, a [12]T) chan<- int { return nil }
func (p two[V]) Val(c chan<- V, a [13]V) <-chan int { return nil }

func (p *one[T]) OnlyOne(c chan<- [2]T, a *[3]chan<- T)        {}
func (p *two[V]) OnlyTwo(c <-chan [4]V, f func(<-chan V) [5]V) {}

type plain struct{ n int }
type plain2 struct{ n int }

func (p *plain) Send(c chan<- int, a [14]int) [15]int     { return [15]int{} }
func (p *plain2) Send(c <-chan int, a [16]int) [17]int    { return [17]int{} }
func (p *plain) Ref(a [18]string, c <-chan string)        {}
func (p plain) Val(a [19]string, c chan<- string) [20]int { return [20]int{} }

type sender interface {
	Send(c chan<- string, a [2]int) [3]string
}

func methods(v any) string {
	t := reflect.TypeOf(v)
	lines := []string{}
	for i := 0; i < t.NumMethod(); i++ {
		m := t.Method(i)
		lines = append(lines, m.Name+" "+m.Type.String()+" | "+reflect.ValueOf(v).Method(i).Type().String())
	}
	sort.Strings(lines)
	return fmt.Sprint(t.NumMethod(), " ", strings.Join(lines, " ; "))
}

func shape(v any, name string) string {
	m, ok := reflect.TypeOf(v).MethodByName(name)
	if !ok {
		return "none"
	}
	t := m.Type
	s := ""
	for i := 0; i < t.NumIn(); i++ {
		in := t.In(i)
		switch in.Kind() {
		case reflect.Chan:
			s += fmt.Sprint("chan", in.ChanDir(), ",")
		case reflect.Array:
			s += fmt.Sprint("arr", in.Len(), ",")
		default:
			s += in.Kind().String() + ","
		}
	}
	for i := 0; i < t.NumOut(); i++ {
		out := t.Out(i)
		if out.Kind() == reflect.Array {
			s += fmt.Sprint("->arr", out.Len())
		} else if out.Kind() == reflect.Chan {
			s += fmt.Sprint("->chan", out.ChanDir())
		}
	}
	return s
}

func show(n int, f func() string) { fmt.Printf("%04d %s\n", n, f()) }

func u0001() string { return methods(&one[int]{}) }
func u0002() string { return methods(&two[int]{}) }
func u0003() string { return methods(&one[string]{}) + " # " + methods(&two[[]byte]{}) }
func u0004() string { return methods(one[int]{}) + " # " + methods(two[string]{}) }
func u0005() string { return methods(&three[string, int]{}) + " # " + methods(&three[int, one[int]]{}) }
func u0006() string { return methods(&plain{}) + " # " + methods(plain{}) + " # " + methods(&plain2{}) }
func u0007() string { return methods(&lib.One[int]{}) + " # " + methods(&lib.Two[int]{}) }
func u0008() string { return methods(lib.One[string]{}) + " # " + methods(lib.Two[string]{}) }
func u0009() string { return methods(&one[two[int]]{}) + " # " + methods(&two[*one[string]]{}) }

func u0010() string {
	return fmt.Sprint(shape(&one[int]{}, "Send"), " ", shape(&two[int]{}, "Send"), " ", shape(&one[int]{}, "Deferred"), " ", shape(&two[int]{}, "Deferred"), " ", shape(&three[int, int]{}, "Send"), " ", shape(&lib.One[int]{}, "Keep"), " ", shape(&lib.Two[int]{}, "Keep"))
}

func u0011() string {
	t := reflect.TypeOf((*sender)(nil)).Elem()
	return fmt.Sprint(t.Method(0).Type, " ", shape(&plain{}, "Send"), " ", shape(&plain2{}, "Send"), " ", shape(plain{}, "Val"), " ", shape(&plain{}, "Ref"))
}

func u0012() string {
	r := reflect.ValueOf(&one[int]{}).MethodByName("Deferred").Call([]reflect.Value{reflect.ValueOf((<-chan int)(nil)), reflect.ValueOf([8]int{})})
	r2 := reflect.ValueOf(&two[string]{}).MethodByName("Send").Call([]reflect.Value{reflect.ValueOf((<-chan string)(nil)), reflect.ValueOf([4]int{})})
	return fmt.Sprint(r[0].Type(), r[0].Index(0), " ", r2[0].Type(), r2[0].Len())
}

func main() {
	show(1, u0001)
	show(2, u0002)
	show(3, u0003)
	show(4, u0004)
	show(5, u0005)
	show(6, u0006)
	show(7, u0007)
	show(8, u0008)
	show(9, u0009)
	show(10, u0010)
	show(11, u0011)
	show(12, u0012)
}
