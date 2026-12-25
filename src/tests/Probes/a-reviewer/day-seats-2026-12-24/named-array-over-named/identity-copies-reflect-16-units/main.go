// A type defined over another NAMED array: type E [3]int; type E2 E. Its text, its identity, its copies.
package main

import (
	"fmt"
	"reflect"

	"pna1/lib"
)

type E [3]int
type E2 E
type E3 E2
type M [2][3]int
type M2 M
type MyID lib.ID
type MyGrid lib.Grid
type Same = lib.ID

func (e E2) Sum() int         { return e[0] + e[1] + e[2] }
func (e *E2) Set(i, v int)    { e[i] = v }
func (e E2) With(i, v int) E2 { e[i] = v; return e }

type holder struct {
	F  E2
	P  *E2
	A  [2]E2
	S  [][2]E2
	Mp map[E2]E2
	ID MyID
}

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func which(x any) string {
	switch x.(type) {
	case E:
		return "E"
	case E2:
		return "E2"
	case E3:
		return "E3"
	case [3]int:
		return "[3]int"
	case M:
		return "M"
	case M2:
		return "M2"
	case [2][3]int:
		return "[2][3]int"
	case lib.ID:
		return "lib.ID"
	case MyID:
		return "MyID"
	case [16]byte:
		return "[16]byte"
	case *E2:
		return "*E2"
	case [2]E2:
		return "[2]E2"
	case [2]E:
		return "[2]E"
	}
	return "other"
}

func mod(x E2) E2 { x[0] += 100; return x }

func main() {
	a := E2{1, 2, 3}
	e := E{1, 2, 3}
	show("01 %T", func() string {
		return fmt.Sprintf("%T | %T | %T | %T | %T | %T | %T | %T | %T | %T", a, [2]E2{}, [][2]E2{}, map[E2]E2{}, &a, struct{ F E2 }{}, func(E2) E2 { return a }, make(chan E2), E3{}, [1][2]E3{})
	})
	show("02 %T of the others", func() string {
		return fmt.Sprintf("%T | %T | %T | %T | %T | %T | %T | %T", M2{}, [2]M2{}, []M2{}, MyID{}, [][2]MyID{}, MyGrid{}, map[MyID]MyGrid{}, Same{})
	})
	show("03 %v", func() string {
		h := holder{F: a, P: &a, A: [2]E2{a, a}, S: [][2]E2{{a, a}}, Mp: map[E2]E2{a: a}, ID: MyID(lib.New(1))}
		return fmt.Sprintf("%v | %+v | %#v | %v | %v | %v | %v", a, [2]E2{a}, a, h.A, h.S, h.Mp, M2{{1, 2, 3}, {4, 5, 6}}) + fmt.Sprintf(" | %v %x %v", h.ID[:3], h.ID[14:], lib.New(1))
	})
	show("04 the type by reflect", func() string {
		t, te := reflect.TypeOf(a), reflect.TypeOf(e)
		return fmt.Sprint(t, " ", t.Name(), " ", t.Kind(), " ", t.Len(), " ", t.Elem(), " ", t.Size(), " ", t.Comparable(), " | ", t == te, " ", t.ConvertibleTo(te), te.ConvertibleTo(t), " ", t.AssignableTo(te), " | methods ", t.NumMethod(), reflect.PointerTo(t).NumMethod(), te.NumMethod(), " | ", reflect.TypeOf(E3{}), reflect.TypeOf(E3{}).Len(), reflect.TypeOf(E3{}).NumMethod())
	})
	show("05 the others by reflect", func() string {
		tm, ti, tg := reflect.TypeOf(M2{}), reflect.TypeOf(MyID{}), reflect.TypeOf(MyGrid{})
		return fmt.Sprint(tm, tm.Len(), tm.Elem(), tm.Elem().Len(), " | ", ti, ti.Len(), ti.Elem(), ti.NumMethod(), reflect.TypeOf(lib.ID{}).NumMethod(), ti == reflect.TypeOf(lib.ID{}), ti.ConvertibleTo(reflect.TypeOf(lib.ID{})), reflect.TypeOf(Same{}) == reflect.TypeOf(lib.ID{}), " | ", tg, tg.Len(), tg.Elem(), tg.Size())
	})
	show("06 types reflect makes", func() string {
		t := reflect.TypeOf(a)
		return fmt.Sprint(reflect.ArrayOf(2, t) == reflect.TypeOf([2]E2{}), " ", reflect.SliceOf(reflect.ArrayOf(2, t)) == reflect.TypeOf([][2]E2{}), " ", reflect.MapOf(t, t) == reflect.TypeOf(map[E2]E2{}), " ", reflect.PointerTo(t) == reflect.TypeOf(&a), " ", reflect.ArrayOf(2, t), " ", reflect.SliceOf(reflect.ArrayOf(2, t)), " ", reflect.MapOf(t, t), " ", reflect.ArrayOf(2, t) == reflect.ArrayOf(2, reflect.TypeOf(e)), " ", reflect.StructOf([]reflect.StructField{{Name: "F", Type: t}}), " ", reflect.TypeOf(holder{}).Field(0).Type == t, reflect.TypeOf(holder{}).Field(2).Type.Elem() == t, reflect.TypeOf(holder{}).Field(3).Type.Elem().Elem() == t, reflect.TypeOf(holder{}).Field(4).Type.Key() == t)
	})
	show("07 a type switch and assertions", func() string {
		_, isE := any(a).(E)
		_, isE2 := any(a).(E2)
		_, isArr := any(a).([3]int)
		return fmt.Sprint(which(a), " ", which(e), " ", which(E3{}), " ", which([3]int{}), " ", which(M{}), " ", which(M2{}), " ", which([2][3]int{}), " ", which(lib.ID{}), " ", which(MyID{}), " ", which([16]byte{}), " ", which(Same{}), " ", which(&a), " ", which([2]E2{}), " ", which([2]E{}), " | ", isE, isE2, isArr)
	})
	show("08 copies: assignment, a field, an element, a map, a pointer, a call, an interface", func() string {
		x := E2{1, 2, 3}
		b := x
		b[0] = 9
		s := struct{ F E2 }{x}
		t := s
		t.F[1] = 8
		arr := [2]E2{x, x}
		arr2 := arr
		arr2[0][0] = 7
		m := map[E2]E2{x: x}
		v := m[x]
		v[0] = 5
		p := &x
		q := *p
		q[2] = 4
		r := mod(x)
		var i any = x
		w := x.With(1, 50)
		x[0] = 100
		return fmt.Sprint(x, b, " ", s.F, t.F, " ", arr[0], arr2[0], " ", m[E2{1, 2, 3}], v, " ", q, " ", r, " ", i.(E2), " ", w, " ", p.Sum(), x.Sum())
	})
	show("09 copies in slices of arrays of it", func() string {
		x := E2{1, 2, 3}
		s := [][2]E2{{x, x}}
		s2 := append([][2]E2(nil), s...)
		s2[0][0][0] = 99
		s3 := s
		s3[0][1][1] = 77
		c := make([][2]E2, 1)
		copy(c, s)
		c[0][0][2] = 55
		for _, pair := range s {
			pair[0][0] = -1
		}
		return fmt.Sprint(s, " ", s2, " ", c, " ", len(s), cap(s2) >= 1)
	})
	show("10 methods and method values", func() string {
		x := E2{1, 2, 3}
		x.Set(0, 10)
		f := x.Sum
		g := x.Set
		g(1, 20)
		h := (*E2).Set
		h(&x, 2, 30)
		k := E2.Sum
		var st fmt.Stringer = lib.New(3)
		id := lib.New(3)
		id.Set(0, 0xff)
		my := MyID(id)
		back := lib.ID(my)
		return fmt.Sprint(x, " ", f(), " ", x.Sum(), " ", k(x), " | ", st, " ", id, " ", back, " ", my[0], " ", back == id)
	})
	show("11 a map key and an interface key", func() string {
		m := map[E2]string{{1, 2, 3}: "a"}
		m[E2{1, 2, 3}] += "b"
		m[E2(e)] += "c"
		k := map[any]int{}
		k[E{1}]++
		k[E2{1}]++
		k[E3{1}]++
		k[[3]int{1}]++
		k[E2(E{1})]++
		mt := map[reflect.Type]int{}
		for _, x := range []any{E{}, E2{}, E3{}, [3]int{}, E2{}} {
			mt[reflect.TypeOf(x)]++
		}
		mm := map[[2]E2]int{{a, a}: 1}
		mm[[2]E2{a, a}]++
		return fmt.Sprint(m, " ", len(k), k[E2{1}], " ", len(mt), mt[reflect.TypeOf(a)], " ", mm[[2]E2{a, a}], len(mm), " ", map[MyID]int{MyID(lib.New(1)): 4}[MyID(lib.New(1))])
	})
	show("12 comparisons and DeepEqual", func() string {
		return fmt.Sprint(a == E2{1, 2, 3}, a == E2(e), E(a) == e, any(a) == any(e), any(a) == any(E2{1, 2, 3}), " ", reflect.DeepEqual(a, E2{1, 2, 3}), reflect.DeepEqual(a, e), reflect.DeepEqual([][2]E2{{a, a}}, [][2]E2{{a, a}}), reflect.DeepEqual(map[E2]E2{a: a}, map[E2]E2{a: a}), " ", [2]E2{a, a} == [2]E2{a, a}, M2{{1}} == M2(M{{1}}))
	})
	show("13 reflect New, Zero, Set, Index", func() string {
		t := reflect.TypeOf(a)
		n := reflect.New(t)
		n.Elem().Set(reflect.ValueOf(a))
		n.Elem().Index(0).SetInt(42)
		z := reflect.Zero(t).Interface().(E2)
		x := E2{1, 2, 3}
		reflect.ValueOf(&x).Elem().Index(1).SetInt(22)
		got := reflect.ValueOf(x).Interface().(E2)
		got[2] = 33
		arr := reflect.New(reflect.ArrayOf(2, t)).Elem()
		arr.Index(1).Set(reflect.ValueOf(a))
		arr.Index(1).Index(2).SetInt(9)
		return fmt.Sprint(a, " ", *n.Interface().(*E2), " ", z, " ", x, " ", got, " ", arr.Interface().([2]E2), " ", reflect.ValueOf(a).Len(), reflect.ValueOf(a).Index(2).Int(), " ", n.Type(), n.Elem().Type(), arr.Type())
	})
	show("14 Convert between the two, both ways", func() string {
		te, t := reflect.TypeOf(e), reflect.TypeOf(a)
		c := reflect.ValueOf(a).Convert(te)
		d := reflect.ValueOf(e).Convert(t)
		x := d.Interface().(E2)
		x[0] = 500
		back := reflect.ValueOf(E3{7, 8, 9}).Convert(t).Convert(te).Convert(reflect.TypeOf([3]int{}))
		return fmt.Sprint(c.Type(), c.Interface().(E), " ", d.Type(), d.Interface().(E2), " ", e, " ", back.Type(), back.Interface().([3]int), " ", reflect.ValueOf(MyID(lib.New(5))).Convert(reflect.TypeOf(lib.ID{})).Interface().(lib.ID))
	})
	show("15 method calls by reflect", func() string {
		x := E2{1, 2, 3}
		v := reflect.ValueOf(&x)
		v.MethodByName("Set").Call([]reflect.Value{reflect.ValueOf(0), reflect.ValueOf(10)})
		s := v.MethodByName("Sum").Call(nil)[0].Int()
		w := reflect.ValueOf(x).MethodByName("With").Call([]reflect.Value{reflect.ValueOf(2), reflect.ValueOf(-3)})[0].Interface().(E2)
		return fmt.Sprint(x, " ", s, " ", w, " ", reflect.ValueOf(x).MethodByName("Set").IsValid(), " ", v.Type().Method(0).Name, v.Type().Method(1).Name, v.Type().Method(2).Name, " ", v.Type().Method(0).Type)
	})
	show("16 the holder by reflect", func() string {
		h := holder{F: a, P: &a, A: [2]E2{a, a}, S: [][2]E2{{a, a}}, Mp: map[E2]E2{a: a}, ID: MyID(lib.New(1))}
		v := reflect.ValueOf(&h).Elem()
		out := ""
		for i := 0; i < v.NumField(); i++ {
			out += fmt.Sprint(v.Type().Field(i).Name, " ", v.Field(i).Type(), " ", v.Field(i).Kind(), "; ")
		}
		v.Field(0).Index(0).SetInt(11)
		v.Field(2).Index(1).Index(1).SetInt(12)
		v.Field(3).Index(0).Index(0).Index(2).SetInt(13)
		k := v.Field(4).MapKeys()[0]
		return out + fmt.Sprint(h.F, h.A, h.S, " ", k.Type(), k.Interface().(E2), v.Field(4).MapIndex(k).Interface().(E2), " ", a, " ", fmt.Sprintf("%T %v", v.Field(3).Interface(), v.Field(3).Interface()))
	})
}
