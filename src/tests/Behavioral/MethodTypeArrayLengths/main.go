// A method's type carries the lengths of its arrays, whatever its receiver and wherever it is declared: a server that
// makes a method's argument with reflect.New(m.Type.In(1)), as net/rpc does, gets an array of the right length.
package main

import (
	"fmt"
	"reflect"

	"go2cs/MethodTypeArrayLengths/lib"
)

type Arith struct{ calls int }

func (t *Arith) Sum(args [3]int, reply *int) error {
	t.calls++
	for _, a := range args {
		*reply += a
	}
	return nil
}

// Args is a struct argument: its array's length is the field's own.
type Args struct{ V [3]int }

func (t *Arith) Boxed(args Args, reply *int) error { t.calls++; *reply = args.V[1]; return nil }

// The receiver is not used.
func (t *Arith) Swap(args *[2]int, reply *[2]int) error {
	reply[0], reply[1] = args[1], args[0]
	return nil
}

type Val struct{}

func (Val) Last(args [4]int, reply *int) error { *reply = args[len(args)-1]; return nil }

// Svc promotes from three embeds; Deep promotes through Svc and shadows Sum with another length.
type Svc struct {
	Arith
	*Val
	lib.Far
}

type Deep struct{ *Svc }

func (d *Deep) Sum(args [5]int, reply *int) error { *reply = 100 + len(args); return nil }

type Box[T any] struct{ last T }

func (b *Box[T]) Keep(args [2]T, reply *T) error { b.last = args[1]; *reply = b.last; return nil }

// Summer is embedded as an interface.
type Summer interface {
	Sum(args [3]int, reply *int) error
}

type Wrap struct{ Summer }

type Fn struct{ n int }

func (f *Fn) Apply(g func([2]int) [3]int) [3]int { f.n++; return g([2]int{f.n, 2}) }

func serve(rcvr any) {
	t := reflect.TypeOf(rcvr)
	for i := range t.NumMethod() {
		m := t.Method(i)
		arg := m.Type.In(1)
		argp := arg.Kind() == reflect.Pointer
		if argp {
			arg = arg.Elem()
		}
		argv, reply := reflect.New(arg), reflect.New(m.Type.In(2).Elem())
		if arg.Kind() == reflect.Struct {
			fill(argv.Elem().Field(0), new(int))
		} else {
			fill(argv.Elem(), new(int))
		}
		in := argv
		if !argp {
			in = argv.Elem()
		}
		m.Func.Call([]reflect.Value{reflect.ValueOf(rcvr), in, reply})
		fmt.Println(t, m.Name, m.Type, reply.Elem().Interface())
	}
}

func fill(v reflect.Value, n *int) {
	for i := range v.Len() {
		if e := v.Index(i); e.Kind() == reflect.Array {
			fill(e, n)
		} else {
			*n++
			e.SetInt(int64(*n))
		}
	}
}

func main() {
	serve(&Arith{})
	serve(Val{})
	serve(&Val{})
	serve(&Svc{Val: &Val{}})
	serve(Svc{Val: &Val{}})
	serve(&Deep{&Svc{Val: &Val{}}})
	serve(&Box[int]{})
	serve(Wrap{&Arith{}})
	serve(&Wrap{&Arith{}})

	at, st := reflect.TypeOf(&Arith{}), reflect.TypeOf(&Svc{})
	fmt.Println(at.Method(1).Type == reflect.TypeOf((*Arith).Sum), st.Method(3).Type == reflect.TypeOf((*Svc).Sum))
	fmt.Println(at.Method(1).Type == reflect.TypeOf(func(*Arith, [3]int, *int) error { return nil }))
	fmt.Println(at.Method(1).Type == reflect.TypeOf(func(*Arith, [4]int, *int) error { return nil }))
	fmt.Println(at.Method(1).Type.In(1) == reflect.TypeOf([3]int{}), st.Method(1).Type.In(1).Elem().Elem().Len())
	fmt.Printf("%T %T %T %T\n", (*Arith).Sum, (*Svc).Grid, Svc.Last, Summer.Sum)

	var x any = (*Arith).Swap
	_, ok := x.(func(*Arith, *[2]int, *[2]int) error)
	_, other := x.(func(*Arith, *[3]int, *[2]int) error)
	fmt.Println(ok, other)

	apply := reflect.TypeOf(&Fn{}).Method(0)
	fmt.Println(apply.Type, apply.Type.In(1).In(0).Len(), apply.Type.Out(0).Len())
}
