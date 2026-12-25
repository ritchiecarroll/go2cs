package main

import (
	"errors"
	"fmt"
	"reflect"

	"example.com/rfv/lib"
)

type Namer interface{ Name() string }

type I int
type I2 I
type U8 uint8
type F float64
type C128 complex128
type Bo bool
type St string
type By []byte
type L []int
type LI []I
type LL []L
type LSt []S
type LP []*S
type A [3]I
type AA [2]A
type M map[St]I
type ML map[I]L
type MA map[A]M
type Ch chan I
type Fn func(I, ...St) (L, error)
type Err struct{ s string }
type S struct {
	N  I
	L  L
	A  A
	M  M
	P  *S
	F  Fn
	E  error
	X  any
	Nm Namer
	C  Ch
	G  G[I]
	In struct{ Z St }
	emb
	LL LL
	PI *I
}
type emb struct{ Q I }
type Emb struct{ Q I }
type T struct {
	Emb
	*S
}
type G[X any] struct {
	V  X
	Vs []X
	W  GL[X]
	Mp map[string]X
}
type GL[X any] []X
type GM[K comparable, V any] map[K]V
type GF[X any] func(X) GL[X]
type GA[X any] [2]X
type GN[X any] struct {
	Next *GN[X]
	V    X
}
type PS *S

func (i I) Name() string        { return fmt.Sprint("I ", int(i)) }
func (i I2) Name() string       { return "I2" }
func (l L) Name() string        { return fmt.Sprint("L ", len(l)) }
func (l LI) Name() string       { return "LI" }
func (l LL) Name() string       { return "LL" }
func (a A) Name() string        { return fmt.Sprint("A ", a[0]) }
func (a AA) Name() string       { return "AA" }
func (m M) Name() string        { return fmt.Sprint("M ", len(m)) }
func (m ML) Name() string       { return "ML" }
func (c Ch) Name() string       { return fmt.Sprint("Ch ", cap(c)) }
func (f Fn) Name() string       { return "Fn" }
func (s St) Name() string       { return "St " + string(s) }
func (b By) Name() string       { return "By " + string(b) }
func (u U8) Name() string       { return "U8" }
func (f F) Name() string        { return "F" }
func (c C128) Name() string     { return "C128" }
func (b Bo) Name() string       { return "Bo" }
func (s S) Name() string        { return "S" }
func (s *S) Ptr() string        { return "*S" }
func (e Err) Error() string     { return e.s }
func (g G[X]) Name() string     { return "G" }
func (g *G[X]) Ptr() string     { return "*G" }
func (g GL[X]) Name() string    { return fmt.Sprint("GL ", len(g)) }
func (g GM[K, V]) Name() string { return fmt.Sprint("GM ", len(g)) }
func (g GF[X]) Name() string    { return "GF" }
func (g GA[X]) Name() string    { return "GA" }

func (s S) Get(i I) (L, I, error) { return L{int(i)}, i + 1, nil }
func (s S) Any() any              { return L{1} }
func (s S) Nam() Namer            { return I(4) }
func (l L) With(x I, y ...I) LI   { return append(LI{x}, y...) }
func (g G[X]) Vals(x X) GL[X]     { return GL[X]{x, g.V} }

// sh prints the type of v, its kind, its methods, its settability, and calls Name when there is one.
func sh(tag string, v reflect.Value) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(" PANIC", r)
		}
	}()
	if !v.IsValid() {
		fmt.Println(tag, "invalid")
		return
	}
	t := v.Type()
	fmt.Print(tag, " ", t, " ", t.Kind(), " name=", t.Name(), " pkg=", t.PkgPath(), " m=", t.NumMethod(), "/", v.NumMethod(), " set=", v.CanSet(), " addr=", v.CanAddr(), " if=", v.CanInterface())
	if v.CanInterface() {
		x := v.Interface()
		fmt.Printf(" %T same=%v", x, v.Kind() == reflect.Interface || reflect.TypeOf(x) == t)
		if n, ok := x.(Namer); ok && !(v.Kind() == reflect.Pointer && v.IsNil()) {
			fmt.Print(" [", n.Name(), "]")
		}
		if n, ok := x.(interface{ Ptr() string }); ok {
			fmt.Print(" [", n.Ptr(), "]")
		}
	}
	if m := v.MethodByName("Name"); m.IsValid() && v.CanInterface() && !(v.Kind() == reflect.Pointer && v.IsNil()) && !(v.Kind() == reflect.Interface && v.IsNil()) {
		fmt.Print(" {", m.Call(nil)[0], " ", m.Type(), "}")
	}
	fmt.Println()
}

// walk visits every Value that v's methods give back.
func walk(tag string, v reflect.Value, d int) {
	sh(tag, v)
	if d == 0 || !v.IsValid() {
		return
	}
	d--
	switch v.Kind() {
	case reflect.Slice:
		z := reflect.Zero(v.Type().Elem())
		walk(tag+".SliceV", v.Slice(0, v.Len()), 0)
		walk(tag+".Slice3", v.Slice3(0, 0, v.Cap()), 0)
		walk(tag+".Append", reflect.Append(v, z), 0)
		walk(tag+".AppendSlice", reflect.AppendSlice(v, v), 0)
		walk(tag+".MakeSlice", reflect.MakeSlice(v.Type(), 1, 2), d)
		if v.Len() > 0 {
			walk(tag+"[0]", v.Index(0), d)
		}
		for i, e := range v.Seq2() {
			sh(tag+".Seq2", i)
			sh(tag+".Seq2v", e)
			break
		}
	case reflect.Array:
		walk(tag+"[0]", v.Index(0), d)
		if v.CanAddr() {
			walk(tag+".Slice", v.Slice(0, 1), 0)
		}
		for i, e := range v.Seq2() {
			sh(tag+".Seq2", i)
			sh(tag+".Seq2v", e)
			break
		}
	case reflect.Map:
		walk(tag+".MakeMap", reflect.MakeMap(v.Type()), 0)
		walk(tag+".MakeMapN", reflect.MakeMapWithSize(v.Type(), 3), 0)
		sh(tag+".zeroKey", v.MapIndex(reflect.Zero(v.Type().Key())))
		if v.Len() > 0 {
			k := v.MapKeys()[0]
			walk(tag+".Key", k, d)
			walk(tag+".MapIndex", v.MapIndex(k), d)
			it := v.MapRange()
			it.Next()
			walk(tag+".ItKey", it.Key(), 0)
			walk(tag+".ItVal", it.Value(), 0)
			for k, e := range v.Seq2() {
				sh(tag+".Seq2", k)
				sh(tag+".Seq2v", e)
				break
			}
			n := reflect.New(v.Type().Elem()).Elem()
			n.SetIterValue(it)
			sh(tag+".SetIter", n)
		}
	case reflect.Pointer:
		walk(tag+".Elem", v.Elem(), d)
		sh(tag+".Indirect", reflect.Indirect(v))
	case reflect.Interface:
		walk(tag+".Elem", v.Elem(), d)
	case reflect.Struct:
		for i := range v.NumField() {
			walk(tag+"."+v.Type().Field(i).Name, v.Field(i), d)
		}
		sh(tag+".FieldByName", v.FieldByName("L"))
		sh(tag+".Q", v.FieldByName("Q"))
	case reflect.Chan:
		walk(tag+".MakeChan", reflect.MakeChan(v.Type(), 2), 0)
		if v.Cap() > 0 {
			v.Send(reflect.Zero(v.Type().Elem()))
			x, _ := v.Recv()
			sh(tag+".Recv", x)
			x, _ = v.TryRecv()
			sh(tag+".TryRecv", x)
		}
	}
	if v.CanAddr() {
		sh(tag+".Addr", v.Addr())
	}
	sh(tag+".New", reflect.New(v.Type()))
	sh(tag+".NewElem", reflect.New(v.Type()).Elem())
	sh(tag+".Zero", reflect.Zero(v.Type()))
	if v.CanInterface() {
		sh(tag+".Conv", v.Convert(v.Type()))
	}
}

func conv(x, to any) {
	t := reflect.TypeOf(to).Elem()
	sh(fmt.Sprintf("Convert %T to %v", x, t), reflect.ValueOf(x).Convert(t))
}

func call(tag string, f reflect.Value, a ...any) {
	in := []reflect.Value{}
	for _, x := range a {
		in = append(in, reflect.ValueOf(x))
	}
	for i, r := range f.Call(in) {
		sh(fmt.Sprint(tag, " result ", i), r)
	}
}

func main() {
	i := I(3)
	s := S{N: 1, L: L{1, 2}, A: A{1}, M: M{"a": 1}, F: func(I, ...St) (L, error) { return L{1}, Err{"e"} }, E: Err{"x"}, X: L{5}, Nm: I(8), C: make(Ch, 1), G: G[I]{V: 2, Vs: []I{1}, W: GL[I]{3}, Mp: map[string]I{"k": 4}}, LL: LL{{1}, {2}}, PI: &i}
	s.P = &S{N: 7}
	s.In.Z = "z"
	walk("S", reflect.ValueOf(s), 3)
	walk("&S", reflect.ValueOf(&s), 4)
	walk("T", reflect.ValueOf(&T{Emb{5}, &s}).Elem(), 1)
	for n, x := range []any{I2(1), By("b"), LI{1}, LL{{1}}, LSt{{}}, LP{{}, nil}, AA{}, ML{1: {2}}, MA{{1}: {"x": 1}}, make(Ch, 1), GL[string]{"a"}, GL[L]{{1}}, GM[I, L]{1: {2}}, GM[string, GL[I]]{"q": {1}}, GF[I](func(x I) GL[I] { return GL[I]{x} }), GA[I]{1, 2}, &GN[I]{V: 1, Next: &GN[I]{V: 2}}, PS(&s),
		lib.List{1}, lib.Pair[I, L]{1, L{2}}, &lib.Pair[string, lib.Int]{"a", 2}, lib.Vec[lib.Int]{1}, lib.Vec[lib.Pair[int, L]]{{1, L{1}}}, map[lib.Int]lib.List{1: {2}}, []lib.Vec[I]{{1}}, [1]GA[L]{}} {
		walk(fmt.Sprint("#", n), reflect.ValueOf(x), 2)
	}
	conv(3, new(I))
	conv(I(3), new(I2))
	conv(I(65), new(St))
	conv(I(3), new(F))
	conv(F(3.7), new(I))
	conv(2, new(U8))
	conv(1i, new(C128))
	conv(true, new(Bo))
	conv("ab", new(By))
	conv(St("ab"), new([]byte))
	conv(By("ab"), new(St))
	conv([]rune("ab"), new(St))
	conv([]int{1, 2}, new(L))
	conv(L{1, 2}, new([]int))
	conv(L{1, 2}, new(GL[int]))
	conv([]I{1, 2, 3}, new([3]I))
	conv(LI{1, 2, 3}, new(A))
	conv(LI{1, 2, 3}, new(*A))
	conv([3]I{1, 2, 3}, new(A))
	conv(map[St]I{"a": 1}, new(M))
	conv(M{}, new(map[St]I))
	conv(make(chan I), new(Ch))
	conv(make(Ch), new(<-chan I))
	conv(func(I, ...St) (L, error) { return nil, nil }, new(Fn))
	conv(I(1), new(any))
	conv(I(1), new(Namer))
	conv(Err{"x"}, new(error))
	conv(&s, new(PS))
	conv(lib.List{1}, new([]lib.Int))
	conv(lib.List{1}, new(lib.Vec[lib.Int]))
	v := reflect.ValueOf(s)
	call("Get", v.MethodByName("Get"), I(5))
	call("Any", v.MethodByName("Any"))
	call("Nam", v.MethodByName("Nam"))
	call("Type.Method", v.Type().Method(1).Func, s, I(3))
	call("F", v.FieldByName("F"), I(5), St("x"))
	call("With", reflect.ValueOf(L{}).MethodByName("With"), I(5), I(6))
	call("Vals", reflect.ValueOf(G[I]{V: 3}).MethodByName("Vals"), I(5))
	call("GF", reflect.ValueOf(GF[I](func(x I) GL[I] { return GL[I]{x} })), I(5))
	call("errors.New", reflect.ValueOf(errors.New), "x")
	for i, r := range reflect.ValueOf(L{}.With).CallSlice([]reflect.Value{reflect.ValueOf(I(1)), reflect.ValueOf([]I{2})}) {
		sh(fmt.Sprint("CallSlice ", i), r)
	}
	mf := reflect.MakeFunc(reflect.TypeFor[Fn](), func(a []reflect.Value) []reflect.Value {
		sh("MakeFunc arg0", a[0])
		sh("MakeFunc arg1", a[1])
		return []reflect.Value{reflect.ValueOf(L{9}), reflect.Zero(reflect.TypeFor[error]())}
	})
	sh("MakeFunc", mf)
	call("MakeFunc", mf, I(5), St("x"))
	l, e := mf.Interface().(Fn)(1, "q")
	fmt.Println(l, e)
	j, r, ok := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(func() Ch { c := make(Ch, 1); c <- 4; return c }())}})
	fmt.Println(j, ok)
	sh("Select", r)
}
