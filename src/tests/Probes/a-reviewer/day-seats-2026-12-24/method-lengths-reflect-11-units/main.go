// The array lengths in a method's type as reflect sees them, and what a program does with such a type.
package main

import (
	"fmt"
	"reflect"
)

type Key [4]byte

type Args struct{ V [3]int }

type Arith struct{ calls int }

func (t *Arith) Sum(args [3]int, reply *int) error {
	t.calls++
	for _, a := range args {
		*reply += a
	}
	return nil
}
func (t *Arith) Grid(args [2][3]int, reply *[2][3]int) error {
	*reply = args
	reply[1][2] += 100
	return nil
}
func (t *Arith) Boxed(args Args, reply *Args) error { reply.V = args.V; reply.V[0] = -1; return nil }
func (t *Arith) Keyed(args Key, reply *Key) error   { *reply = args; reply[3] = 9; return nil }
func (t *Arith) Ptr(args *[3]int, reply *[3]int) error {
	reply[0], reply[2] = args[2], args[0]
	return nil
}
func (t *Arith) Hash(b []byte) [4]byte { return [4]byte{byte(len(b)), 1, 2, 3} }

type Val struct{ N int }

func (v Val) VSum(args [3]int, reply *int) error {
	*reply = args[0] + args[1] + args[2] + v.N
	return nil
}
func (v Val) VGrid(args [2][3]int, reply *[2][3]int) error {
	*reply = args
	reply[0][0] = v.N
	return nil
}
func (v Val) VHash(b []byte) [4]byte { return [4]byte{byte(v.N), byte(len(b))} }

type Svc struct {
	Arith
	Val
}

type Deep struct{ *Svc }

func (d Deep) Sum(args [5]int, reply *int) error { *reply = 500 + len(args); return nil }

type Summer interface {
	Sum(args [3]int, reply *int) error
}

type Wrap struct{ Summer }

type Handler func(args [3]int, reply *int) error

type MethodFn func(t *Arith, args [3]int, reply *int) error

type holder struct {
	F func(*Arith, [3]int, *int) error
	G func([3]int, *int) error
}

func declSum(t *Arith, args [3]int, reply *int) error { *reply = 77; return nil }

func boundSum(args [3]int, reply *int) error { *reply = 78; return nil }

func show(n int, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%04d PANIC %v\n", n, r)
		}
	}()
	fmt.Printf("%04d %s\n", n, f())
}

func try(f func() string) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "PANIC"
		}
	}()
	return f()
}

func lens(t reflect.Type) string {
	one := func(p reflect.Type) string {
		r := ""
		if p.Kind() == reflect.Pointer {
			r, p = "*", p.Elem()
		}
		for p.Kind() == reflect.Array {
			r += fmt.Sprint("[", p.Len(), "]")
			p = p.Elem()
		}
		if p.Kind() == reflect.Struct && p.NumField() == 1 && p.Field(0).Type.Kind() == reflect.Array {
			r += fmt.Sprint("{", p.Field(0).Type.Len(), "}")
		}
		if r == "" {
			return "."
		}
		return r
	}
	r := ""
	for i := range t.NumIn() {
		r += one(t.In(i)) + ","
	}
	r += ">"
	for i := range t.NumOut() {
		r += one(t.Out(i)) + ","
	}
	return r
}

func receivers() []any {
	return []any{&Arith{}, Arith{}, Val{}, &Val{}, Svc{}, &Svc{}, Deep{&Svc{}}, &Deep{&Svc{}}, Wrap{&Arith{}}, &Wrap{&Arith{}}}
}

// u0001: Type.Method(i).Type of every receiver.
func u0001() string {
	r := ""
	for _, v := range receivers() {
		t := reflect.TypeOf(v)
		r += fmt.Sprint("\n  ", t, ":")
		for i := range t.NumMethod() {
			m := t.Method(i)
			r += try(func() string { return fmt.Sprint(" ", m.Name, " ", m.Type, " ", lens(m.Type), ";") })
		}
	}
	return r
}

// u0002: Value.Method(i).Type() of every receiver.
func u0002() string {
	r := ""
	for _, v := range receivers() {
		rv := reflect.ValueOf(v)
		r += fmt.Sprint("\n  ", rv.Type(), ":")
		for i := range rv.NumMethod() {
			r += try(func() string { mt := rv.Method(i).Type(); return fmt.Sprint(" ", mt, " ", lens(mt), ";") })
		}
	}
	return r
}

// u0003: method expressions and method values.
func u0003() string {
	a, s, d := &Arith{}, &Svc{}, Deep{&Svc{}}
	var sm Summer = a
	r := ""
	for _, f := range []any{(*Arith).Sum, (*Arith).Grid, (*Arith).Boxed, (*Arith).Keyed, (*Arith).Ptr, (*Arith).Hash, Val.VSum, (*Val).VGrid, Val.VHash,
		(*Svc).Sum, (*Svc).Grid, (*Svc).Ptr, (*Svc).Hash, Svc.VSum, (*Svc).VGrid, Deep.Sum, Deep.Grid, (*Deep).Ptr, (*Deep).VHash, Summer.Sum, Wrap.Sum, (*Wrap).Sum,
		a.Sum, a.Grid, a.Hash, s.Sum, s.Ptr, s.VGrid, d.Sum, d.Grid, d.VHash, sm.Sum, Wrap{a}.Sum} {
		t := reflect.TypeOf(f)
		r += fmt.Sprint("\n  ", t, " ", lens(t), fmt.Sprintf(" %T", f))
	}
	return r
}

func fill(v reflect.Value, n *int) {
	for i := range v.Len() {
		if e := v.Index(i); e.Kind() == reflect.Array {
			fill(e, n)
		} else if e.CanInt() {
			*n++
			e.SetInt(int64(*n))
		} else {
			*n++
			e.SetUint(uint64(*n))
		}
	}
}

// u0004: a server's way: make the argument and the reply from the method's type, call, read the reply.
func u0004() string {
	r := ""
	for _, rcvr := range []any{&Arith{}, Val{N: 5}, &Svc{Val: Val{N: 6}}, Svc{Val: Val{N: 7}}, Deep{&Svc{}}, &Deep{&Svc{Val: Val{N: 8}}}, Wrap{&Arith{}}} {
		t := reflect.TypeOf(rcvr)
		r += fmt.Sprint("\n  ", t, ":")
		for i := range t.NumMethod() {
			m := t.Method(i)
			if m.Type.NumIn() != 3 {
				continue
			}
			r += " " + m.Name + "=" + try(func() string {
				arg := m.Type.In(1)
				isPtr := arg.Kind() == reflect.Pointer
				if isPtr {
					arg = arg.Elem()
				}
				argv, reply := reflect.New(arg), reflect.New(m.Type.In(2).Elem())
				if arg.Kind() == reflect.Struct {
					fill(argv.Elem().Field(0), new(int))
				} else {
					fill(argv.Elem(), new(int))
				}
				in := argv
				if !isPtr {
					in = argv.Elem()
				}
				out := m.Func.Call([]reflect.Value{reflect.ValueOf(rcvr), in, reply})
				return fmt.Sprint(reply.Elem().Interface(), out[0].IsNil())
			})
		}
	}
	return r
}

func matrix(names string, types []reflect.Type) string {
	r := ""
	for i, a := range types {
		r += fmt.Sprintf("\n  %c ", names[i])
		for _, b := range types {
			r += try(func() string { return fmt.Sprint(a == b)[:1] })
		}
		r += " assignable "
		for _, b := range types {
			r += try(func() string { return fmt.Sprint(a.AssignableTo(b))[:1] })
		}
		r += " convertible "
		for _, b := range types {
			r += try(func() string {
				if ok := a.ConvertibleTo(b); !ok {
					return "f"
				}
				return "t"
			})
		}
		r += " " + try(func() string { return a.String() })
	}
	return r
}

var errorType = reflect.TypeFor[error]()

// u0005: one func type reached nine ways, a pointer method's.
func u0005() string {
	var nilFunc func(*Arith, [3]int, *int) error
	return matrix("MELDNFSOCX", []reflect.Type{
		reflect.TypeOf(&Arith{}).Method(5).Type,
		reflect.TypeOf((*Arith).Sum),
		reflect.TypeOf(func(*Arith, [3]int, *int) error { return nil }),
		reflect.TypeOf(declSum),
		reflect.TypeOf(nilFunc),
		reflect.TypeFor[func(*Arith, [3]int, *int) error](),
		reflect.TypeOf(holder{}).Field(0).Type,
		reflect.FuncOf([]reflect.Type{reflect.TypeOf(&Arith{}), reflect.TypeOf([3]int{}), reflect.TypeOf(new(int))}, []reflect.Type{errorType}, false),
		reflect.TypeFor[MethodFn](),
		reflect.TypeFor[func(*Arith, [4]int, *int) error](),
	}) + " " + reflect.TypeOf(&Arith{}).Method(5).Name
}

// u0006: the same for a promoted method.
func u0006() string {
	var nilFunc func(*Svc, [3]int, *int) error
	return matrix("MELNFOX", []reflect.Type{
		reflect.TypeOf(&Svc{}).Method(5).Type,
		reflect.TypeOf((*Svc).Sum),
		reflect.TypeOf(func(*Svc, [3]int, *int) error { return nil }),
		reflect.TypeOf(nilFunc),
		reflect.TypeFor[func(*Svc, [3]int, *int) error](),
		reflect.FuncOf([]reflect.Type{reflect.TypeOf(&Svc{}), reflect.TypeOf([3]int{}), reflect.TypeOf(new(int))}, []reflect.Type{errorType}, false),
		reflect.TypeFor[func(*Svc, [4]int, *int) error](),
	}) + " " + reflect.TypeOf(&Svc{}).Method(5).Name
}

// u0007: the same for a value method, declared and promoted.
func u0007() string {
	var nilFunc func(Val, [3]int, *int) error
	var nilSvc func(Svc, [3]int, *int) error
	return matrix("MELNFX", []reflect.Type{
		reflect.TypeOf(Val{}).Method(2).Type,
		reflect.TypeOf(Val.VSum),
		reflect.TypeOf(func(Val, [3]int, *int) error { return nil }),
		reflect.TypeOf(nilFunc),
		reflect.TypeFor[func(Val, [3]int, *int) error](),
		reflect.TypeFor[func(Val, [4]int, *int) error](),
	}) + " " + reflect.TypeOf(Val{}).Method(2).Name + matrix("MELNF", []reflect.Type{
		reflect.TypeOf(Svc{}).Method(2).Type,
		reflect.TypeOf(Svc.VSum),
		reflect.TypeOf(func(Svc, [3]int, *int) error { return nil }),
		reflect.TypeOf(nilSvc),
		reflect.TypeFor[func(Svc, [3]int, *int) error](),
	}) + " " + reflect.TypeOf(Svc{}).Method(2).Name
}

// u0008: the type without the receiver: a bound method, a method value, a named func type.
func u0008() string {
	a, s := &Arith{}, &Svc{}
	var nilFunc func([3]int, *int) error
	return matrix("BPVWLDNFSHX", []reflect.Type{
		reflect.ValueOf(a).Method(5).Type(),
		reflect.ValueOf(s).Method(5).Type(),
		reflect.TypeOf(a.Sum),
		reflect.TypeOf(s.Sum),
		reflect.TypeOf(func([3]int, *int) error { return nil }),
		reflect.TypeOf(boundSum),
		reflect.TypeOf(nilFunc),
		reflect.TypeFor[func([3]int, *int) error](),
		reflect.TypeOf(holder{}).Field(1).Type,
		reflect.TypeFor[Handler](),
		reflect.TypeFor[func([4]int, *int) error](),
	})
}

func kind(x any) string {
	switch x.(type) {
	case nil:
		return "nil"
	case func(*Arith, [3]int, *int) error:
		return "A3"
	case func(*Arith, [4]int, *int) error:
		return "A4"
	case func(*Svc, [3]int, *int) error:
		return "S3"
	case func(Val, [3]int, *int) error:
		return "V3"
	case func(Svc, [3]int, *int) error:
		return "SV3"
	case func([4]int, *int) error:
		return "B4"
	case func([3]int, *int) error:
		return "B3"
	case func([5]int, *int) error:
		return "B5"
	case Handler:
		return "H"
	case MethodFn:
		return "MF"
	case func([]byte) [4]byte:
		return "h4"
	case func(*Arith, [2][3]int, *[2][3]int) error:
		return "G23"
	case func([2][3]int, *[2][3]int) error:
		return "g23"
	case func(*Arith, *[3]int, *[3]int) error:
		return "P3"
	}
	return "-"
}

// u0009: a type switch over funcs.
func u0009() string {
	a, s, d := &Arith{}, &Svc{}, Deep{&Svc{}}
	var nilFunc func([3]int, *int) error
	var sm Summer = a
	r := ""
	for _, x := range []any{(*Arith).Sum, (*Svc).Sum, Val.VSum, Svc.VSum, a.Sum, s.Sum, s.VSum, d.Sum, sm.Sum, Handler(a.Sum), MethodFn((*Arith).Sum), declSum, boundSum, nilFunc,
		a.Hash, s.VHash, (*Arith).Grid, a.Grid, s.Grid, (*Arith).Ptr, holder{}.F, holder{G: a.Sum}.G, func(*Arith, [4]int, *int) error { return nil },
		reflect.ValueOf(a).Method(5).Interface(), reflect.ValueOf(s).Method(5).Interface(), reflect.ValueOf(a).Method(0).Interface(), reflect.TypeOf(a).Method(5).Func.Interface(), reflect.TypeOf(s).Method(5).Func.Interface()} {
		r += kind(x) + " "
	}
	return r
}

// u0010: a registry keyed by a func's type, and one keyed by a parameter's type.
func u0010() string {
	a, s := &Arith{}, &Svc{}
	byFunc := map[reflect.Type]string{
		reflect.TypeFor[func([3]int, *int) error]():             "bound3",
		reflect.TypeFor[func([4]int, *int) error]():             "bound4",
		reflect.TypeOf((func(*Arith, [3]int, *int) error)(nil)): "arith3",
		reflect.TypeOf((func(*Svc, [3]int, *int) error)(nil)):   "svc3",
		reflect.TypeOf((func([]byte) [4]byte)(nil)):             "hash4",
	}
	at, st := reflect.TypeOf(a), reflect.TypeOf(s)
	r := fmt.Sprint(len(byFunc), ":")
	for _, t := range []reflect.Type{reflect.TypeOf(a.Sum), reflect.TypeOf(s.Sum), reflect.ValueOf(a).Method(5).Type(), reflect.ValueOf(s).Method(5).Type(), reflect.TypeOf(boundSum),
		at.Method(5).Type, reflect.TypeOf((*Arith).Sum), at.Method(5).Func.Type(), reflect.TypeOf(declSum), st.Method(5).Type, reflect.TypeOf((*Svc).Sum), st.Method(5).Func.Type(),
		reflect.TypeOf(a.Hash), reflect.ValueOf(a).Method(2).Type(), reflect.TypeOf(s.Hash)} {
		name, ok := byFunc[t]
		r += fmt.Sprint(name, ok, " ")
	}
	byParam := map[reflect.Type]string{reflect.TypeOf([3]int{}): "a3", reflect.TypeOf([2][3]int{}): "a23", reflect.TypeOf(&[3]int{}): "p3", reflect.TypeFor[Key](): "key", reflect.TypeFor[Args](): "args", reflect.TypeFor[[4]byte](): "b4", reflect.TypeFor[*[2][3]int](): "p23"}
	r += "| "
	for _, t := range []reflect.Type{at, st, reflect.TypeOf(Svc{}), reflect.TypeOf(Deep{})} {
		for i := range t.NumMethod() {
			m := t.Method(i)
			r += byParam[m.Type.In(1)] + "/" + byParam[m.Type.In(m.Type.NumIn()-1)] + "/" + byParam[m.Type.Out(0)] + " "
		}
		r += "; "
	}
	return r
}

// u0011: what a plugin loader or a mock does with a method.
func u0011() string {
	a, s := &Arith{}, &Svc{}
	r := ""
	f, ok := reflect.ValueOf(a).Method(5).Interface().(func([3]int, *int) error)
	r += fmt.Sprint(ok, " ")
	if ok {
		var n int
		f([3]int{1, 2, 3}, &n)
		r += fmt.Sprint(n, " ")
	}
	g, ok := reflect.ValueOf(s).MethodByName("Sum").Interface().(func([3]int, *int) error)
	r += fmt.Sprint(ok, " ")
	if ok {
		var n int
		g([3]int{4, 5, 6}, &n)
		r += fmt.Sprint(n, " ")
	}
	h, ok := reflect.ValueOf(s).MethodByName("VGrid").Interface().(func([2][3]int, *[2][3]int) error)
	r += fmt.Sprint(ok, h != nil, " ")
	m, _ := reflect.TypeOf(s).MethodByName("Sum")
	r += try(func() string {
		mf := m.Func.Convert(reflect.TypeFor[func(*Svc, [3]int, *int) error]()).Interface().(func(*Svc, [3]int, *int) error)
		var n int
		mf(s, [3]int{7, 8, 9}, &n)
		return fmt.Sprint(n, " ")
	})
	am, _ := reflect.TypeOf(a).MethodByName("Sum")
	r += try(func() string {
		mf := am.Func.Convert(reflect.TypeFor[MethodFn]()).Interface().(MethodFn)
		var n int
		mf(a, [3]int{1, 1, 1}, &n)
		return fmt.Sprint(n, " ")
	})
	r += try(func() string {
		hv := reflect.ValueOf(a).Method(5).Convert(reflect.TypeFor[Handler]()).Interface().(Handler)
		var n int
		hv([3]int{2, 2, 2}, &n)
		return fmt.Sprint(n, " ")
	})
	want := "func(*main.Arith, [3]int, *int) error"
	r += fmt.Sprint(am.Type.String() == want, reflect.TypeOf((*Arith).Sum).String() == want, fmt.Sprintf("%T", (*Arith).Sum) == want, m.Type.String() == "func(*main.Svc, [3]int, *int) error", fmt.Sprintf("%T", s.Sum) == "func([3]int, *int) error", reflect.ValueOf(s).Method(5).Type().String() == "func([3]int, *int) error", " ")
	var n1, n2 func([3]int, *int) error
	r += fmt.Sprint(reflect.DeepEqual(n1, n2), reflect.DeepEqual(holder{}, holder{}), reflect.DeepEqual(any(n1), any(Handler(nil))), reflect.DeepEqual(am.Type, reflect.TypeOf((*Arith).Sum)), reflect.DeepEqual(m.Type, reflect.TypeFor[func(*Svc, [3]int, *int) error]()), reflect.DeepEqual(reflect.TypeOf(a.Sum), reflect.TypeOf(n1)), " ")
	r += try(func() string {
		var n int
		am.Func.Call([]reflect.Value{reflect.ValueOf(a), reflect.ValueOf([4]int{1, 2, 3, 4}), reflect.ValueOf(&n)})
		return "called"
	})
	r += try(func() string {
		var n int
		out := m.Func.Call([]reflect.Value{reflect.ValueOf(s), reflect.ValueOf([3]int{1, 2, 3}), reflect.ValueOf(&n)})
		return fmt.Sprint(" ", n, out[0].IsNil())
	})
	r += try(func() string {
		var n int
		reflect.ValueOf(s).Method(5).Call([]reflect.Value{reflect.ValueOf([3]int{3, 3, 3}), reflect.ValueOf(&n)})
		return fmt.Sprint(" ", n)
	})
	return r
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
}
