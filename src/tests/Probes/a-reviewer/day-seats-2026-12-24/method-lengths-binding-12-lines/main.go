// What a program does with the type of a method that takes an array: bind it into a func-typed field, check its
// signature against a wanted one, keep it in a registry.
package main

import (
	"fmt"
	"reflect"
)

type Arith struct{ calls int }

func (t *Arith) Sum(args [3]int, reply *int) error {
	t.calls++
	*reply = args[0] + args[1] + args[2]
	return nil
}
func (t *Arith) Hash(b []byte) [4]byte { return [4]byte{byte(len(b)), 1, 2, 3} }

type Val struct{ N int }

func (v Val) VSum(args [3]int, reply *int) error {
	*reply = args[0] + args[1] + args[2] + v.N
	return nil
}

type Svc struct {
	Arith
	Val
}

type hooks struct {
	Sum    func(*Arith, [3]int, *int) error
	SvcSum func(*Svc, [3]int, *int) error
	VSum   func(Val, [3]int, *int) error
	SvcV   func(Svc, [3]int, *int) error
	Bound  func([3]int, *int) error
	Hash   func(*Arith, []byte) [4]byte
	BHash  func([]byte) [4]byte
}

func declSum(t *Arith, args [3]int, reply *int) error { *reply = 77; return nil }

func boundSum(args [3]int, reply *int) error { *reply = 78; return nil }

func try(f func() string) (r string) {
	defer func() {
		if e := recover(); e != nil {
			r = "PANIC"
		}
	}()
	return f()
}

func line(n int, name string, parts ...string) {
	r := ""
	for _, p := range parts {
		r += p + " "
	}
	fmt.Printf("%04d %-28s %s\n", n, name, r)
}

func main() {
	a, s, v := &Arith{}, &Svc{Val: Val{N: 10}}, Val{N: 20}
	at, st, vt, svt := reflect.TypeOf(a), reflect.TypeOf(s), reflect.TypeOf(v), reflect.TypeOf(*s)
	sum, _ := at.MethodByName("Sum")
	hash, _ := at.MethodByName("Hash")
	svcSum, _ := st.MethodByName("Sum")
	vsum, _ := vt.MethodByName("VSum")
	svcV, _ := svt.MethodByName("VSum")
	var h hooks
	hv := reflect.ValueOf(&h).Elem()
	ht := hv.Type()
	in3 := [3]int{1, 2, 3}

	// 1: a method's Func set into a func-typed field, then called through the field.
	line(1, "field.Set(method.Func)",
		try(func() string { hv.Field(0).Set(sum.Func); var n int; h.Sum(a, in3, &n); return fmt.Sprint(n) }),
		try(func() string { hv.Field(1).Set(svcSum.Func); var n int; h.SvcSum(s, in3, &n); return fmt.Sprint(n) }),
		try(func() string { hv.Field(2).Set(vsum.Func); var n int; h.VSum(v, in3, &n); return fmt.Sprint(n) }),
		try(func() string { hv.Field(3).Set(svcV.Func); var n int; h.SvcV(*s, in3, &n); return fmt.Sprint(n) }),
		try(func() string { hv.Field(5).Set(hash.Func); return fmt.Sprint(h.Hash(a, []byte("ab"))) }))
	h = hooks{}
	// 2: a bound method set into a field.
	line(2, "field.Set(value.Method)",
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(a).MethodByName("Sum"))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(s).MethodByName("Sum"))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(v).MethodByName("VSum"))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(6).Set(reflect.ValueOf(a).MethodByName("Hash"))
			return fmt.Sprint(h.BHash([]byte("abc")))
		}))
	h = hooks{}
	// 3: a func value set into a field.
	line(3, "field.Set(func value)",
		try(func() string {
			hv.Field(0).Set(reflect.ValueOf(declSum))
			var n int
			h.Sum(a, in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(0).Set(reflect.ValueOf((*Arith).Sum))
			var n int
			h.Sum(a, in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(1).Set(reflect.ValueOf((*Svc).Sum))
			var n int
			h.SvcSum(s, in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(boundSum))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(a.Sum))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(s.Sum))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			hv.Field(4).Set(reflect.ValueOf(func(x [3]int, r *int) error { *r = x[2]; return nil }))
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}))
	h = hooks{}
	// 4: a variable, a slice and a map of funcs filled by reflection.
	var target func(*Arith, [3]int, *int) error
	var svcTarget func(*Svc, [3]int, *int) error
	list := []func([3]int, *int) error{}
	byName := map[string]func(*Svc, [3]int, *int) error{}
	line(4, "variable, slice, map",
		try(func() string {
			reflect.ValueOf(&target).Elem().Set(sum.Func)
			var n int
			target(a, in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			reflect.ValueOf(&svcTarget).Elem().Set(svcSum.Func)
			var n int
			svcTarget(s, in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			lv := reflect.Append(reflect.ValueOf(list), reflect.ValueOf(a).MethodByName("Sum"), reflect.ValueOf(s.Sum), reflect.ValueOf(boundSum))
			return fmt.Sprint(lv.Len())
		}),
		try(func() string {
			reflect.ValueOf(byName).SetMapIndex(reflect.ValueOf("sum"), svcSum.Func)
			return fmt.Sprint(len(byName))
		}),
		try(func() string {
			reflect.ValueOf(byName).SetMapIndex(reflect.ValueOf("expr"), reflect.ValueOf((*Svc).Sum))
			return fmt.Sprint(len(byName))
		}))
	// 5: reflect.MakeFunc from a field's type.
	line(5, "MakeFunc(field.Type)",
		try(func() string {
			f := reflect.MakeFunc(ht.Field(4).Type, func(args []reflect.Value) []reflect.Value {
				args[1].Elem().SetInt(int64(args[0].Len()*100) + args[0].Index(2).Int())
				return []reflect.Value{reflect.Zero(ht.Field(4).Type.Out(0))}
			})
			hv.Field(4).Set(f)
			var n int
			h.Bound(in3, &n)
			return fmt.Sprint(n)
		}),
		try(func() string {
			f := reflect.MakeFunc(sum.Type, func(args []reflect.Value) []reflect.Value {
				args[2].Elem().SetInt(int64(args[1].Len()))
				return []reflect.Value{reflect.Zero(sum.Type.Out(0))}
			})
			var n int
			f.Call([]reflect.Value{reflect.ValueOf(a), reflect.ValueOf(in3), reflect.ValueOf(&n)})
			return fmt.Sprint(n)
		}),
		try(func() string {
			f := reflect.MakeFunc(svcSum.Type, func(args []reflect.Value) []reflect.Value {
				args[2].Elem().SetInt(int64(args[1].Len()))
				return []reflect.Value{reflect.Zero(svcSum.Type.Out(0))}
			})
			fn := f.Interface().(func(*Svc, [3]int, *int) error)
			var n int
			fn(s, in3, &n)
			return fmt.Sprint(n)
		}))
	h = hooks{}
	// 6: a signature checked against a wanted one, whole and parameter by parameter.
	check := func(m reflect.Type, want reflect.Type) string {
		return try(func() string {
			same := m.NumIn() == want.NumIn() && m.NumOut() == want.NumOut()
			for i := 0; same && i < m.NumIn(); i++ {
				same = m.In(i) == want.In(i)
			}
			for i := 0; same && i < m.NumOut(); i++ {
				same = m.Out(i) == want.Out(i)
			}
			return fmt.Sprint(m == want, m.AssignableTo(want), same)[:0] + fmt.Sprint(m == want)[:1] + fmt.Sprint(m.AssignableTo(want))[:1] + fmt.Sprint(same)[:1]
		})
	}
	var nilSum func(*Arith, [3]int, *int) error
	var nilSvc func(*Svc, [3]int, *int) error
	var nilVal func(Val, [3]int, *int) error
	var nilHash func(*Arith, []byte) [4]byte
	line(6, "pointer method vs wanted", check(sum.Type, ht.Field(0).Type), check(sum.Type, reflect.TypeOf(nilSum)), check(sum.Type, reflect.TypeFor[func(*Arith, [3]int, *int) error]()),
		check(sum.Type, reflect.TypeOf(declSum)), check(sum.Type, reflect.TypeOf(hooks{Sum: declSum}.Sum)), check(reflect.TypeOf((*Arith).Sum), reflect.TypeOf(nilSum)), check(hash.Type, reflect.TypeOf(nilHash)), check(hash.Type, ht.Field(5).Type))
	line(7, "promoted method vs wanted", check(svcSum.Type, ht.Field(1).Type), check(svcSum.Type, reflect.TypeOf(nilSvc)), check(svcSum.Type, reflect.TypeFor[func(*Svc, [3]int, *int) error]()),
		check(svcSum.Type, reflect.TypeOf(func(*Svc, [3]int, *int) error { return nil })), check(reflect.TypeOf((*Svc).Sum), reflect.TypeOf(nilSvc)), check(reflect.TypeOf((*Svc).Sum), ht.Field(1).Type), check(svcV.Type, ht.Field(3).Type), check(reflect.TypeOf(Svc.VSum), ht.Field(3).Type))
	line(8, "value method vs wanted", check(vsum.Type, ht.Field(2).Type), check(vsum.Type, reflect.TypeOf(nilVal)), check(vsum.Type, reflect.TypeFor[func(Val, [3]int, *int) error]()), check(reflect.TypeOf(Val.VSum), reflect.TypeOf(nilVal)))
	line(9, "bound method vs wanted", check(reflect.ValueOf(a).MethodByName("Sum").Type(), ht.Field(4).Type), check(reflect.ValueOf(s).MethodByName("Sum").Type(), ht.Field(4).Type),
		check(reflect.TypeOf(a.Sum), ht.Field(4).Type), check(reflect.TypeOf(s.Sum), ht.Field(4).Type), check(reflect.TypeOf(boundSum), ht.Field(4).Type), check(reflect.TypeOf(s.Sum), reflect.TypeOf(boundSum)))
	// 10: a parameter's type against a type the program names.
	arr3, arr4, b4 := reflect.TypeOf([3]int{}), reflect.TypeOf([4]int{}), reflect.TypeFor[[4]byte]()
	line(10, "parameter vs named type", fmt.Sprint(sum.Type.In(1) == arr3, sum.Type.In(1) == arr4, svcSum.Type.In(1) == arr3, svcSum.Type.In(1) == arr4, vsum.Type.In(1) == arr3, svcV.Type.In(1) == arr3,
		hash.Type.Out(0) == b4, reflect.TypeOf((*Svc).Sum).In(1) == arr3, reflect.TypeOf(s.Sum).In(0) == arr3, reflect.ValueOf(s).MethodByName("Sum").Type().In(0) == arr3, ht.Field(0).Type.In(1) == arr3, reflect.TypeOf(nilSum).In(1) == arr3))
	// 11: a registry keyed by a func's type: registered one way, looked up another.
	reg := map[reflect.Type]string{}
	reg[sum.Type] = "by method"
	reg[svcSum.Type] = "by promoted"
	found := func(t reflect.Type) string { _, ok := reg[t]; return fmt.Sprint(ok)[:1] }
	line(11, "registry by func type", fmt.Sprint(len(reg)), found(reflect.TypeOf((*Arith).Sum)), found(reflect.TypeOf(declSum)), found(reflect.TypeOf(nilSum)), found(ht.Field(0).Type), found(reflect.TypeFor[func(*Arith, [3]int, *int) error]()),
		found(reflect.TypeOf((*Svc).Sum)), found(reflect.TypeOf(nilSvc)), found(ht.Field(1).Type), found(reflect.TypeFor[func(*Svc, [3]int, *int) error]()), found(reflect.TypeOf(func(*Svc, [3]int, *int) error { return nil })))
	fmt.Println("calls", a.calls, s.calls)
}
