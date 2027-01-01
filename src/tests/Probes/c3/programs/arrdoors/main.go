package main

import (
	"fmt"
	"reflect"
)

type S struct {
	N int
	A [2]int
}
type T struct {
	S
	B [2][2]int
	I any
}
type Shower interface{ Show() int }

func (s S) Show() int     { return s.A[0] }
func (s *S) Put(x [2]int) { s.A = x }
func (s S) With(x [2]int) S {
	s.A = x
	x[0] = -9
	return s
}

type V = reflect.Value

func of(p any) V { return reflect.ValueOf(p).Elem() }

func door(name string, f func(say func(...any))) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(name, "PANIC", e)
		}
	}()
	f(func(xs ...any) { fmt.Println(append([]any{name}, xs...)...) })
}

func main() {
	A, St := reflect.TypeFor[[2]int](), reflect.TypeFor[S]()
	_ = St
	door("Interface", func(say func(...any)) {
		x, s := [2]int{1, 2}, S{1, [2]int{2, 3}}
		a, b, c := of(&x).Interface(), of(&s).Interface(), of(&s).Field(1).Interface()
		x[0], s.A[0] = 100, 200
		d := reflect.ValueOf(x)
		e := d.Interface().([2]int)
		e[0] = 5
		say(a, b, c, d, e)
	})
	door("TypeAssert-like", func(say func(...any)) {
		x := [2]int{1, 2}
		v := reflect.ValueOf(x)
		a := v.Interface().([2]int)
		a[0] = 9
		p := v.Interface()
		q := p.([2]int)
		q[1] = 8
		say(x, v, a, p, q)
	})
	door("Set", func(say func(...any)) {
		x, y := [2]int{1, 2}, [2]int{}
		s, t := S{1, [2]int{2, 3}}, S{}
		keep := y[:]
		pt := &t.A[0]
		of(&y).Set(of(&x))
		of(&t).Set(of(&s))
		x[0], s.A[0] = 100, 200
		y[1], t.A[1] = 50, 60
		of(&y).Set(reflect.ValueOf(y))
		v := reflect.ValueOf([2]int{7, 7})
		z := [2]int{}
		of(&z).Set(v)
		z[0] = 8
		say(x, y, s, t, keep, *pt, v, z)
	})
	door("Set field, elem", func(say func(...any)) {
		x, t, l := [2]int{1, 2}, T{}, make([][2]int, 2)
		of(&t).Field(0).Field(1).Set(of(&x))
		of(&t).Field(1).Index(1).Set(of(&x))
		of(&t).Field(2).Set(of(&x))
		reflect.ValueOf(l).Index(0).Set(of(&x))
		reflect.ValueOf(l).Index(1).Set(reflect.ValueOf(l).Index(0))
		x[0] = 100
		l[0][1] = 200
		say(x, t, l)
	})
	door("SetZero", func(say func(...any)) {
		x := [2]int{1, 2}
		v := of(&x)
		a, k := v.Interface(), x[:]
		v.SetZero()
		say(a, x, k)
	})
	door("Append", func(say func(...any)) {
		x := [2]int{1, 2}
		l := reflect.Append(reflect.ValueOf([][2]int{}), of(&x), reflect.ValueOf(x))
		al := reflect.Append(reflect.ValueOf([]any{}), of(&x))
		x[0] = 100
		l2 := reflect.AppendSlice(reflect.ValueOf([][2]int{}), l)
		l.Index(0).Index(1).SetInt(50)
		say(l, l2, al)
	})
	door("SetMapIndex", func(say func(...any)) {
		x := [2]int{1, 2}
		m := reflect.MakeMap(reflect.MapOf(A, A))
		m.SetMapIndex(of(&x), of(&x))
		x[0] = 100
		n := m.Interface().(map[[2]int][2]int)
		say(n, n[[2]int{1, 2}])
	})
	door("MapIndex", func(say func(...any)) {
		m := map[string]S{"k": {1, [2]int{1, 2}}}
		v := reflect.ValueOf(m).MapIndex(reflect.ValueOf("k"))
		a := v.Interface().(S)
		a.A[0] = 9
		m["k"] = S{2, [2]int{3, 4}}
		say(v, a, m, v.CanAddr())
	})
	door("MapRange", func(say func(...any)) {
		m := map[[2]int][2]int{{1, 2}: {3, 4}}
		var k, e V
		kv, ev := [2]int{}, [2]int{}
		it := reflect.ValueOf(m).MapRange()
		for it.Next() {
			k, e = it.Key(), it.Value()
			of(&kv).SetIterKey(it)
			of(&ev).SetIterValue(it)
		}
		kv[0], ev[0] = 50, 60
		a := e.Interface().([2]int)
		a[1] = 7
		ks := reflect.ValueOf(m).MapKeys()[0]
		b := ks.Interface().([2]int)
		b[0] = 8
		m[[2]int{1, 2}] = [2]int{9, 9}
		say(k, e, kv, ev, a, ks, b, m)
	})
	door("Call", func(say func(...any)) {
		x := [2]int{1, 2}
		var kept [2]int
		f := reflect.ValueOf(func(a [2]int, r ...[2]int) ([2]int, [][2]int) { kept = a; a[0] = -1; return a, r })
		vx := of(&x)
		r := f.Call([]V{vx, vx, vx})
		x[0] = 100
		w := r[0].Interface().([2]int)
		w[1] = 5
		say(x, kept, r[0], r[1], w)
		s := S{1, [2]int{1, 2}}
		r = of(&s).MethodByName("With").Call([]V{vx})
		reflect.ValueOf(&s).MethodByName("Put").Call([]V{vx})
		x[1] = 300
		say(s, r[0], x)
		r = f.CallSlice([]V{vx, reflect.ValueOf([][2]int{{1, 1}})})
		say(r[0], r[1], x)
	})
	door("Method", func(say func(...any)) {
		s := S{1, [2]int{1, 2}}
		m := of(&s).MethodByName("Show")
		g := m.Interface().(func() int)
		h := reflect.ValueOf(s).MethodByName("Show")
		s.A[0] = 100
		say(g(), h.Call(nil)[0], s.Show())
	})
	door("Method late", func(say func(...any)) {
		s := S{1, [2]int{1, 2}}
		m := of(&s).MethodByName("Show")
		s.A[0] = 100
		say(m.Call(nil)[0])
	})
	door("Send, Recv", func(say func(...any)) {
		x := [2]int{1, 2}
		c, ca := make(chan [2]int, 3), make(chan any, 1)
		vc := reflect.ValueOf(c)
		vc.Send(of(&x))
		vc.TrySend(of(&x))
		reflect.ValueOf(ca).Send(of(&x))
		x[0] = 100
		a, _ := vc.Recv()
		b, _ := vc.TryRecv()
		i, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: vc, Send: of(&x)}})
		x[1] = 200
		_, e, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: vc}})
		w := e.Interface().([2]int)
		w[0] = 7
		say(a, b, i, e, w, <-ca)
	})
	door("Copy", func(say func(...any)) {
		l, k := [][2]int{{1, 2}, {3, 4}}, make([][2]int, 2)
		p := &k[0]
		n := reflect.Copy(reflect.ValueOf(k), reflect.ValueOf(l))
		l[0][0], k[1][0] = 100, 200
		ar := [2][2]int{}
		reflect.Copy(of(&ar), reflect.ValueOf(l))
		l[1][1] = 300
		reflect.Copy(reflect.ValueOf(l).Slice(1, 2), reflect.ValueOf(l))
		l[0][1] = 400
		say(n, l, k, *p, ar)
	})
	door("Zero", func(say func(...any)) {
		z := reflect.Zero(St)
		a := z.Interface().(S)
		a.A[0] = 5
		var s, t S
		of(&s).Set(z)
		s.A[1] = 6
		of(&t).Set(reflect.Zero(St))
		y := reflect.New(St).Elem()
		y.Field(1).Index(0).SetInt(3)
		say(z, a, s, t, reflect.Zero(St), y, reflect.New(St).Elem())
	})
	door("Indirect, Elem", func(say func(...any)) {
		x := [2]int{1, 2}
		v := reflect.Indirect(reflect.ValueOf(&x))
		x[0] = 100
		v.Index(1).SetInt(200)
		var i any = x
		e := of(&i).Elem()
		i = [2]int{5, 5}
		x[0] = 7
		say(v, x, e, e.CanAddr(), i)
	})
	door("Swapper", func(say func(...any)) {
		l := [][2]int{{1, 2}, {3, 4}}
		p, k := &l[0], l[0][:]
		x := l[0]
		reflect.Swapper(l)(0, 1)
		l[0][0] = 100
		say(l, *p, k, x)
	})
	door("Slice", func(say func(...any)) {
		x := [4]int{1, 2, 3, 4}
		v := of(&x).Slice(1, 3)
		x[1] = 100
		v.Index(1).SetInt(200)
		l := reflect.ValueOf([][2]int{{1, 2}, {3, 4}})
		m := l.Slice(0, 1)
		m.Index(0).Index(0).SetInt(9)
		say(v, x, l, m)
	})
	door("Index, Field", func(say func(...any)) {
		t := T{S{1, [2]int{1, 2}}, [2][2]int{{1, 2}, {3, 4}}, [2]int{5, 6}}
		r, a := reflect.ValueOf(t), of(&t)
		f, g, h := r.Field(0), r.Field(1).Index(0), r.Field(2)
		af, ag, ah := a.Field(0), a.Field(1).Index(0), a.Field(2).Elem()
		t.A[0], t.B[0][0], t.I = 100, 200, 300
		say(f, g, h, af, ag, ah, r)
		q := g.Interface().([2]int)
		q[0] = 1000
		say(r)
	})
	door("Seq", func(say func(...any)) {
		l := [][2]int{{1, 2}, {3, 4}}
		var got []V
		for _, e := range reflect.ValueOf(l).Seq2() {
			got = append(got, e)
		}
		l[0][0] = 100
		ar := [2][2]int{{1, 2}, {3, 4}}
		for _, e := range reflect.ValueOf(ar).Seq2() {
			got = append(got, e)
		}
		for k, e := range reflect.ValueOf(map[[2]int]S{{1, 2}: {1, [2]int{1, 2}}}).Seq2() {
			got = append(got, k, e)
		}
		ar[0][0] = 200
		say(got[0], got[1], got[2], got[3], got[4], got[5])
	})
	door("Seq func", func(say func(...any)) {
		x := [2]int{1, 2}
		it := func(y func([2]int) bool) { y(x); x[0]++; y(x) }
		var got []V
		for e := range reflect.ValueOf(it).Seq() {
			got = append(got, e)
		}
		say(got[0], got[1], x)
	})
	door("Grow, SetLen", func(say func(...any)) {
		l := [][2]int{{1, 2}}
		old := l
		v := of(&l)
		v.Grow(5)
		v.SetLen(2)
		l[0][0] = 100
		v.SetCap(2)
		v.Clear()
		say(l, old)
	})
	door("StructOf, ArrayOf", func(say func(...any)) {
		x := [2]int{1, 2}
		st := reflect.New(reflect.StructOf([]reflect.StructField{{Name: "F", Type: A}})).Elem()
		st.Field(0).Set(of(&x))
		ar := reflect.New(reflect.ArrayOf(2, A)).Elem()
		ar.Index(1).Set(of(&x))
		a, b := st.Interface(), ar.Interface()
		x[0] = 100
		st.Field(0).Index(0).SetInt(50)
		ar.Index(1).Index(0).SetInt(60)
		say(a, b, st, ar)
	})
	door("NewAt, Addr, Pointer", func(say func(...any)) {
		x := [2]int{1, 2}
		p := of(&x).Addr().Interface().(*[2]int)
		p[0] = 9
		c := of(&x).Index(1).Addr().Interface().(*int)
		*c = 8
		say(x, *p, p == &x)
	})
	door("Equal, DeepEqual", func(say func(...any)) {
		x, y := [2]int{1, 2}, [2]int{1, 2}
		say(of(&x).Equal(of(&y)), reflect.DeepEqual(x, y), of(&x).Comparable())
	})
	door("deep copy by hand", func(say func(...any)) {
		t := T{S{1, [2]int{1, 2}}, [2][2]int{{1, 2}, {3, 4}}, [2]int{5, 6}}
		var dc func(dst, src V)
		dc = func(dst, src V) {
			switch src.Kind() {
			case reflect.Struct:
				for i := range src.NumField() {
					dc(dst.Field(i), src.Field(i))
				}
			case reflect.Array:
				for i := range src.Len() {
					dc(dst.Index(i), src.Index(i))
				}
			case reflect.Interface:
				c := reflect.New(src.Elem().Type()).Elem()
				dc(c, src.Elem())
				dst.Set(c)
				c.Index(0).SetInt(-1)
			default:
				dst.Set(src)
			}
		}
		var u T
		dc(of(&u), of(&t))
		t.A[0], t.B[1][1] = 100, 200
		w := reflect.New(reflect.TypeOf(t))
		w.Elem().Set(of(&t))
		t.B[0] = [2]int{}
		say(t, u, w.Elem())
	})
}
