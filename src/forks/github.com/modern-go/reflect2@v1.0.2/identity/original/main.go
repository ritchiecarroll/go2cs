// Identity program for the go2cs fork of github.com/modern-go/reflect2 v1.0.2. identity/check.sh runs it once
// against the original module and once against the fork, under real Go, and requires byte-identical output. It goes
// through reflect2.ConfigUnsafe, the configuration json-iterator uses, and reaches every entry point the fork
// rewrites. Nothing printed depends on an address or on map iteration order.
package main

import (
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"unsafe"

	"github.com/modern-go/reflect2"
)

type inner struct {
	N int
	s string
}

type outer struct {
	inner
	A  string
	P  *int
	M  map[string]int
	L  []int8
	R  [3]uint16
	I  interface{}
	W  io.Writer
	z  bool
}

type sink struct{ written []string }

func (s *sink) Write(p []byte) (int, error) { s.written = append(s.written, string(p)); return len(p), nil }

func line(format string, args ...interface{}) { fmt.Printf(format+"\n", args...) }

func show(v interface{}) string { return fmt.Sprintf("%T %#v", v, v) }

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			line("%s: panic: %v", name, r)
		}
	}()
	f()
}

func typeLine(t reflect2.Type) {
	line("type %s kind=%s likePtr=%v nullable=%v", t.String(), t.Kind(), t.LikePtr(), t.IsNullable())
}

func maps() {
	mt := reflect2.ConfigUnsafe.Type2(reflect.TypeOf(map[string]int{})).(reflect2.MapType)
	typeLine(mt)
	line("map key=%s elem=%s", mt.Key(), mt.Elem())
	m := mt.MakeMap(4).(*map[string]int)
	line("MakeMap -> %s len=%d", show(*m), len(*m))
	for i, k := range []string{"b", "a", "c", "a"} {
		mt.SetIndex(m, &k, &i)
	}
	line("SetIndex -> %s", show(*m))
	for _, k := range []string{"a", "b", "zz"} {
		k := k
		e, ok := mt.TryGetIndex(m, &k)
		line("TryGetIndex %q -> %v ok=%v", k, deref(e), ok)
		line("GetIndex %q -> %v", k, deref(mt.GetIndex(m, &k)))
	}
	var keys []string
	it := mt.Iterate(m)
	for it.HasNext() {
		k, e := it.Next()
		keys = append(keys, fmt.Sprintf("%v=%v", deref(k), deref(e)))
	}
	sort.Strings(keys)
	line("Iterate -> %s", strings.Join(keys, ","))
	um := mt.UnsafeMakeMap(0)
	k, e := "u", 7
	mt.UnsafeSetIndex(um, unsafe.Pointer(&k), unsafe.Pointer(&e))
	line("UnsafeMakeMap+UnsafeSetIndex -> %s", show(*(*map[string]int)(um)))
	line("UnsafeGetIndex u -> %d", *(*int)(mt.UnsafeGetIndex(um, unsafe.Pointer(&k))))
	miss := "nope"
	line("UnsafeGetIndex miss nil=%v", mt.UnsafeGetIndex(um, unsafe.Pointer(&miss)) == nil)
	var nilMap map[string]int
	line("nil map IsNil=%v UnsafeIsNil=%v", mt.IsNil(&nilMap), mt.UnsafeIsNil(unsafe.Pointer(&nilMap)))
	cnt := 0
	for it := mt.UnsafeIterate(unsafe.Pointer(&nilMap)); it.HasNext(); it.Next() {
		cnt++
	}
	line("nil map UnsafeIterate count=%d", cnt)
	try("SetIndex wrong key type", func() { i := 1; mt.SetIndex(m, &i, &i) })
}

func deref(v interface{}) interface{} {
	if v == nil {
		return "<nil>"
	}
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return "<nil ptr>"
		}
		return rv.Elem().Interface()
	}
	return v
}

func slices() {
	st := reflect2.ConfigUnsafe.Type2(reflect.TypeOf([]string{})).(reflect2.SliceType)
	typeLine(st)
	s := st.MakeSlice(2, 3).(*[]string)
	line("MakeSlice -> %s len=%d cap=%d", show(*s), st.LengthOf(s), st.Cap(s))
	a, b := "x", "y"
	st.SetIndex(s, 0, &a)
	st.SetIndex(s, 1, &b)
	line("SetIndex -> %s GetIndex(1)=%v", show(*s), deref(st.GetIndex(s, 1)))
	for i, v := range []string{"p", "q", "r"} {
		v := v
		st.Append(s, &v)
		line("Append %d -> %s len=%d cap>=len %v", i, show(*s), st.LengthOf(s), st.Cap(s) >= st.LengthOf(s))
	}
	st.Grow(s, 9)
	line("Grow 9 -> %s len=%d", show(*s), st.LengthOf(s))
	st.Grow(s, 3)
	line("Grow 3 -> %s len=%d", show(*s), st.LengthOf(s))
	up := st.UnsafeMakeSlice(1, 1)
	c := "c"
	st.UnsafeSetIndex(up, 0, unsafe.Pointer(&c))
	st.UnsafeAppend(up, unsafe.Pointer(&a))
	line("UnsafeMakeSlice+Set+Append -> %s UnsafeLengthOf=%d", show(*(*[]string)(up)), st.UnsafeLengthOf(up))
	line("UnsafeGetIndex(1) -> %s", *(*string)(st.UnsafeGetIndex(up, 1)))
	st.UnsafeGrow(up, 4)
	line("UnsafeGrow 4 -> %s", show(*(*[]string)(up)))
	line("IsNil=%v", st.IsNil(s))
	st.SetNil(s)
	line("SetNil -> %s IsNil=%v", show(*s), st.IsNil(s))
	st.UnsafeSetNil(up)
	line("UnsafeSetNil -> %s UnsafeIsNil=%v", show(*(*[]string)(up)), st.UnsafeIsNil(up))
	bt := reflect2.ConfigUnsafe.Type2(reflect.TypeOf([][2]byte{})).(reflect2.SliceType)
	bs := bt.MakeSlice(0, 0).(*[][2]byte)
	for i := 0; i < 5; i++ {
		e := [2]byte{byte(i), byte(i * 3)}
		bt.Append(bs, &e)
	}
	line("[][2]byte Append x5 -> %v", *bs)
}

func arrays() {
	at := reflect2.ConfigUnsafe.Type2(reflect.TypeOf([4]int32{})).(reflect2.ArrayType)
	typeLine(at)
	arr := [4]int32{}
	for i := 0; i < at.Len(); i++ {
		v := int32(10 * (i + 1))
		at.SetIndex(&arr, i, &v)
	}
	line("SetIndex -> %v GetIndex(2)=%v", arr, deref(at.GetIndex(&arr, 2)))
	v := int32(-1)
	at.UnsafeSetIndex(unsafe.Pointer(&arr), 3, unsafe.Pointer(&v))
	line("UnsafeSetIndex(3) -> %v UnsafeGetIndex(1)=%d", arr, *(*int32)(at.UnsafeGetIndex(unsafe.Pointer(&arr), 1)))
	zt := reflect2.ConfigUnsafe.Type2(reflect.TypeOf([0]int{})).(reflect2.ArrayType)
	var zero [0]int
	p := zt.UnsafeGetIndex(unsafe.Pointer(&zero), 0)
	line("[0]int Len=%d UnsafeGetIndex(0) nil=%v", zt.Len(), p == nil)
	pt := reflect2.ConfigUnsafe.Type2(reflect.TypeOf([1]*int{})).(reflect2.ArrayType)
	typeLine(pt)
}

func structs() {
	t := reflect2.ConfigUnsafe.Type2(reflect.TypeOf(outer{})).(reflect2.StructType)
	typeLine(t)
	line("NumField=%d", t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		line("field %d %s type=%s anon=%v pkg=%q index=%v", i, f.Name(), f.Type(), f.Anonymous(), f.PkgPath(), f.Index())
	}
	x := 5
	o := outer{inner: inner{N: 1, s: "in"}, A: "a", P: &x, M: map[string]int{"k": 1}, L: []int8{1, 2}, R: [3]uint16{7, 8, 9}, I: 3.5, z: true}
	for _, name := range []string{"A", "P", "M", "L", "R", "I", "W", "z", "N"} {
		f := t.FieldByName(name)
		if f == nil {
			line("FieldByName %s -> nil", name)
			continue
		}
		line("Get %s -> %v", name, deref(deref(f.Get(&o))))
	}
	na := "set"
	t.FieldByName("A").Set(&o, &na)
	nr := [3]uint16{1, 1, 1}
	t.FieldByName("R").UnsafeSet(unsafe.Pointer(&o), unsafe.Pointer(&nr))
	sk := &sink{}
	var w io.Writer = sk
	t.FieldByName("W").Set(&o, &w)
	fmt.Fprint(o.W, "via field")
	line("after Set: A=%q R=%v W wrote %v", o.A, o.R, sk.written)
	line("UnsafeGet R[1] -> %d", (*[3]uint16)(t.FieldByName("R").UnsafeGet(unsafe.Pointer(&o)))[1])
	inn := t.FieldByIndex([]int{0, 0})
	line("FieldByIndex {0,0} -> %s Get=%v", inn.Name(), deref(inn.Get(&o)))
	try("Field Set wrong type", func() { i := 1; t.FieldByName("A").Set(&o, &i) })
}

func pointers() {
	pt := reflect2.ConfigUnsafe.Type2(reflect.TypeOf((*int)(nil))).(reflect2.PtrType)
	typeLine(pt)
	line("elem=%s", pt.Elem())
	x := 42
	px := &x
	line("Indirect -> %v", deref(pt.Indirect(&px)))
	line("IsNil=%v", pt.IsNil(&px))
	var nilp *int
	line("nil IsNil=%v UnsafeIsNil=%v", pt.IsNil(&nilp), pt.UnsafeIsNil(unsafe.Pointer(&nilp)))
	// json-iterator's referenceDecoder shape: the address of an unsafe.Pointer variable, read as a *int.
	raw := unsafe.Pointer(px)
	line("UnsafeIndirect(&unsafe.Pointer) -> %v", deref(pt.UnsafeIndirect(unsafe.Pointer(&raw))))
	ct := reflect2.ConfigUnsafe.Type2(reflect.TypeOf(make(chan int)))
	typeLine(ct)
	ch := make(chan int, 1)
	ch <- 9
	got := ct.Indirect(&ch).(chan int)
	line("chan Indirect recv -> %d", <-got)
}

func interfaces() {
	et := reflect2.ConfigUnsafe.Type2(reflect.TypeOf((*interface{})(nil)).Elem())
	typeLine(et)
	var e interface{} = "boxed"
	line("eface Indirect -> %v", et.Indirect(&e))
	var ne interface{}
	line("eface IsNil set=%v nil=%v", et.IsNil(&e), et.IsNil(&ne))
	var nilInEface interface{} = (*int)(nil)
	line("eface holding nil ptr UnsafeIsNil=%v", et.UnsafeIsNil(unsafe.Pointer(&nilInEface)))
	it := reflect2.ConfigUnsafe.Type2(reflect.TypeOf((*io.Writer)(nil)).Elem())
	typeLine(it)
	var w io.Writer = &sink{}
	line("iface Indirect -> %T", it.Indirect(&w))
	var nw io.Writer
	line("iface IsNil set=%v nil=%v", it.IsNil(&w), it.IsNil(&nw))
	var nilSink *sink
	var wn io.Writer = nilSink
	line("iface holding nil ptr IsNil=%v", it.IsNil(&wn))
	for _, v := range []interface{}{7, "s", 2.5, &struct{ X int }{3}, []int{1}, map[int]int{1: 2}} {
		t := reflect2.TypeOf(v)
		nv := t.New()
		line("TypeOf %s New -> %T PackEFace(UnsafeNew) -> %T", t, nv, t.PackEFace(t.UnsafeNew()))
		t.Set(nv, ptrTo(v))
		line("  Set -> %v Indirect -> %v", deref(nv), deref(t.Indirect(nv)))
	}
	line("IsNil(nil)=%v IsNil((*int)(nil))=%v IsNil(1)=%v", reflect2.IsNil(nil), reflect2.IsNil((*int)(nil)), reflect2.IsNil(1))
	one := 1
	for _, v := range []interface{}{map[string]int(nil), map[string]int{}, (chan int)(nil), make(chan int), (func())(nil), func() {},
		unsafe.Pointer(nil), [1]*int{}, [1]*int{&one}, struct{ P *int }{}, struct{ P *int }{&one}, [2]*int{}, []int(nil)} {
		line("IsNil(%T)=%v", v, reflect2.IsNil(v))
	}
	line("PtrOf(unsafe.Pointer(nil)) is nil=%v PtrOf(unsafe.Pointer(&one)) is &one=%v", reflect2.PtrOf(unsafe.Pointer(nil)) == nil,
		reflect2.PtrOf(unsafe.Pointer(&one)) == unsafe.Pointer(&one))
	line("PtrTo(int) -> %s", reflect2.PtrTo(reflect2.TypeOf(1)))
	line("RTypeOf same type equal=%v", reflect2.RTypeOf(1) == reflect2.RTypeOf(2))
	line("RTypeOf different types differ=%v", reflect2.RTypeOf(1) != reflect2.RTypeOf("x"))
}

func ptrTo(v interface{}) interface{} {
	p := reflect.New(reflect.TypeOf(v))
	p.Elem().Set(reflect.ValueOf(v))
	return p.Interface()
}

func types() {
	for _, v := range []interface{}{func() {}, struct{ P *int }{}, struct{ A, B *int }{}, [1]int{}, [2]*int{}, 1, "s", (*string)(nil), map[int]bool{}} {
		typeLine(reflect2.TypeOf(v))
	}
	for _, name := range []string{"main.outer", "main.inner", "reflect.Value", "main.nosuch"} {
		t := reflect2.TypeByName(name)
		if t == nil {
			line("TypeByName %s -> not found", name)
		} else {
			line("TypeByName %s -> %s", name, t)
		}
	}
	it := reflect2.ConfigUnsafe.Type2(reflect.TypeOf((*io.Writer)(nil)).Elem())
	line("*sink Implements io.Writer=%v", reflect2.TypeOf(&sink{}).Implements(it))
	line("int AssignableTo int=%v", reflect2.TypeOf(1).AssignableTo(reflect2.TypeOf(2)))
	try("Indirect wrong type", func() { reflect2.TypeOf(1).Indirect("x") })
	try("ArrayType.SetIndex wrong type", func() {
		at := reflect2.ConfigUnsafe.Type2(reflect.TypeOf([2]int{})).(reflect2.ArrayType)
		arr := [2]int{}
		s := "x"
		at.SetIndex(&arr, 0, &s)
	})
}

func main() {
	maps()
	slices()
	arrays()
	structs()
	pointers()
	interfaces()
	types()
}
