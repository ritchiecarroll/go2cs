package main

import (
	"crypto/sha256"
	"fmt"
	"maps"
	"slices"

	"P3X1/lib"
)

type quad [4]int
type rows [][3]int
type alias = [3]int

type S struct {
	a [3]int
	p *[3]int
	s [][3]int
	m map[string][3]int
	c chan [3]int
	e any
}

type G[T any] struct{ v T }

var pkgArr [3]int
var pkgSlice [][3]int
var pkgMap map[string][3]int

func zero[T any]() T          { var z T; return z }
func mk[T any](n int) []T     { return make([]T, n) }
func ptr[T any](v T) *T       { return &v }
func named() (r [3]int)       { return }
func vari(a ...[3]int) any    { return a }
func pass[T any](v T) any     { return v }
func mkmap[T any]() map[string]T { return map[string]T{} }
func mkchan[T any]() chan T   { return make(chan T, 1) }

func is3(label string, v any) {
	_, a := v.([3]int)
	_, b := v.([4]int)
	fmt.Println("arr", label, a, b)
}

func isS3(label string, v any) {
	_, a := v.([][3]int)
	_, b := v.([][4]int)
	fmt.Println("slice", label, a, b)
}

func isP3(label string, v any) {
	_, a := v.(*[3]int)
	_, b := v.(*[4]int)
	fmt.Println("ptr", label, a, b)
}

func isM3(label string, v any) {
	_, a := v.(map[string][3]int)
	_, b := v.(map[string][4]int)
	fmt.Println("map", label, a, b)
}

func isC3(label string, v any) {
	_, a := v.(chan [3]int)
	_, b := v.(chan [4]int)
	fmt.Println("chan", label, a, b)
}

func sw(v any) string {
	switch x := v.(type) {
	case [3]int:
		return fmt.Sprint("[3]int ", len(x))
	case [4]int:
		return fmt.Sprint("[4]int ", len(x))
	case [][3]int:
		return fmt.Sprint("[][3]int ", len(x))
	case [][4]int:
		return fmt.Sprint("[][4]int ", len(x))
	case *[3]int:
		return fmt.Sprint("*[3]int ", x == nil)
	case *[4]int:
		return fmt.Sprint("*[4]int ", x == nil)
	case map[string][3]int:
		return fmt.Sprint("map3 ", len(x))
	case map[string][4]int:
		return fmt.Sprint("map4 ", len(x))
	case chan [3]int:
		return fmt.Sprint("chan3 ", cap(x))
	case chan [4]int:
		return fmt.Sprint("chan4 ", cap(x))
	}
	return "none"
}

func arrays() {
	var z [3]int
	is3("var", z)
	is3("field", S{}.a)
	var s S
	is3("field2", s.a)
	var nm map[string][3]int
	is3("nilmap", nm["x"])
	is3("emptymap", map[string][3]int{}["x"])
	v, ok := nm["x"]
	is3("commaok", v)
	fmt.Println(ok)
	is3("zero", zero[[3]int]())
	is3("new", *new([3]int))
	is3("made", make([][3]int, 2)[1])
	is3("mk", mk[[3]int](2)[0])
	ch := make(chan [3]int)
	close(ch)
	is3("closed", <-ch)
	r, more := <-ch
	is3("closed2", r)
	fmt.Println(more)
	sl := []int{1, 2, 3, 4}
	is3("conv", [3]int(sl))
	is3("convptr", *(*[3]int)(sl))
	is3("lib.Arr", lib.Arr())
	is3("lib.Zero", lib.Zero())
	is3("lib.V", lib.V)
	is3("lib.Any", lib.Any())
	is3("lib.Holder", lib.Holder{}.A)
	is3("lib.Zero3", lib.Zero3[[3]int]())
	a, b := lib.Is3(z)
	fmt.Println("lib.Is3", a, b)
	a, b = lib.Is3(lib.Zero())
	fmt.Println("lib.Is3 zero", a, b)
	for i, e := range [2][3]int{} {
		is3(fmt.Sprint("range", i), e)
	}
	var aa [2][3]int
	is3("index", aa[1])
	is3("named", named())
	c := z
	is3("copy", c)
	is3("pkg", pkgArr)
	is3("G", G[[3]int]{}.v)
	is3("alias", alias{})
	is3("pass", pass(z))
	is3("pass zero", pass(zero[[3]int]()))
	is3("literal", [...]int{1, 2, 3})
	var e any = z
	is3("any", e)
	m := map[string]any{"k": z}
	is3("anymap", m["k"])
	is3("anyslice", []any{z}[0])
	is3("anyfield", S{e: z}.e)
	ach := make(chan any, 1)
	ach <- z
	is3("anychan", <-ach)
	sum := sha256.Sum256([]byte("x"))
	var sv any = sum
	_, s32 := sv.([32]byte)
	_, s31 := sv.([31]byte)
	_, s64 := sv.([64]byte)
	fmt.Println("sum", s32, s31, s64)
	var z0 [0]int
	var zv any = z0
	_, a0 := zv.([0]int)
	_, a1 := zv.([1]int)
	fmt.Println("zero-len", a0, a1)
	var st any = [3]S{}
	_, a0 = st.([3]S)
	_, a1 = st.([4]S)
	fmt.Println("[3]S", a0, a1)
	var str any = [3]string{}
	_, a0 = str.([3]string)
	_, a1 = str.([2]string)
	fmt.Println("[3]string", a0, a1)
	var q any = quad{}
	_, a0 = q.(quad)
	_, a1 = q.([4]int)
	fmt.Println("quad", a0, a1)
	var zq quad
	q = zq
	_, a0 = q.(quad)
	fmt.Println("zero quad", a0)
	var nest any = [2][3]int{}
	_, a0 = nest.([2][3]int)
	_, a1 = nest.([2][4]int)
	_, a2 := nest.([3][3]int)
	fmt.Println("nest zero", a0, a1, a2)
	var znest [2][3]int
	nest = znest
	_, a0 = nest.([2][3]int)
	_, a1 = nest.([2][4]int)
	fmt.Println("nest var", a0, a1)
	nest = S{}.a
	_, a0 = nest.([3]int)
	fmt.Println("iface field", a0)
}

func containers() {
	var arr5 [5][3]int
	base := [][3]int{{1}, {2}}
	isS3("lit", base)
	isS3("empty", [][3]int{})
	isS3("nil", [][3]int(nil))
	isS3("make0", make([][3]int, 0))
	isS3("make2", make([][3]int, 2))
	isS3("makecap", make([][3]int, 0, 4))
	isS3("append nil", append([][3]int(nil), [3]int{}))
	isS3("append", append(base, [3]int{}))
	isS3("append spread", append(base, base...))
	isS3("arr[:]", arr5[:])
	isS3("arr[1:1]", arr5[1:1])
	isS3("s[:0]", base[:0])
	isS3("s[1:]", base[1:])
	isS3("clone", slices.Clone(base))
	isS3("clone empty", slices.Clone([][3]int{}))
	isS3("grow", slices.Grow(base, 3))
	isS3("insert", slices.Insert(base, 0, [3]int{}))
	isS3("mk2", mk[[3]int](2))
	isS3("mk0", mk[[3]int](0))
	isS3("lib.Slice", lib.Slice())
	isS3("lib.Empty", lib.Empty())
	isS3("lib.Made0", lib.Made(0))
	isS3("lib.Made2", lib.Made(2))
	isS3("lib.Nil", lib.Nil())
	isS3("lib.VS", lib.VS)
	isS3("lib.AnySlice", lib.AnySlice())
	isS3("lib.Holder", lib.Holder{}.S)
	isS3("field", S{}.s)
	isS3("pkg", pkgSlice)
	isS3("conv rows", [][3]int(rows{}))
	isS3("conv rows2", [][3]int(rows{{1}}))
	isS3("vari0", vari())
	isS3("vari1", vari([3]int{}))
	isS3("pass", pass([][3]int{}))
	isS3("zero", zero[[][3]int]())
	var r any = rows{}
	_, a := r.(rows)
	_, b := r.([][3]int)
	fmt.Println("rows", a, b)
	var deep any = [][][3]int{{}}
	_, a = deep.([][][3]int)
	fmt.Println("deep empty inner", a)
	deep = [][][3]int{nil, {{1}}}
	_, a = deep.([][][3]int)
	_, b = deep.([][][4]int)
	fmt.Println("deep nil first", a, b)
	deep = []*[3]int{nil}
	_, a = deep.([]*[3]int)
	fmt.Println("[]*[3]int nil elem", a)
	deep = []*[3]int{nil, {1}}
	_, a = deep.([]*[3]int)
	_, b = deep.([]*[4]int)
	fmt.Println("[]*[3]int", a, b)

	var z [3]int
	var s S
	sl := []int{1, 2, 3, 4}
	isP3("new", new([3]int))
	isP3("lit", &[3]int{})
	isP3("nil", (*[3]int)(nil))
	isP3("local", &z)
	isP3("field", &s.a)
	isP3("elem", &base[0])
	isP3("arr elem", &arr5[1])
	isP3("conv", (*[3]int)(sl))
	isP3("generic", ptr([3]int{}))
	isP3("generic zero", ptr(zero[[3]int]()))
	isP3("nil field", S{}.p)
	isP3("lib.Ptr", lib.Ptr())
	isP3("lib.NilPtr", lib.NilPtr())
	isP3("lib.AnyPtr", lib.AnyPtr())
	isP3("pkg", &pkgArr)
	isP3("lib.V", &lib.V)
	isP3("zero", zero[*[3]int]())
	pp := new(*[3]int)
	var ppv any = pp
	_, a = ppv.(**[3]int)
	fmt.Println("**[3]int nil inner", a)
	*pp = &z
	_, a = ppv.(**[3]int)
	_, b = ppv.(**[4]int)
	fmt.Println("**[3]int", a, b)

	isM3("lit", map[string][3]int{"a": {1}})
	isM3("empty", map[string][3]int{})
	isM3("nil", map[string][3]int(nil))
	isM3("make", make(map[string][3]int))
	isM3("clone", maps.Clone(map[string][3]int{"a": {}}))
	isM3("clone empty", maps.Clone(map[string][3]int{}))
	isM3("lib.Map", lib.Map())
	isM3("lib.VM", lib.VM)
	isM3("lib.AnyMap", lib.AnyMap())
	isM3("field", S{}.m)
	isM3("pkg", pkgMap)
	isM3("generic", mkmap[[3]int]())
	filled := make(map[string][3]int)
	filled["k"] = [3]int{}
	isM3("filled", filled)
	delete(filled, "k")
	isM3("emptied", filled)
	var mk3 any = map[[3]int]string{}
	_, a = mk3.(map[[3]int]string)
	fmt.Println("key empty", a)
	mk3 = map[[3]int]string{{1}: "a"}
	_, a = mk3.(map[[3]int]string)
	_, b = mk3.(map[[4]int]string)
	fmt.Println("key", a, b)
	mk3 = map[string][][3]int{"a": nil}
	_, a = mk3.(map[string][][3]int)
	fmt.Println("map of nil slices", a)
	mk3 = map[string]*[3]int{"a": nil}
	_, a = mk3.(map[string]*[3]int)
	fmt.Println("map of nil ptrs", a)

	isC3("make", make(chan [3]int))
	isC3("buffered", make(chan [3]int, 2))
	isC3("nil", (chan [3]int)(nil))
	isC3("lib.Chan", lib.Chan())
	isC3("field", S{}.c)
	isC3("generic", mkchan[[3]int]())
	sent := make(chan [3]int, 1)
	sent <- [3]int{}
	isC3("sent", sent)
	var ro <-chan [3]int = sent
	var rov any = ro
	_, a = rov.(<-chan [3]int)
	_, b = rov.(chan [3]int)
	fmt.Println("recv-only", a, b)
}

func main() {
	arrays()
	containers()
	var z [3]int
	var s S
	for _, v := range []any{z, S{}.a, zero[[3]int](), [4]int{}, quad{}, [][3]int{}, [][3]int(nil), make([][3]int, 2), [][4]int{{}},
		new([3]int), (*[3]int)(nil), &s.a, new([4]int), map[string][3]int{}, map[string][4]int{"a": {}}, make(chan [3]int, 2),
		lib.Arr(), lib.Zero(), lib.Empty(), lib.Ptr(), lib.Map(), lib.Chan(), lib.V, lib.VS, rows{}} {
		fmt.Println(sw(v))
	}
}
