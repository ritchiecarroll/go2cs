package main

import (
	"fmt"
	"io"
	"strings"
)

type Shape interface {
	Area() float64
}
type Named interface{ Name() string }
type NS interface {
	Shape
	Named
}
type Sq struct{ s float64 }

func (s Sq) Area() float64 { return s.s * s.s }
func (s Sq) Name() string  { return "sq" }

type Ci struct{ r float64 }

func (c *Ci) Area() float64 { return 3 * c.r * c.r }
func (c *Ci) Name() string  { return "ci" }

type I int
type I32 int32
type S string
type B []byte
type M map[string]int
type Fn func(int) int
type Al = int32
type Ch chan int
type Rec struct{ next *Rec }

func kind(x any) string {
	switch v := x.(type) {
	case nil:
		return "nil"
	case int, int8:
		return fmt.Sprintf("int|int8 %T", v)
	case I:
		return fmt.Sprintf("I %d", int(v))
	case Al:
		return fmt.Sprintf("Al %d", v)
	case uint8:
		return fmt.Sprintf("u8 %d", v)
	case I32:
		return "I32"
	case string:
		return "string " + v
	case S:
		return "S " + string(v)
	case []byte:
		return "bytes"
	case B:
		return "B"
	case map[string]int:
		return "map"
	case M:
		return "M"
	case func(int) int:
		return "func"
	case Fn:
		return "Fn"
	case error:
		return "error " + v.Error()
	case *int:
		return fmt.Sprint("*int ", v == nil)
	case **int:
		return "**int"
	case [2]int:
		return "[2]int"
	case [3]int:
		return "[3]int"
	case struct{}:
		return "struct{}"
	case struct{ A int }:
		return fmt.Sprint("struct{A} ", v.A)
	case chan int:
		return "chan"
	case Ch:
		return "Ch"
	case NS:
		return "NS " + v.Name()
	case Shape:
		return "Shape"
	case fmt.Stringer:
		return "Stringer " + v.String()
	case []any:
		return fmt.Sprint("[]any ", len(v))
	case any:
		return fmt.Sprintf("any %T", v)
	}
	return "?"
}

type T1 struct{ Shape }
type Animal interface{ Sound() string }
type Base struct{ n string }

func (b Base) Sound() string   { return "base-" + b.n }
func (b *Base) SetN(s string)  { b.n = s }

type Dog struct {
	Base
	age int
}
type Puppy struct{ *Dog }

func (p Puppy) Sound() string { return "puppy>" + p.Dog.Sound() }

type Setter interface{ SetN(string) }

type cnt int

func (c *cnt) Write(p []byte) (int, error) { *c += cnt(len(p)); return len(p), nil }

type fnIface func(string) string

func (f fnIface) Sound() string { return f("fn") }

type sl []int

func (s sl) Sound() string  { return fmt.Sprint("sl", len(s)) }
func (s *sl) Add(i int)     { *s = append(*s, i) }

type mm map[string]int

func (m mm) Sound() string { m["n"]++; return fmt.Sprint("mm", m["n"]) }

type vs struct{ n int }

func (v vs) Sound() string { v.n++; return fmt.Sprint("vs", v.n) }

func main() {
	n := 5
	pn := &n
	var np *int
	ch := make(chan int)
	vals := []any{nil, 1, int8(2), I(3), Al(4), 'x', byte(5), I32(6), "s", S("t"), []byte("x"), B("y"), map[string]int{}, M{},
		func(i int) int { return i }, Fn(func(i int) int { return i }), io.EOF, pn, np, &pn, [2]int{}, [3]int{}, struct{}{}, struct{ A int }{4},
		struct{ B int }{4}, (<-chan int)(ch), (chan<- int)(ch), ch, Ch(ch), Sq{2}, &Sq{2}, Ci{1}, &Ci{1}, []any{1}, []int{1}, uint(1), uintptr(1), 1.5, float32(1), 1i, true, &Rec{}, new(any), new(error)}
	for i, v := range vals {
		fmt.Println(i, kind(v))
	}
	for _, v := range vals {
		fmt.Printf("%T;", v)
	}
	fmt.Println()
	// value copy semantics in iface
	s := Sq{2}
	var sh Shape = s
	s.s = 10
	fmt.Println("copy:", sh.Area(), s.Area())
	c := &Ci{1}
	sh = c
	c.r = 2
	fmt.Println("ptr:", sh.Area())
	x := sh.(*Ci)
	x.r = 3
	fmt.Println("ptr2:", c.r)
	arr := [3]int{1, 2, 3}
	var aa any = arr
	arr[0] = 9
	bb := aa.([3]int)
	bb[1] = 8
	fmt.Println("arr:", aa, bb, arr, aa == any([3]int{1, 2, 3}))
	// embedding
	d := &Dog{Base{"d"}, 1}
	var an Animal = d
	var st Setter = d
	st.SetN("e")
	fmt.Println("emb:", an.Sound(), Puppy{d}.Sound(), Animal(Puppy{d}).Sound(), Animal(*d).Sound())
	_, ok := any(*d).(Setter)
	_, ok2 := any(d).(Setter)
	_, ok3 := any(Puppy{d}).(Setter)
	_, ok4 := any(struct{ Animal }{d}).(Setter)
	_, ok5 := any(struct{ *Dog }{d}).(Setter)
	fmt.Println("mset:", ok, ok2, ok3, ok4, ok5)
	var cc cnt
	fmt.Fprintf(&cc, "hello %d", 42)
	fmt.Println("cnt:", cc)
	v := vs{1}
	an = v
	an.Sound()
	an.Sound()
	fmt.Println("vs:", an.Sound(), v.n)
	an = &v
	an.Sound()
	fmt.Println("vs*:", an.Sound(), v.n)
	m := mm{}
	an = m
	an.Sound()
	fmt.Println("mm:", an.Sound(), m["n"], len(m))
	q := sl{1}
	an = q
	q.Add(1)
	fmt.Println("sl:", an.Sound(), q.Sound())
	an = &q
	q.Add(1)
	fmt.Println("sl*:", an.Sound())
	an = fnIface(strings.ToUpper)
	fmt.Println("fn:", an.Sound())
	// method values & exprs
	f := an.Sound
	an = v
	fmt.Println("mv:", f(), an.Sound())
	g := Animal.Sound
	h := (*Dog).SetN
	h(d, "zz")
	fmt.Println("mexpr:", g(d), Dog.Sound(*d), (*Dog).Sound(d))
	v2 := vs{5}
	mv := v2.Sound
	v2.n = 100
	fmt.Println("mv copy:", mv(), v2.Sound())
	// map of ifaces
	mi := map[Animal]int{vs{1}: 1, d: 2}
	mi[vs{1}]++
	mi[&vs{1}] = 9
	fmt.Println("mapiface:", len(mi), mi[vs{1}], mi[d], mi[vs{2}])
	// iface in struct zero
	var t T1
	fmt.Println("zero:", t.Shape == nil, t == T1{}, t == T1{Sq{1}}, T1{Sq{1}} == T1{Sq{1}}, T1{c} == T1{c})
	switch y := any(d).(type) {
	case Animal, Setter:
		fmt.Printf("multi %T\n", y)
	}
	switch any(3) {
	case int64(3):
		fmt.Println("int64")
	case 3.0:
		fmt.Println("float")
	case I(3):
		fmt.Println("I")
	case 3:
		fmt.Println("int")
	}
	switch e := error(nil); e {
	case nil:
		fmt.Println("nil case")
	default:
		fmt.Println("default")
	}
	var e error
	switch e.(type) {
	case error:
		fmt.Println("error?")
	case nil:
		fmt.Println("nil type")
	}
	_, okk := e.(error)
	fmt.Println(okk)
	z, okz := any("x").(I)
	fmt.Println(z, okz)
	zz, okzz := any("x").([2]I)
	fmt.Println(zz, okzz)
	zp, okzp := any("x").(*Sq)
	fmt.Println(zp == nil, okzp)
}
