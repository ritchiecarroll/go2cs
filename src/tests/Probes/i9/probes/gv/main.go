package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"slices"
	"sort"
	"strings"
	"unsafe"
)

func try(name string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			s := fmt.Sprint(r)
			if len(s) > 110 {
				s = s[:110]
			}
			fmt.Println(name + ": panic: " + s)
		}
	}()
	fmt.Println(name + ": " + f())
}

type P struct{ X, Y int32 }
type Q struct{ A, B int32 }
type Sp struct{ Lo, Hi uint16 }
type W struct{ v uint32 }
type Named struct{ S string }
type A4 [4]byte
type A4i [4]int32
type Str2 [2]string
type Kind uint8
type H struct {
	p   *int
	k   uint32
	arr [4]uint32
	s   [2]string
}
type R1 struct {
	p *int
	n int
}
type R2 struct {
	q *int
	m int
}

func up[T, B any](p *T) *B { return (*B)(unsafe.Pointer(p)) }

func pairs() {
	try("byte/int8 slice", func() string {
		s := []byte{1, 2, 3, 4}
		v := unsafe.Slice((*int8)(unsafe.Pointer(&s[1])), 3)
		v[0] = -1
		s[3] = 200
		return fmt.Sprint(s, v, len(v), cap(v))
	})
	try("array &a[0] int8", func() string { a := [4]byte{1, 2, 3, 4}; v := unsafe.Slice((*int8)(unsafe.Pointer(&a[0])), 4); v[0] = -1; return fmt.Sprint(a, v) })
	try("array &a int8", func() string { a := [4]byte{1, 2, 3, 4}; v := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 4); v[0] = -1; return fmt.Sprint(a, v) })
	try("array &a byte", func() string { a := [4]byte{1, 2, 3, 4}; v := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4); v[0] = 9; return fmt.Sprint(a, v) })
	try("defined &a byte", func() string { a := A4{1, 2, 3, 4}; v := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4); v[0] = 9; return fmt.Sprint(a, v) })
	try("defined &a int8", func() string { a := A4{1, 2, 3, 4}; v := unsafe.Slice((*int8)(unsafe.Pointer(&a)), 4); v[0] = 9; return fmt.Sprint(a, v) })
	try("defined &a[1] int8", func() string { a := A4{1, 2, 3, 4}; v := unsafe.Slice((*int8)(unsafe.Pointer(&a[1])), 3); v[0] = 9; return fmt.Sprint(a, v) })
	try("defined &a Kind", func() string { a := A4{1, 2, 3, 4}; v := unsafe.Slice((*Kind)(unsafe.Pointer(&a)), 4); v[0] = 9; return fmt.Sprint(a, v) })
	try("defined zero", func() string { var a A4; v := unsafe.Slice((*byte)(unsafe.Pointer(&a)), 4); v[2] = 9; return fmt.Sprint(a) })
	try("defined zero &a[0]", func() string { var a A4; v := unsafe.Slice((*int8)(unsafe.Pointer(&a[0])), 4); v[2] = 9; return fmt.Sprint(a) })
	try("strings &a[0] Named", func() string { a := [2]string{"a", "b"}; v := unsafe.Slice((*Named)(unsafe.Pointer(&a[0])), 2); v[1].S = "z"; return fmt.Sprint(a) })
	try("strings &a Named", func() string { a := [2]string{"a", "b"}; v := unsafe.Slice((*Named)(unsafe.Pointer(&a)), 2); v[1].S = "z"; return fmt.Sprint(a) })
	try("strings &a string", func() string { a := [2]string{"a", "b"}; v := unsafe.Slice((*string)(unsafe.Pointer(&a)), 2); v[1] = "z"; return fmt.Sprint(a) })
	try("defined strings &a string", func() string { a := Str2{"a", "b"}; v := unsafe.Slice((*string)(unsafe.Pointer(&a)), 2); v[1] = "z"; return fmt.Sprint(a) })
	try("Named array &a string", func() string { a := [2]Named{{"a"}, {"b"}}; v := unsafe.Slice((*string)(unsafe.Pointer(&a)), 2); v[1] = "z"; return fmt.Sprint(a) })
	try("Named array &a[0] string", func() string { a := [2]Named{{"a"}, {"b"}}; v := unsafe.Slice((*string)(unsafe.Pointer(&a[0])), 2); v[1] = "z"; return fmt.Sprint(a) })
	try("Named array &a[0].S string", func() string { a := [2]Named{{"a"}, {"b"}}; v := unsafe.Slice(&a[0].S, 2); v[1] = "z"; return fmt.Sprint(a) })
	try("P as Q &s[0]", func() string { s := []P{{1, 2}, {3, 4}}; v := unsafe.Slice((*Q)(unsafe.Pointer(&s[0])), 2); v[1].B = 9; return fmt.Sprint(s) })
	try("P array &a as Q", func() string { s := [2]P{{1, 2}, {3, 4}}; v := unsafe.Slice((*Q)(unsafe.Pointer(&s)), 2); v[1].B = 9; return fmt.Sprint(s) })
	try("P as int32", func() string { s := []P{{1, 2}, {3, 4}}; v := unsafe.Slice((*int32)(unsafe.Pointer(&s[0])), 4); v[3] = 9; s[0].Y = 7; return fmt.Sprint(s, v) })
	try("P field as uint32", func() string { s := []P{{1, 2}, {3, 4}}; v := unsafe.Slice((*uint32)(unsafe.Pointer(&s[0].Y)), 3); v[1] = 9; return fmt.Sprint(s, v) })
	try("P field own type", func() string { s := []P{{1, 2}, {3, 4}}; v := unsafe.Slice(&s[0].Y, 3); v[1] = 9; return fmt.Sprint(s, v) })
	try("P as uint64", func() string { s := []P{{1, 2}, {3, 4}}; v := unsafe.Slice((*uint64)(unsafe.Pointer(&s[0])), 2); v[1] = 1 << 32; return fmt.Sprint(s) })
	try("uint64 as P", func() string { s := []uint64{1, 2}; v := unsafe.Slice((*P)(unsafe.Pointer(&s[0])), 2); v[1].Y = 1; return fmt.Sprint(s) })
	try("W as uint32", func() string { s := []W{{1}, {2}}; v := unsafe.Slice((*uint32)(unsafe.Pointer(&s[0])), 2); v[1] = 5; return fmt.Sprint(s) })
	try("uint32 as Sp", func() string { s := []uint32{1, 2}; v := unsafe.Slice((*Sp)(unsafe.Pointer(&s[0])), 2); v[1].Hi = 1; return fmt.Sprint(s) })
	try("float bits", func() string { s := []float64{1, 2}; v := unsafe.Slice((*uint64)(unsafe.Pointer(&s[0])), 2); v[1] |= 1 << 63; return fmt.Sprint(s) })
	try("float bits &a", func() string { s := [2]float64{1, 2}; v := unsafe.Slice((*uint64)(unsafe.Pointer(&s)), 2); v[1] |= 1 << 63; return fmt.Sprint(s) })
	try("float var bits", func() string { f := 1.0; v := unsafe.Slice((*uint64)(unsafe.Pointer(&f)), 1); v[0] |= 1 << 63; return fmt.Sprint(f) })
	try("bool as byte", func() string { s := []bool{true, false}; v := unsafe.Slice((*byte)(unsafe.Pointer(&s[0])), 2); v[1] = 1; return fmt.Sprint(s) })
	try("refs R1 as R2", func() string { n := 1; s := []R1{{&n, 1}, {nil, 2}}; v := unsafe.Slice((*R2)(unsafe.Pointer(&s[0])), 2); v[1].m = 9; v[1].q = &n; return fmt.Sprint(s[1].n, *s[1].p) })
	try("refs array &a R2", func() string { n := 1; s := [2]R1{{&n, 1}, {nil, 2}}; v := unsafe.Slice((*R2)(unsafe.Pointer(&s)), 2); v[1].m = 9; return fmt.Sprint(s[1].n) })
	try("refs array &a[0] R2", func() string { n := 1; s := [2]R1{{&n, 1}, {nil, 2}}; v := unsafe.Slice((*R2)(unsafe.Pointer(&s[0])), 2); v[1].m = 9; return fmt.Sprint(s[1].n) })
	try("H.arr as int32", func() string { h := &H{}; v := unsafe.Slice((*int32)(unsafe.Pointer(&h.arr)), 4); v[3] = 5; return fmt.Sprint(h.arr) })
	try("H.arr[0] as int32", func() string { h := &H{}; v := unsafe.Slice((*int32)(unsafe.Pointer(&h.arr[0])), 4); v[3] = 5; return fmt.Sprint(h.arr) })
	try("H.arr as bytes", func() string { h := &H{}; v := unsafe.Slice((*byte)(unsafe.Pointer(&h.arr)), 16); v[15] = 1; return fmt.Sprint(h.arr) })
	try("H.s as Named", func() string { h := &H{}; v := unsafe.Slice((*Named)(unsafe.Pointer(&h.s[0])), 2); v[1].S = "q"; return fmt.Sprint(h.s[1]) })
	try("var as bytes", func() string { k := uint64(1); v := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8); v[1] = 1; k++; return fmt.Sprint(k, v) })
	try("struct as bytes", func() string { p := P{1, 2}; v := unsafe.Slice((*byte)(unsafe.Pointer(&p)), 8); v[5] = 1; return fmt.Sprint(p, v) })
	try("4 bytes as uint32", func() string { b := make([]byte, 16); v := unsafe.Slice((*uint32)(unsafe.Pointer(&b[8])), 2); v[1] = 0x01020304; b[8] = 7; return fmt.Sprint(b, v) })
	try("rows", func() string { m := [3][2]int32{{1, 2}, {3, 4}, {5, 6}}; v := unsafe.Slice(&m[1][0], 2); v[1] = 9; w := unsafe.Slice((*uint32)(unsafe.Pointer(&m[2][0])), 2); w[0] = 8; return fmt.Sprint(m) })
	try("slice to array ptr", func() string { b := []byte("abcdef"); v := unsafe.Slice((*uint16)(unsafe.Pointer((*[2]byte)(b[2:]))), 2); v[1] = 0x3030; w := unsafe.Slice((*int8)(unsafe.Pointer((*[2]byte)(b[2:]))), 4); w[0] = 'Z'; return string(b) })
}

func windows() {
	try("window of window", func() string {
		s := []byte{0, 1, 2, 3, 4, 5, 6, 7}
		v := unsafe.Slice((*int8)(unsafe.Pointer(&s[2])), 5)
		w := unsafe.Slice((*byte)(unsafe.Pointer(&v[1])), 3)
		x := unsafe.Slice((*Kind)(unsafe.Pointer(&w[2])), 1)
		x[0], w[0], v[4] = 50, 30, 60
		return fmt.Sprint(s, v, w, x)
	})
	try("window of byte view", func() string {
		k := uint64(0x0807060504030201)
		b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 8)
		c := unsafe.Slice((*int8)(unsafe.Pointer(&b[2])), 4)
		d := unsafe.Slice((*uint16)(unsafe.Pointer(&c[2])), 2)
		d[1] = 0xffff
		c[0] = -2
		return fmt.Sprintf("%x %v %x", k, c, d)
	})
	try("wide then narrow", func() string {
		b := make([]byte, 16)
		w := unsafe.Slice((*uint32)(unsafe.Pointer(&b[4])), 3)
		n := unsafe.Slice((*int32)(unsafe.Pointer(&w[1])), 2)
		m := unsafe.Slice((*byte)(unsafe.Pointer(&n[1])), 4)
		n[0], m[3] = -1, 7
		return fmt.Sprint(b, w)
	})
	try("reslice to the end", func() string {
		s := []byte{0, 1, 2, 3, 4, 5}
		sub := s[1:3]
		v := unsafe.Slice((*int8)(unsafe.Pointer(&sub[0])), 5)
		v[4] = 9
		return fmt.Sprint(s, len(v), cap(v))
	})
	try("last element", func() string {
		s := []byte{0, 1, 2, 3}
		a := unsafe.Slice((*int8)(unsafe.Pointer(&s[3])), 1)
		b := unsafe.Slice(&s[3], 1)
		c := unsafe.Slice((*uint16)(unsafe.Pointer(&s[2])), 1)
		c[0] = 0x0909
		a[0]++
		return fmt.Sprint(s, a, b, c)
	})
	try("empty at the end", func() string {
		s := []byte{0, 1, 2, 3}
		e := s[4:]
		v := unsafe.Slice((*int8)(unsafe.Pointer(unsafe.SliceData(e))), 0)
		w := unsafe.Slice((*uint32)(unsafe.Pointer(&s[0])), 0)
		return fmt.Sprint(len(v), v == nil, len(w), w == nil)
	})
	try("identity", func() string {
		s := []byte{0, 1, 2, 3}
		v := unsafe.Slice((*int8)(unsafe.Pointer(&s[1])), 3)
		k := uint32(5)
		b := unsafe.Slice((*byte)(unsafe.Pointer(&k)), 4)
		return fmt.Sprint(unsafe.Pointer(&v[0]) == unsafe.Pointer(&s[1]), uintptr(unsafe.Pointer(&v[2]))-uintptr(unsafe.Pointer(&v[0])), unsafe.Pointer(&b[0]) == unsafe.Pointer(&k),
			uintptr(unsafe.Pointer(&b[3]))-uintptr(unsafe.Pointer(&k)), unsafe.Pointer(unsafe.SliceData(b)) == unsafe.Pointer(&k), &b[1] == &unsafe.Slice((*byte)(unsafe.Pointer(&k)), 4)[1])
	})
	try("collected", func() string {
		t := 0
		for i := 0; i < 100; i++ {
			k := new([4]uint32)
			v := unsafe.Slice((*byte)(unsafe.Pointer(k)), 16)
			w := unsafe.Slice((*int8)(unsafe.Pointer(&v[8])), 8)
			k = nil
			if i%10 == 0 {
				runtime.GC()
				_ = make([]byte, 1<<16)
			}
			w[7] = int8(i)
			t += int(v[15])
		}
		return fmt.Sprint(t)
	})
}

func zero() {
	try("bytes as struct{}, copy", func() string { s := []byte{1, 2, 3, 4}; v := unsafe.Slice((*struct{})(unsafe.Pointer(&s[0])), 4); copy(v, make([]struct{}, 4)); return fmt.Sprint(s, len(v)) })
	try("bytes as struct{}, clear", func() string { s := []byte{1, 2, 3, 4}; v := unsafe.Slice((*struct{})(unsafe.Pointer(&s[0])), 4); clear(v); v[2] = struct{}{}; return fmt.Sprint(s) })
	try("bytes as struct{}, append", func() string { s := []byte{1, 2, 3, 4}; v := unsafe.Slice((*struct{})(unsafe.Pointer(&s[0])), 4); _ = append(v[:1], struct{}{}, struct{}{}); return fmt.Sprint(s) })
	try("bytes as struct{}, long", func() string { s := []byte{1, 2}; v := unsafe.Slice((*struct{})(unsafe.Pointer(&s[0])), 9); return fmt.Sprint(len(v), s) })
	try("int32 as struct{}", func() string { s := []int32{1, 2}; v := unsafe.Slice((*struct{})(unsafe.Pointer(&s[0])), 2); clear(v); return fmt.Sprint(len(v), s) })
	try("array &a as struct{}", func() string { s := [2]byte{1, 2}; v := unsafe.Slice((*struct{})(unsafe.Pointer(&s)), 2); clear(v); return fmt.Sprint(len(v), s) })
}

func use() {
	mk := func() (*uint64, []byte) { k := new(uint64); *k = 0x6867666564636261; return k, unsafe.Slice((*byte)(unsafe.Pointer(k)), 8) }
	try("use: string", func() string { _, b := mk(); return string(b) + strings.ToUpper(string(b[2:4])) })
	try("use: append", func() string { k, b := mk(); c := append(b, 'X'); d := append(b[:1], 'Y'); c[0] = '0'; return fmt.Sprintf("%s %s %x", c, d, *k) })
	try("use: copy", func() string { k, b := mk(); d := make([]byte, 8); copy(d, b); copy(b[4:], b[:4]); copy(b, "zz"); return fmt.Sprintf("%s %x", d, *k) })
	try("use: bytes", func() string { _, b := mk(); return fmt.Sprint(bytes.Equal(b, []byte("abcdefgh")), bytes.IndexByte(b, 'd'), bytes.Contains(b, []byte("ef")), len(bytes.Clone(b)), bytes.HasPrefix(b, b[:2])) })
	try("use: binary", func() string { k, b := mk(); binary.BigEndian.PutUint32(b, 1); return fmt.Sprintf("%x %x", *k, binary.LittleEndian.Uint16(b[4:])) })
	try("use: array conv", func() string { _, b := mk(); p := (*[4]byte)(b); p[0] = 'Q'; return fmt.Sprintf("%s %s", b, [2]byte(b)) })
	try("use: slices", func() string { k, b := mk(); slices.Reverse(b); slices.Sort(b[:4]); sort.Slice(b, func(i, j int) bool { return b[i] > b[j] }); return fmt.Sprintf("%s %x %d", b, *k, slices.Index(b, 'c')) })
	try("use: reflect", func() string { k, b := mk(); v := reflect.ValueOf(b); v.Index(0).SetUint(90); return fmt.Sprint(v.Len(), string(v.Bytes()), *k&0xff, reflect.DeepEqual(b, bytes.Clone(b))) })
	try("use: io", func() string {
		_, b := mk()
		f, err := os.CreateTemp("", "gv")
		if err != nil {
			return "no temp"
		}
		defer os.Remove(f.Name())
		defer f.Close()
		n, e1 := f.Write(b)
		clear(b)
		m, e2 := f.ReadAt(b, 0)
		var sb strings.Builder
		sb.Write(b)
		return fmt.Sprint(n, e1, m, e2, sb.String())
	})
	try("use: print", func() string { _, b := mk(); return fmt.Sprintf("%v %x %q %d", b[:2], b, b, len(fmt.Sprint(b))) })
	try("use: range", func() string { _, b := mk(); t := 0; for i, c := range b { t += i * int(c); b[7] = 0 }; return fmt.Sprint(t, max(b[0], b[1])) })
	try("use: structs", func() string { b := make([]byte, 24); v := unsafe.Slice((*P)(unsafe.Pointer(&b[0])), 3); for i := range v { v[i] = P{int32(i), 1} }; p := &v[2]; p.X = 9; m := map[P]int{v[1]: 1}; return fmt.Sprint(v, b[16], m, v[1] == P{1, 1}) })
	try("use: goroutine", func() string { k, b := mk(); c := make(chan []byte, 1); go func() { b[0] = 'g'; c <- b[:3] }(); return fmt.Sprintf("%s %x", <-c, *k&0xff) })
	try("use: StringData", func() string { s := strings.Repeat("ab", 4); b := unsafe.Slice(unsafe.StringData(s), len(s)); return string(b[2:]) + fmt.Sprint(len(b), cap(b)) })
	try("use: String over view", func() string { k, b := mk(); s := unsafe.String(&b[2], 3); r := unsafe.String((*byte)(unsafe.Pointer(k)), 8); return s + " " + r })
}

func main() {
	pairs()
	windows()
	zero()
	use()
	past()
}
