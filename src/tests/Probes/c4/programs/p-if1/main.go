package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

type MyInt int
type MyInt2 int
type P struct{ X, Y int }
type Q struct{ X, Y int }
type F struct{ f float64 }
type U struct{ s []int }
type W struct {
	a any
	b string
}
type Stringer interface{ String() string }
type A1 [2]any

func (m MyInt) String() string { return fmt.Sprintf("MyInt(%d)", int(m)) }
func (p *P) String() string {
	if p == nil {
		return "nilP"
	}
	return "P!"
}

type E1 struct{ code int }

func (e E1) Error() string { return fmt.Sprint("E1:", e.code) }

type E2 struct{ code int }

func (e *E2) Error() string { return fmt.Sprint("E2:", e.code) }
func (e *E2) Is(t error) bool {
	x, ok := t.(*E2)
	return ok && x.code == e.code
}

type Wr struct{ err error }

func (w Wr) Error() string { return "wr(" + w.err.Error() + ")" }
func (w Wr) Unwrap() error { return w.err }

type Multi struct{ errs []error }

func (m Multi) Error() string   { return "multi" }
func (m Multi) Unwrap() []error { return m.errs }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			_, isErr := r.(error)
			fmt.Printf("%s: PANIC %v [%T] err=%v\n", name, r, r, isErr)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}

type RW interface {
	io.Reader
	io.Writer
}
type file struct{ n string }

func (f *file) Read(b []byte) (int, error)  { return 0, io.EOF }
func (f *file) Write(b []byte) (int, error) { return len(b), nil }

type Outer struct {
	RW
	name string
}

func main() {
	var a, b any
	c := func(n string, x, y any) { try(n, func() any { return x == y }) }
	c("int-int64", 1, int64(1))
	c("int-MyInt", 1, MyInt(1))
	c("MyInt-MyInt2", MyInt(1), MyInt2(1))
	c("MyInt-MyInt", MyInt(1), MyInt(1))
	c("byte-uint8", byte(1), uint8(1))
	c("rune-int32", 'a', int32(97))
	c("P-Q", P{1, 2}, Q{1, 2})
	c("P-P", P{1, 2}, P{1, 2})
	c("anon-P", struct{ X, Y int }{1, 2}, P{1, 2})
	c("anon-anon", struct{ X, Y int }{1, 2}, struct{ X, Y int }{1, 2})
	c("nan", F{0.0}, F{0.0})
	nan := 0.0
	nan = nan / nan
	c("nan2", F{nan}, F{nan})
	c("nan3", nan, nan)
	nz := 0.0
	nz = -nz
	c("negzero", 0.0, 1/(1/nz))
	c("negzero-struct", F{0}, F{nz * -1})
	c("slice-slice", []int{1}, []int{1})
	c("slice-map", []int{1}, map[int]int{})
	c("slice-int", []int{1}, 1)
	c("map-map", map[int]int{}, map[int]int{})
	c("func-func", func() {}, func() {})
	c("U-U", U{}, U{})
	c("W-diff-first", W{1, "a"}, W{2, "a"})
	c("W-slice", W{[]int{1}, "a"}, W{[]int{1}, "a"})
	c("W-slice-strdiff", W{[]int{1}, "a"}, W{[]int{1}, "b"})
	c("arrany-slice", [2]any{1, []int{}}, [2]any{2, []int{}})
	c("arrany-slice2", [2]any{[]int{}, 1}, [2]any{[]int{}, 2})
	c("A1-[2]any", A1{1, 2}, [2]any{1, 2})
	c("arr-arr", [2]int{1, 2}, [2]int{1, 2})
	c("arr2-arr3", [2]int{1, 2}, [3]int{1, 2})
	c("f32-f64", float32(1), float64(1))
	c("complex", complex(1, 2), complex(1, 2))
	c("ptr", &P{1, 2}, &P{1, 2})
	pp := &P{1, 2}
	c("ptr-same", pp, pp)
	c("nilptr-types", (*P)(nil), (*Q)(nil))
	c("nilptr-same", (*P)(nil), (*P)(nil))
	c("nilptr-nil", (*P)(nil), nil)
	c("nilslice-nil", []int(nil), nil)
	c("nil-nil", a, b)
	ch := make(chan int)
	c("chan", ch, (<-chan int)(ch))
	c("chan-same", ch, ch)
	c("nilchan", (chan int)(nil), (chan int)(nil))
	var fn func()
	c("nilfn-nil", fn, nil)
	var st Stringer = (*P)(nil)
	fmt.Println("typed nil stringer:", st == nil, st != nil, st.String(), st == (*P)(nil))
	var err error = (*E2)(nil)
	fmt.Println("typed nil err:", err == nil)
	// mixed iface/concrete
	var s2 Stringer = MyInt(3)
	fmt.Println("mixed:", s2 == MyInt(3), a == 1, any(s2) == any(MyInt(3)), s2 == any(MyInt(3)))

	// assertions
	try("as1", func() any { var x any = "s"; return x.(int) })
	try("as2", func() any { var x any; return x.(int) })
	try("as3", func() any { var x any = 1; return x.(Stringer) })
	try("as4", func() any { var x any; return x.(Stringer) })
	try("as5", func() any { var x any = P{}; return x.(Stringer) })
	try("as6", func() any { var x Stringer = MyInt(1); return x.(*P) })
	try("as7", func() any { var x Stringer; return x.(MyInt) })
	try("as8", func() any { var x any = MyInt2(1); return x.(MyInt) })
	try("as9", func() any { var x any = []int{1}; return x.([]string) })
	try("as10", func() any { var x any = map[string]int{}; return x.(map[string]any) })
	try("as11", func() any { var x any = func(int) string { return "" }; return x.(func(int) int) })
	try("as12", func() any { var x any = struct{ X int }{1}; return x.(P) })
	try("as13", func() any { var x any = &P{}; return x.(P) })
	try("as14", func() any { var x any = int32(5); return x.(interface{ Foo(int) (string, error) }) })
	try("as15", func() any { var x io.Reader = &file{}; return x.(io.Seeker) })
	try("as16", func() any { var x any = [3]int{}; return x.([4]int) })
	try("as17", func() any { var x error = E1{1}; return x.(*E1) })
	try("as18", func() any { var x any = 1; return x.(string) })
	try("as19", func() any { var x any = 1; return x.(error) })
	try("nilcall", func() any { var s Stringer; return s.String() })

	// embedded nil interface
	try("embnil", func() any { o := Outer{}; _, e := o.Read(nil); return e })
	o := Outer{&file{"x"}, "n"}
	_, e := o.Read(nil)
	var r io.Reader = o
	_, isW := r.(io.Writer)
	_, isRW := r.(RW)
	_, isS := r.(io.Seeker)
	fmt.Println("emb:", e, isW, isRW, isS, r == io.Reader(Outer{o.RW, "n"}), r == io.Reader(Outer{&file{"x"}, "n"}))

	// errors
	e1 := E1{1}
	w := fmt.Errorf("ctx: %w", e1)
	var t1 E1
	fmt.Println("errs1:", errors.Is(w, E1{1}), errors.Is(w, E1{2}), errors.As(w, &t1), t1.code, errors.Unwrap(w) == e1)
	ww := fmt.Errorf("two: %w and %w", io.EOF, &E2{7})
	var t2 *E2
	fmt.Println("errs2:", errors.Is(ww, io.EOF), errors.Is(ww, &E2{7}), errors.Is(ww, &E2{8}), errors.As(ww, &t2), t2, errors.Unwrap(ww))
	j := errors.Join(nil, io.EOF, nil, Wr{io.ErrUnexpectedEOF})
	fmt.Printf("join: %q %v %v %T\n", j.Error(), errors.Is(j, io.ErrUnexpectedEOF), errors.Join(nil, nil) == nil, j)
	fmt.Println("multi:", errors.Is(Multi{[]error{io.EOF}}, io.EOF))
	try("is-uncomparable", func() any { return errors.Is(Multi{[]error{io.EOF}}, Multi{nil}) })
	var tw interface{ Timeout() bool }
	fmt.Println("as iface:", errors.As(&fs.PathError{Op: "o", Path: "p", Err: os.ErrDeadlineExceeded}, &tw), tw != nil)
	try("as-nil", func() any { return errors.As(io.EOF, nil) })
	try("as-nonptr", func() any { return errors.As(io.EOF, 1) })
	try("as-nonerr", func() any { var i int; return errors.As(io.EOF, &i) })
	fmt.Println("nil err is:", errors.Is(nil, nil), errors.Is(nil, io.EOF), errors.As(nil, &t1))
	fmt.Println("errors.New ident:", errors.New("a") == errors.New("a"))
	pt, ok := errors.AsType[E1](w)
	fmt.Println("astype:", pt, ok)
	_, err = os.Open("/nonexistent/x")
	var pe *fs.PathError
	fmt.Println("open:", err, errors.Is(err, fs.ErrNotExist), errors.As(err, &pe), pe.Op, os.IsNotExist(err))
}
