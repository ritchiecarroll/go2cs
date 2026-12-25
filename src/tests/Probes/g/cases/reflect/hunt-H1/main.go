package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"sync"
	"unsafe"
)

type money struct {
	cents int64
	cur   string
}

func (m money) Format(f fmt.State, verb rune) {
	w, wok := f.Width()
	p, pok := f.Precision()
	fmt.Fprintf(f, "money[%c w=%d/%v p=%d/%v plus=%v minus=%v sharp=%v zero=%v space=%v]%d.%02d %s",
		verb, w, wok, p, pok, f.Flag('+'), f.Flag('-'), f.Flag('#'), f.Flag('0'), f.Flag(' '), m.cents/100, m.cents%100, m.cur)
}

type gs struct{ n int }

func (g gs) GoString() string { return fmt.Sprintf("gs<%d>", g.n) }

type str struct{ s string }

func (s *str) String() string { return "ptr-stringer:" + s.s }

type myErr struct{ code int }

func (e *myErr) Error() string { return fmt.Sprintf("myErr %d", e.code) }

type wrapper struct{ inner error }

func (w wrapper) Error() string { return "wrapper(" + w.inner.Error() + ")" }
func (w wrapper) Unwrap() error { return w.inner }

type multi struct{ errs []error }

func (m multi) Error() string   { return "multi" }
func (m multi) Unwrap() []error { return m.errs }

type inner struct{ A, B int }
type outer struct {
	inner
	P *inner
	I any
	M map[string]int
	S []string
}

func main() {
	m := money{12345, "USD"}
	fmt.Printf("[%v] [%+8.2v] [%-x] [%#d] [%05s] [% q]\n", m, m, m, m, m, m)
	fmt.Println(m)
	fmt.Println(fmt.Sprint(m), fmt.Sprintf("%10v|", m))

	g := gs{7}
	fmt.Printf("%#v %v %+v\n", g, g, g)
	fmt.Printf("%#v\n", []gs{{1}, {2}})
	fmt.Printf("%#v\n", map[string]gs{"a": {3}})

	s := str{"x"}
	fmt.Println(s, &s)
	fmt.Printf("%v %v %s\n", s, &s, []*str{&s})

	base := &myErr{42}
	w1 := fmt.Errorf("layer1: %w", base)
	w2 := fmt.Errorf("layer2: %w", w1)
	w3 := wrapper{w2}
	fmt.Println(w3, errors.Is(w3, base), errors.Unwrap(w3) == w2)
	var target *myErr
	fmt.Println(errors.As(w3, &target), target.code)
	two := fmt.Errorf("two: %w and %w", base, fs.ErrNotExist)
	fmt.Println(two, errors.Is(two, fs.ErrNotExist), errors.Is(two, base), errors.Unwrap(two) == nil)
	j := errors.Join(base, nil, fs.ErrPermission)
	fmt.Printf("%q %v %v\n", j.Error(), errors.Is(j, fs.ErrPermission), errors.Join(nil, nil) == nil)
	mu := multi{[]error{fs.ErrClosed, base}}
	fmt.Println(errors.Is(mu, fs.ErrClosed), errors.As(mu, &target))
	fmt.Printf("%v|%+v|%#v\n", fmt.Errorf("no wrap %d", 1), fmt.Errorf("x: %w", nil), errors.New("e"))
	fmt.Printf("%T %T %T\n", w1, j, two)
	_, err := os.Open("/definitely/not/here")
	var pe *fs.PathError
	fmt.Println(errors.As(err, &pe), pe.Op, errors.Is(err, fs.ErrNotExist))

	o := outer{inner: inner{1, 2}, P: nil, I: inner{5, 6}, M: map[string]int{"k": 1}, S: []string{"a"}}
	fmt.Printf("%v\n%+v\n", o, o)
	fmt.Printf("%#v\n", inner{1, 2})
	var np *inner
	var ni any
	fmt.Printf("%v %+v %#v %v %#v\n", np, np, np, ni, ni)
	fmt.Printf("%v %d %x %X %o %b %c %U %q\n", 'A', 'A', "hi", []byte("hi"), 8, 5, 0x1F600, 0x1F600, 'x')
	fmt.Printf("%6.2f|%-8.3e|%g|%G|%v|%v\n", 3.14159, 1234.5678, 1e21, 1e-7, float32(0.1), 1e6)
	fmt.Printf("%t %v %p\n", true, struct{}{}, nil)
	fmt.Printf("%!|%z|%d\n", 1, "x")
	fmt.Printf("%[2]d %[1]d %d\n", 1, 2)
	fmt.Printf("%*d|%-*d|%.*f\n", 5, 1, 4, 2, 2, 3.14159)

	var b strings.Builder
	b.WriteString("abc")
	b.WriteByte('d')
	b.WriteRune('é')
	fmt.Fprintf(&b, "%d", 5)
	fmt.Println(b.String(), b.Len(), b.Cap() >= b.Len())
	func() {
		defer func() { fmt.Println("builder copy:", recover()) }()
		c := b
		c.WriteString("x")
	}()

	var pool sync.Pool
	fmt.Println("pool empty:", pool.Get())
	pool.New = func() any { return new(int) }
	p1 := pool.Get().(*int)
	*p1 = 9
	pool.Put(p1)
	fmt.Println("pool type:", fmt.Sprintf("%T", pool.Get()))

	bs := []byte("hello")
	u := unsafe.String(&bs[0], len(bs))
	fmt.Println(u, len(u))
	sl := unsafe.Slice(&bs[1], 3)
	sl[0] = 'E'
	fmt.Println(string(bs), len(sl), cap(sl), unsafe.StringData(u) == &bs[0])
	arr := [4]int32{1, 2, 3, 4}
	is := unsafe.Slice(&arr[0], 4)
	is[3] = 40
	fmt.Println(arr, unsafe.Sizeof(arr), unsafe.Sizeof(o.inner), unsafe.Alignof(int64(0)))
	fmt.Println(unsafe.String(nil, 0) == "", unsafe.Slice((*int)(nil), 0) == nil)
}
