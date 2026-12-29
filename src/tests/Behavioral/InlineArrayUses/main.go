// Every ordinary use of an array that is the field of a struct: ranges, slices, copies, comparisons, methods, maps, channels,
// closures, generic functions, the encoders and reflect. The struct is converted through unsafe.Pointer, so its arrays lie
// inside it, and each use must read and write the struct's own memory. places.go has the uses by pointer.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"reflect"
	"slices"
	"sort"
	"strings"
	"sync/atomic"
	"unsafe"
)

type Sum [8]byte

func (s Sum) String() string               { return hex.EncodeToString(s[:]) }
func (s *Sum) Set(b byte)                  { s[0] = b }
func (s Sum) With(b byte) Sum              { s[1] = b; return s }
func (s *Sum) Write(p []byte) (int, error) { return copy(s[:], p), nil }

type In struct {
	X [3]int32
	Y uint8
}

type S struct {
	N int16
	U [4]uint16
	D Sum
	F [2]In
	Q [2][3]uint8
	W [2]uint64
	In
}

type num interface {
	~uint8 | ~uint16 | ~uint64 | ~int32
}

func fresh() *S {
	return &S{N: 1, U: [4]uint16{4, 3, 2, 1}, D: Sum{9, 8, 7}, F: [2]In{{[3]int32{1, 2, 3}, 4}, {[3]int32{5, 6, 7}, 8}}, Q: [2][3]uint8{{1, 2, 3}, {4, 5, 6}}, W: [2]uint64{10, 20}, In: In{[3]int32{7, 8, 9}, 1}}
}

func sum[T num](a []T) (t T) {
	for _, v := range a {
		t += v
	}
	return
}
func ptr4(p *[4]uint16) { p[1] = 77; (*p)[2]++ }
func val4(a [4]uint16) [4]uint16 {
	a[0] = 99
	return a
}
func ret(x *S) (u [4]uint16, d Sum, err error) { return x.U, x.D, nil }
func dbl[A any](a A) [2]A                      { return [2]A{a, a} }
func vari(a ...[4]uint16) [4]uint16            { return a[len(a)-1] }

type Setter interface{ Set(byte) }

var g S
var order int

func try(n string, f func(x *S) any) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Println(order, n, "panic:", strings.ReplaceAll(fmt.Sprint(e), "\n", " "))
		}
	}()
	order++
	x := fresh()
	r := f(x)
	fmt.Println(order, n, r, "|", x.N, x.U, x.D, x.F, x.Q, x.W, x.In)
}

func main() {
	fmt.Println(*(*int16)(unsafe.Pointer(&g)), unsafe.Sizeof(g), unsafe.Offsetof(g.F), unsafe.Offsetof(g.In), unsafe.Alignof(g))
	try("range value", func(x *S) any {
		t := 0
		for i, v := range x.U {
			x.U[3] = 50
			t += i * int(v)
		}
		return t
	})
	try("range pointer", func(x *S) any {
		t := 0
		for i, v := range &x.U {
			x.U[3] = 50
			t += i * int(v)
		}
		return t
	})
	try("range index", func(x *S) any {
		for i := range x.U {
			x.U[i] *= 2
		}
		return len(x.U)
	})
	try("range nested", func(x *S) any {
		for i := range x.Q {
			for j := range x.Q[i] {
				x.Q[i][j]++
			}
		}
		return cap(x.Q[1][:2])
	})
	try("range of structs", func(x *S) any {
		for _, f := range x.F {
			f.X[0] = 100
		}
		for i := range x.F {
			x.F[i].X[1] = 100
		}
		return nil
	})
	try("slice kept", func(x *S) any { s := x.U[1:3]; x.U = [4]uint16{6, 6, 6, 6}; s[0] = 5; return s })
	try("append in place", func(x *S) any { s := append(x.U[:1], 42); return s })
	try("append grows", func(x *S) any { s := append(x.U[:], 42); s[0] = 11; return s })
	try("copy", func(x *S) any { return copy(x.U[1:], x.U[:]) })
	try("clear", func(x *S) any { clear(x.U[:2]); return nil })
	try("pointer passed", func(x *S) any { ptr4(&x.U); return nil })
	try("value passed", func(x *S) any { return val4(x.U) })
	try("returned", func(x *S) any { a, b, _ := ret(x); a[0] = 1; b[0] = 1; return fmt.Sprint(a, b) })
	try("swap fields", func(x *S) any { x.F[0].X, x.F[1].X = x.F[1].X, x.F[0].X; return nil })
	try("swap elements", func(x *S) any { x.F[0], x.F[1] = x.F[1], x.F[0]; return nil })
	try("swap inner", func(x *S) any { x.Q[0], x.Q[1] = x.Q[1], x.Q[0]; return nil })
	try("method by value", func(x *S) any { return x.D.With(5) })
	try("method by pointer", func(x *S) any { x.D.Set(5); return x.D.String() })
	try("method value", func(x *S) any { f, h := x.D.Set, x.D.With; x.D[2] = 1; f(6); return h(3) })
	try("method expression", func(x *S) any { (*Sum).Set(&x.D, 7); return Sum.With(x.D, 1) })
	try("interface pointer", func(x *S) any { var s Setter = &x.D; s.Set(12); return s.(*Sum) == &x.D })
	try("interface value", func(x *S) any { var a any = x.U; x.U[0] = 0; return a })
	try("interface compare", func(x *S) any { var a, b any = x.U, [4]uint16{4, 3, 2, 1}; return a == b })
	try("assert", func(x *S) any { var a any = x.D; d := a.(Sum); d[0] = 1; return fmt.Sprint(d, a) })
	try("type switch", func(x *S) any {
		switch v := any(x.U).(type) {
		case [4]uint16:
			v[0]++
			return v
		}
		return nil
	})
	try("map key", func(x *S) any { m := map[[4]uint16]int{x.U: 1}; x.U[0]++; m[x.U]++; return len(m) })
	try("map value", func(x *S) any { m := map[int]Sum{1: x.D}; x.D[0]++; x.D = m[1]; return m })
	try("map of S", func(x *S) any { m := map[S]int{*x: 1}; return m[*fresh()] })
	try("compare S", func(x *S) any { a := *x == *fresh(); x.Q[1][2]++; return fmt.Sprint(a, *x == *fresh()) })
	try("compare fields", func(x *S) any {
		return fmt.Sprint(x.U == fresh().U, x.F == fresh().F, x.Q[0] != x.Q[1], x.In == x.F[0])
	})
	try("copy of S", func(x *S) any { y := *x; y.U[0], y.Q[1][1], y.F[1].X[2] = 0, 0, 0; return y.U })
	try("S in a slice", func(x *S) any {
		s := []S{*x, *x}
		s[1].U[1] = 0
		s = append(s, s[1])
		s[2].U[2] = 0
		return fmt.Sprint(s[0].U, s[1].U, s[2].U)
	})
	try("S in an array", func(x *S) any { s := [2]S{*x, *x}; t := s; t[1].Q[1][0] = 0; return s[1].Q })
	try("channel", func(x *S) any { c := make(chan [4]uint16, 1); c <- x.U; x.U[0] = 0; return <-c })
	try("channel into field", func(x *S) any { c := make(chan [4]uint16, 1); c <- [4]uint16{1}; x.U = <-c; return nil })
	try("channel of S", func(x *S) any { c := make(chan S, 1); c <- *x; x.U[0] = 0; y := <-c; return y.U })
	try("closure", func(x *S) any { f := func() { x.U[0]++; x.In.X[1]++ }; f(); f(); return nil })
	try("closure of a copy", func(x *S) any { u := x.U; f := func() { u[0]++ }; f(); return u })
	try("defer value", func(x *S) (r any) { defer func(u [4]uint16) { r = u }(x.U); x.U[0] = 0; return nil })
	try("goroutine", func(x *S) any {
		d := make(chan int)
		go func(p *[4]uint16) { p[3] = 9; close(d) }(&x.U)
		<-d
		return nil
	})
	try("promoted", func(x *S) any { x.X[0] = 1; p := &x.X; p[1] = 2; x.In = In{X: x.X}; return p })
	try("generic value", func(x *S) any { a := dbl(x.U); a[0][0] = 0; return a })
	try("generic slice", func(x *S) any { return fmt.Sprint(sum(x.U[:]), sum(x.Q[1][:]), sum(x.W[:]), sum(x.F[0].X[:])) })
	try("variadic", func(x *S) any { return vari(x.U, [4]uint16{}, x.U) })
	try("sort", func(x *S) any {
		slices.Sort(x.U[:])
		sort.Slice(x.W[:], func(i, j int) bool { return x.W[i] > x.W[j] })
		return nil
	})
	try("slices", func(x *S) any {
		slices.Reverse(x.U[:])
		return fmt.Sprint(slices.Index(x.U[:], 3), slices.Max(x.U[:]), slices.Clone(x.U[1:]))
	})
	try("bytes", func(x *S) any {
		return fmt.Sprint(bytes.Equal(x.D[:3], []byte{9, 8, 7}), bytes.IndexByte(x.D[:], 7), crc32.ChecksumIEEE(x.D[:]))
	})
	try("hex", func(x *S) any { n, err := hex.Decode(x.D[:], []byte("0102ff")); return fmt.Sprint(n, err) })
	try("binary put", func(x *S) any {
		binary.BigEndian.PutUint32(x.D[2:], 0x01020304)
		return binary.LittleEndian.Uint64(x.D[:])
	})
	try("binary read", func(x *S) any {
		return binary.Read(bytes.NewReader([]byte{1, 0, 2, 0, 3, 0, 4, 0}), binary.LittleEndian, &x.U)
	})
	try("binary write S", func(x *S) any {
		var b bytes.Buffer
		err := binary.Write(&b, binary.LittleEndian, x)
		return fmt.Sprint(b.Bytes(), err)
	})
	try("binary read S", func(x *S) any {
		return binary.Read(bytes.NewReader(make([]byte, binary.Size(*x))), binary.LittleEndian, x)
	})
	try("json", func(x *S) any { b, err := json.Marshal(x); return fmt.Sprint(string(b), err) })
	try("json into", func(x *S) any { return json.Unmarshal([]byte(`{"U":[7,7],"F":[{"X":[1]}],"Q":[[9]],"X":[3,3]}`), x) })
	try("Fscan", func(x *S) any { n, err := fmt.Sscan("5 6", &x.U[0], &x.F[1].X[2]); return fmt.Sprint(n, err) })
	try("verbs", func(x *S) any { return fmt.Sprintf("%v %+v %#v %x %d %T", x.F, x.F[0], x.U, x.D[:], x.Q, x.W) })
	try("print S", func(x *S) any { return fmt.Sprintf("%+v %#v", *x, x.Q) })
	try("atomic", func(x *S) any { return atomic.AddUint64(&x.W[1], 5) })
	try("atomic swap", func(x *S) any { return atomic.CompareAndSwapInt32(&x.F[1].X[0], 5, 55) })
	try("op assign", func(x *S) any { x.U[1] <<= 2; x.Q[1][0] |= 8; x.F[0].X[2]--; x.W[0] ^= 3; return nil })
	try("index panic", func(x *S) any { i := 4; return x.U[i] })
	try("slice panic", func(x *S) any { i := 5; return x.U[:i] })
	try("nil pointer", func(x *S) any { var p *S; return p.U[1] })
	try("nil pointer len", func(x *S) any { var p *S; return len(p.U) })
	try("nil pointer to array", func(x *S) any {
		var p *[4]uint16
		for i := range p {
			x.N += int16(i)
		}
		return p == nil
	})
	try("slice to array", func(x *S) any { a := [2]uint16(x.U[1:]); a[0] = 0; p := (*[2]uint16)(x.U[2:]); p[0] = 88; return a })
	try("unsafe slice", func(x *S) any {
		s := unsafe.Slice(&x.U[0], 4)
		s[1] = 31
		b := unsafe.Slice((*byte)(unsafe.Pointer(&x.U)), 8)
		b[0] = 255
		return b
	})
	try("unsafe string", func(x *S) any { copy(x.D[:], "abc"); return unsafe.String(&x.D[0], 3) })
	try("string", func(x *S) any { copy(x.D[:], "xyz"); return string(x.D[:3]) + string(append([]byte{'-'}, x.D[1:3]...)) })
	try("reflect set", func(x *S) any {
		reflect.ValueOf(x).Elem().FieldByName("U").Set(reflect.ValueOf([4]uint16{1, 1}))
		return nil
	})
	try("reflect set index", func(x *S) any { reflect.ValueOf(x).Elem().Field(3).Index(1).Field(0).Index(2).SetInt(70); return nil })
	try("reflect copy", func(x *S) any {
		return reflect.Copy(reflect.ValueOf(x).Elem().Field(1), reflect.ValueOf([]uint16{5, 5}))
	})
	try("reflect slice", func(x *S) any { v := reflect.ValueOf(x).Elem().Field(1).Slice(1, 3); v.Index(0).SetUint(60); return v })
	try("reflect zero", func(x *S) any {
		reflect.ValueOf(x).Elem().Field(4).SetZero()
		return reflect.ValueOf(*x).Field(4).IsZero()
	})
	try("reflect swapper", func(x *S) any { reflect.Swapper(x.F[:])(0, 1); return nil })
	try("reflect equal", func(x *S) any {
		return fmt.Sprint(reflect.DeepEqual(x, fresh()), reflect.ValueOf(x.U).Equal(reflect.ValueOf(fresh().U)))
	})
	try("reflect call", func(x *S) any {
		return reflect.ValueOf(val4).Call([]reflect.Value{reflect.ValueOf(x).Elem().Field(1)})[0]
	})
	try("reflect method", func(x *S) any {
		reflect.ValueOf(&x.D).MethodByName("Set").Call([]reflect.Value{reflect.ValueOf(byte(3))})
		return reflect.ValueOf(x).Elem().Field(2).Addr().MethodByName("String").Call(nil)[0]
	})
	try("reflect interface", func(x *S) any { a := reflect.ValueOf(x).Elem().Field(1).Interface().([4]uint16); a[0] = 0; return a })
	try("reflect new", func(x *S) any {
		p := reflect.New(reflect.TypeOf(*x))
		p.Elem().Set(reflect.ValueOf(*x))
		y := p.Interface().(*S)
		y.U[0] = 0
		return y.U
	})
	try("reflect seq", func(x *S) any {
		t := 0
		for i, v := range reflect.ValueOf(x).Elem().Field(1).Seq2() {
			t += int(i.Int()) * int(v.Uint())
		}
		return t
	})
	try("io.Writer", func(x *S) any { fmt.Fprintf(&x.D, "%s", "hello"); return nil })
	try("error in field", func(x *S) any { return errors.Join(fmt.Errorf("%v", x.U)) })
	try("anonymous", func(x *S) any {
		y := struct {
			A [4]uint16
			B Sum
		}{x.U, x.D}
		y.A[0] = 0
		x.D = y.B
		z := &y
		z.B[0] = 0
		return fmt.Sprint(y)
	})
	try("conversion", func(x *S) any {
		b := [8]byte(x.D)
		b[0] = 0
		x.D = Sum(b)
		p := (*[8]byte)(&x.D)
		p[7] = 7
		return b
	})
	try("global", func(x *S) any {
		g = *x
		g.U[0] = 0
		p := &g.F[1].X
		p[0] = 33
		x.F = g.F
		return g.U
	})
	try("shadowed copy", func(x *S) any {
		u := x.U
		u[0]++
		{
			u := u
			u[0]++
			x.U = u
		}
		return u
	})
	try("evaluation order", func(x *S) any { i := 0; i, x.U[i] = 2, 40; x.U[i], x.U[0] = x.U[0], x.U[i]; return i })
	places()
}
