// Arrays that are fields of a struct, used as programs use them: hashes, a grid with methods, arrays of structs, one inside an
// unnamed struct, generic structs, and the library functions that take or fill them. The struct is converted through
// unsafe.Pointer, so its arrays lie inside it.
package main

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"hash/maphash"
	"io"
	"maps"
	"math/bits"
	"reflect"
	"slices"
	"strings"
	"sync"
	"unsafe"
)

type Hash [32]byte
type Row [5]float32
type Grid [3]Row
type Kind uint8
type Pt struct{ X, Y int16 }

func (p *Pt) Add(d int16)            { p.X += d; p.Y -= d }
func (p Pt) Sum() int                { return int(p.X) + int(p.Y) }
func (g *Grid) At(i, j int) *float32 { return &g[i][j] }
func (g Grid) T() (r Grid) {
	for i := range g {
		r[(i+1)%3] = g[i]
	}
	return
}
func (h Hash) Short() string { return base64.StdEncoding.EncodeToString(h[:3]) }

type S struct {
	N  int16
	K  Kind
	H  Hash
	G  Grid
	Ks [7]Kind
	P  [3]Pt
	B  [3]bool
	C  [2]complex128
	O  [1]Pt
	I  [2]int
	T  struct {
		A [2]Pt
		B uint8
	}
}

func (s *S) Fill() {
	for i := range s.H {
		s.H[i] = byte(i)
	}
}
func (s S) Copy() S      { s.H[0] = 200; return s }
func (s *S) Rows() []Row { return []Row{s.G[0], s.G[1], s.G[2]} }

func fresh() *S {
	s := &S{K: 3, G: Grid{{1, 2, 3, 4, 5}, 2: {9}}, Ks: [...]Kind{1, 2, 3, 4, 5, 6, 7}, P: [3]Pt{{1, 2}, {3, 4}, {5, 6}}, B: [3]bool{true, false, true}, C: [2]complex128{1 + 2i, 3}, I: [2]int{5, 6}}
	s.Fill()
	s.T.A[1].Y = 4
	return s
}

type S2 S
type Gen[T any] struct {
	V [3]T
	N int8
}

func (g *Gen[T]) Ptr(i int) *T { return &g.V[i] }

type Outer struct {
	*S
	L [2]S
}

var g S
var order int
var sink any

func try(n string, f func(x *S) any) {
	order++
	x := fresh()
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(order, n, "panic:", strings.ReplaceAll(fmt.Sprint(e), "\n", " "), "|", *x)
		}
	}()
	r := f(x)
	fmt.Println(order, n, r, "|", *x)
}

func two() (Hash, Row) { return Hash{1, 2}, Row{8, 8} }

func main() {
	fmt.Println(*(*int16)(unsafe.Pointer(&g)), unsafe.Sizeof(g), unsafe.Offsetof(g.P), unsafe.Offsetof(g.T), unsafe.Alignof(g))
	var g1 Gen[uint16]
	fmt.Println(*(*uint16)(unsafe.Pointer(&g1)), unsafe.Sizeof(g1))
	try("sha256", func(x *S) any { x.H = sha256.Sum256([]byte("a")); return x.H == sha256.Sum256([]byte("a")) })
	try("sha256 of it", func(x *S) any { s := sha256.Sum256(x.H[:]); copy(x.H[4:], s[:4]); return s[:4] })
	try("hmac", func(x *S) any {
		m := hmac.New(sha256.New, x.H[:])
		m.Write(x.H[8:16])
		r := m.Sum(x.H[:0])
		return fmt.Sprint(len(r), hmac.Equal(r, x.H[:]))
	})
	try("subtle", func(x *S) any {
		return fmt.Sprint(subtle.ConstantTimeCompare(x.H[:], x.H[:]), subtle.XORBytes(x.H[:4], x.H[4:], x.H[8:12]))
	})
	try("base64", func(x *S) any {
		n, err := base64.StdEncoding.Decode(x.H[:], []byte("AQIDBAUG"))
		return fmt.Sprint(n, err, x.H.Short())
	})
	try("read full", func(x *S) any {
		n, err := io.ReadFull(strings.NewReader("0123456789"), x.H[3:7])
		return fmt.Sprint(n, err)
	})
	try("read full pointer", func(x *S) any {
		b := &x.H
		n, err := io.ReadFull(strings.NewReader("0123456789"), b[:2])
		return fmt.Sprint(n, err)
	})
	try("two results", func(x *S) any { x.H, x.G[1] = two(); return nil })
	try("two results by index", func(x *S) any { i := 2; _, x.G[i] = two(); return nil })
	try("grid value method", func(x *S) any { x.G = x.G.T(); return x.G.T().T() == x.G })
	try("grid rows", func(x *S) any { r := x.Rows(); r[1][1] = 4; r[0], r[2] = r[2], r[0]; return len(r) })
	try("grid row pointer", func(x *S) any { p := &x.G[2]; p[4] = 1; q := *p; q[0] = 0; return q })
	try("grid range rows", func(x *S) any {
		t := float32(0)
		for _, r := range x.G {
			for _, v := range r {
				t += v
			}
		}
		return t
	})
	try("grid compare", func(x *S) any { return fmt.Sprint(x.G == Grid{}, x.G[1] == Row{}, x.G[0] == x.G[2]) })
	try("elements of a method", func(x *S) any {
		x.P[1].Add(3)
		for i := range x.P {
			x.P[i].Add(int16(i))
		}
		return x.P[2].Sum()
	})
	try("range copy of element", func(x *S) any {
		t := 0
		for _, p := range x.P {
			p.Add(5)
			t += p.Sum()
		}
		return t
	})
	try("range pointers of elements", func(x *S) any {
		var ps []*Pt
		for i := range x.P {
			ps = append(ps, &x.P[i])
		}
		ps[1].X = 50
		return ps[1] == &x.P[1]
	})
	try("closures over range", func(x *S) any {
		var f []func()
		for _, p := range x.P {
			f = append(f, func() { x.P[0].X += p.X })
		}
		for _, h := range f {
			h()
		}
		return nil
	})
	try("element field assign", func(x *S) any { x.P[2].X, x.P[2].Y = x.P[2].Y, x.P[2].X; x.P[0].X++; x.P[0].Y *= 3; return nil })
	try("method value of element", func(x *S) any { a, s := x.P[1].Add, x.P[1].Sum; x.P[1].X = 10; a(1); return s() })
	try("index by kind", func(x *S) any { return fmt.Sprint(x.Ks[x.K], x.Ks[Kind(1)], x.Ks[len(x.Ks)-1]) })
	try("ks slices", func(x *S) any {
		i, ok := slices.BinarySearch(x.Ks[:], 4)
		return fmt.Sprint(i, ok, slices.Contains(x.Ks[2:], 1), slices.Compact(x.Ks[:]))
	})
	try("bools", func(x *S) any {
		x.B[1] = !x.B[0] || x.B[2]
		n := 0
		for _, b := range x.B {
			if b {
				n++
			}
		}
		return n
	})
	try("complex", func(x *S) any { x.C[0] *= x.C[0]; return real(x.C[0]) + imag(x.C[0]) })
	try("one", func(x *S) any {
		x.O[0].X = 4
		o := x.O
		o[0].Y = 1
		p := &x.O[0]
		p.Y = 9
		return o
	})
	try("ints", func(x *S) any {
		x.I[0], x.I[1] = x.I[1], x.I[0]
		return fmt.Sprint(bits.Len(uint(x.I[0])), max(x.I[0], x.I[1]), min(x.I[0], 1))
	})
	try("anonymous struct", func(x *S) any {
		x.T.A[0] = Pt{1, 1}
		t := x.T
		t.A[1].X = 3
		x.T.B = 8
		u := &x.T
		u.A[1].Y = 2
		return t
	})
	try("method on S", func(x *S) any { y := x.Copy(); x.H[1] = 100; return fmt.Sprint(y.H[:2], y == *x) })
	try("defined struct", func(x *S) any { y := S2(*x); y.H[0] = 1; z := (*S2)(x); z.H[2] = 77; return y.H[:3] })
	try("embedded pointer", func(x *S) any {
		o := Outer{S: x}
		o.H[1] = 9
		o.L[1] = *x
		o.L[1].P[0].X = 44
		o.S.G[0][0] = 6
		q := o
		q.L[0].H[0] = 5
		return fmt.Sprint(o.L[1].P, o.L[0].H[0], q.H[1])
	})
	try("generic struct", func(x *S) any {
		var v Gen[uint16]
		*v.Ptr(1) = 5
		w := v
		w.V[1]++
		var s Gen[Pt]
		s.Ptr(2).X = 1
		return fmt.Sprint(v, w, s, v == w)
	})
	try("slice of S", func(x *S) any {
		l := []S{*x}
		l = slices.Insert(l, 0, *x)
		l[0].H[0] = 11
		p := &l[1]
		p.H[0] = 12
		l2 := slices.Clone(l)
		l2[0].H[0] = 13
		return fmt.Sprint(l[0].H[0], l[1].H[0], l2[0].H[0])
	})
	try("map of S", func(x *S) any {
		m := map[string]S{"a": *x}
		y := m["a"]
		y.H[0] = 9
		m["b"] = y
		n := maps.Clone(m)
		return fmt.Sprint(m["a"].H[0], n["b"].H[0], m["a"].P[1].X, len(m["zz"].H))
	})
	try("map of hash", func(x *S) any {
		m := map[Hash][]int{}
		m[x.H] = append(m[x.H], 1)
		m[x.H] = append(m[x.H], 2)
		x.H[0]++
		_, ok := m[x.H]
		return fmt.Sprint(ok, len(m))
	})
	try("map of pointers", func(x *S) any {
		m := map[*Pt]int{&x.P[1]: 1}
		m[&x.P[1]]++
		m[&x.P[2]]++
		return fmt.Sprint(len(m), m[&x.P[1]])
	})
	try("maphash", func(x *S) any {
		s := maphash.MakeSeed()
		return maphash.Comparable(s, *x) == maphash.Comparable(s, *fresh()) && maphash.Bytes(s, x.H[:]) == maphash.Bytes(s, fresh().H[:])
	})
	try("waitgroup", func(x *S) any {
		var w sync.WaitGroup
		for i := range x.H {
			w.Add(1)
			go func() { defer w.Done(); x.H[i] = byte(31 - i) }()
		}
		w.Wait()
		return x.H[31]
	})
	try("pool", func(x *S) any {
		p := sync.Pool{New: func() any { return new(S) }}
		y := p.Get().(*S)
		y.H = x.H
		y.H[0] = 1
		p.Put(y)
		return y.H[:2]
	})
	try("iterators", func(x *S) any {
		var o []int
		for i, k := range slices.Backward(x.Ks[:]) {
			o = append(o, i*int(k))
		}
		for c := range slices.Chunk(x.H[:9], 4) {
			o = append(o, len(c))
		}
		return o
	})
	try("goto", func(x *S) any {
		i := 0
	again:
		x.Ks[i]++
		if i++; i < len(x.Ks) {
			goto again
		}
		return i
	})
	try("three index", func(x *S) any {
		s := x.H[2:4:5]
		s = append(s, 99)
		s = append(s, 98)
		s[0] = 97
		return fmt.Sprint(len(s), x.H[2], x.H[4], x.H[5])
	})
	try("overlapping copy", func(x *S) any { return copy(x.H[3:], x.H[:10]) })
	try("array of a slice", func(x *S) any { x.H = Hash(slices.Repeat([]byte{7}, 32)); x.G[1] = Row(x.G[0][:]); return nil })
	try("short slice to array", func(x *S) any { return Hash(x.H[:31]) })
	try("negative", func(x *S) any { i := -1; x.H[i] = 1; return nil })
	try("nested out of range", func(x *S) any { i := 5; return x.G[1][i] })
	try("slice from the end", func(x *S) any { i := 33; return x.H[i:] })
	try("slice wrong order", func(x *S) any { i := 3; return x.H[i:2] })
	try("bytes of it", func(x *S) any {
		b := unsafe.Slice((*byte)(unsafe.Pointer(x)), unsafe.Sizeof(*x))
		b[1] = 250
		b[33] = 1
		return bytes.Count(b, []byte{0}) > 0
	})
	try("cast of the row", func(x *S) any { p := (*[2]uint64)(unsafe.Pointer(&x.C[0])); return p[1] })
	try("cast of the element", func(x *S) any { p := (*uint32)(unsafe.Pointer(&x.P[1])); *p += 1 << 16; return *p })
	try("cast to bytes", func(x *S) any { p := (*[20]byte)(unsafe.Pointer(&x.G[2])); p[4] = 1; return p[3] })
	try("offsetof", func(x *S) any {
		p := (*Pt)(unsafe.Add(unsafe.Pointer(x), unsafe.Offsetof(x.P)+unsafe.Sizeof(x.P[0])))
		p.X = 60
		return p == &x.P[1]
	})
	try("reflect walk", func(x *S) any {
		v := reflect.ValueOf(x).Elem()
		n := 0
		for i := range v.NumField() {
			if f := v.Field(i); f.Kind() == reflect.Array {
				n += f.Len() * int(f.Type().Elem().Size())
			}
		}
		return n
	})
	try("reflect elements", func(x *S) any {
		v := reflect.ValueOf(x).Elem().FieldByName("P")
		for i := range v.Len() {
			v.Index(i).Addr().Interface().(*Pt).X = int16(i)
		}
		return v.Index(1).Addr().Interface() == any(&x.P[1])
	})
	try("reflect set inner", func(x *S) any {
		reflect.ValueOf(x).Elem().FieldByName("G").Index(1).Set(reflect.ValueOf(Row{4, 4}))
		return nil
	})
	try("reflect named", func(x *S) any {
		return fmt.Sprint(reflect.TypeOf(*x).Field(2).Type, reflect.ValueOf(x).Elem().Field(2).Type().Elem(), reflect.TypeOf(&x.G[1]), reflect.TypeOf(x.T.A))
	})
	try("reflect bytes", func(x *S) any { b := reflect.ValueOf(x).Elem().Field(2).Bytes(); b[0] = 40; return len(b) })
	try("reflect convert", func(x *S) any {
		return reflect.ValueOf(x.H).Convert(reflect.TypeFor[[32]byte]()).Interface().([32]byte)[1]
	})
	try("reflect zero", func(x *S) any {
		return fmt.Sprint(reflect.ValueOf(x).Elem().Field(10).IsZero(), reflect.ValueOf(x).Elem().Field(9).IsZero(), reflect.Zero(reflect.TypeOf(x.H)).Interface() == any(Hash{}))
	})
	try("verbs", func(x *S) any {
		return fmt.Sprintf("%x %X %s %q %v %#v %+v", x.H, x.H[:2], x.H[30:], x.H[1:3], x.G[0], x.P[1:], x.T)
	})
	try("sink", func(x *S) any { sink = &x.H; sink.(*Hash)[4] = 0; sink = x.H; x.H[5] = 0; return sink.(Hash)[5] })
	try("func field", func(x *S) any {
		f := func(h *Hash, r Row) Row { h[0]++; r[0] = h2(h); return r }
		return f(&x.H, x.G[0])
	})
	try("defer order", func(x *S) any {
		defer func(h Hash) { x.H[1] = h[0] + 1 }(x.H)
		defer x.P[0].Add(2)
		x.H[0] = 70
		return x.P[0]
	})
	try("literal with it", func(x *S) any {
		y := S{H: x.H, P: [3]Pt{2: x.P[1]}, G: Grid{x.G[2], x.G[0]}}
		y.H[0] = 1
		return fmt.Sprint(y.P, y.G, y.H[0])
	})
	try("literal of slices", func(x *S) any {
		y := []Hash{x.H, 2: {1}}
		z := [...]Row{x.G[0], {2}}
		m := map[Kind]Hash{x.K: x.H}
		x.H[0] = 9
		return fmt.Sprint(y[0][:2], z, m[3][0])
	})
}

func h2(h *Hash) float32 { return float32(h[0]) }
