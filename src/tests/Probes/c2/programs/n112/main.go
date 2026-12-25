package main

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"time"
)

type handler func()
type small uint8
type hash uint32
type flag bool
type list []int
type slot[E any] struct{ v E }
type T struct {
	a int
	_ int
}
type Reader interface{ Read() string }
type Source interface{ Read() string }
type recd interface{ m() }
type Store interface {
	Get() int
	Put()
}
type mem struct{}

func (mem) Get() int { return 1 }
func (mem) Put()     {}

type base struct{ Store }
type service struct{ base }
type zeroer interface{ IsZero() bool }
type zz struct{}

func (zz) IsZero() bool { return true }

type jz struct {
	At zeroer `json:"at,omitzero"`
}
type act func(string)

func (a act) Invoke(s string) { fmt.Print("Invoke ") }

type Emb struct{}

func (*Emb) Sum(a *[3]int, r *int) error { return nil }

type Svc struct{ Emb }
type User struct{ a int }
type UserID struct{ a int }
type marr map[string][2]int

const half = 0.5
const first = 'a'

func two[A any](a, b A) A                { return b }
func boxT[A any]() any                   { type box struct{ v A }; return box{} }
func mk() any                            { return &struct{ N int }{1} }
func whole1[E any](x, y slot[E]) slot[E] { o := x; x = y; s := []slot[E]{o}; return s[0] }
func whole2[E any](x, y E) E             { o := x; x = y; s := []E{o}; return s[0] }
func whole3[E any](x []E, y E) E         { o := x[1]; x[1] = y; s := []E{o}; return s[0] }
func whole4[E any](x [2]E, y [2]E) [2]E  { o := x; x = y; m := map[int][2]E{1: o}; return m[1] }
func seteq[S ~[]E, E any](s S, v E)      { p := &s[1]; *p = v }
func bptr(p *bool) bool                  { return p != nil && *p }
func bptr2(p *bool) string {
	if p == nil || *p {
		return "y"
	}
	return "n"
}
func vari(opts ...int) int  { p := &opts; *p = append(*p, 5); return len(opts) }
func parm(p *T)             { x := (p); x.a++ }
func genstar[E any](v E) *E { p := new(E); *p = v; return p }
func named() (xs []int, err error) {
	defer func() { fmt.Print(len(xs), err, " ") }()
	return make([]int, 2), nil
}
func arrres() (r [2]int) {
	v := [2]int{1, 2}
	p := r[:]
	defer func() { p[0] = 9 }()
	return v
}
func deferSel() (s string) {
	defer func() { s = fmt.Sprint(recover()) }()
	var m map[any]int
	_ = m
	m = map[any]int{}
	m[handler(nil)] = 1
	return "stored"
}

func try(n string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	fmt.Println(n, f())
}

func main() {
	n := int64(1)
	nn, k, s1 := 40, 15, 1
	try("141", func() any { return deferSel() })
	try("144", func() any { x := -(3 &^ 1) + n; return fmt.Sprintf("%T", x) })
	try("068", func() any { named(); return "" })
	try("191", func() any { return (1 << (k & 15)) * 1000000 })
	try("197", func() any { d := 90 * time.Second; return time.Duration(d+time.Second) * 2 })
	try("205", func() any { return int((uint8(200) + uint8(50)) << s1) })
	try("215", func() any { return fmt.Sprintf("%T", two(small(5), 200+50)) })
	try("227a", func() any { return whole1(slot[[2]int]{[2]int{1, 1}}, slot[[2]int]{[2]int{7, 7}}) })
	try("227b", func() any { return whole2([2]int{1, 1}, [2]int{7, 7}) })
	try("227c", func() any { return whole3([][2]int{{0, 0}, {1, 1}}, [2]int{7, 7}) })
	try("227d", func() any { return whole4([2][2]int{{1, 1}}, [2][2]int{{7, 7}}) })
	try("265", func() any {
		f := func() int { return 1 + 2 }
		g := func() float64 { return 3 / 2 }
		h := func() flag { return nn > 2 }
		return fmt.Sprintf("%T %T %T", f(), g(), h())
	})
	try("276", func() any { x, ok := mk().(*struct{ N int }); return fmt.Sprint(x != nil, ok) })
	try("300", func() any { return fmt.Sprint(bptr(nil), bptr2(nil)) })
	try("320", func() any { return fmt.Sprintf("%T", two(any(1), 1+2)) })
	try("332", func() any {
		m := map[string][2]int{"a": {1, 1}}
		if v, ok := m["a"]; ok {
			v[0] = 9
		}
		return m
	})
	try("332b", func() any { a := [2]int{1, 1}; m := map[string][2]int{}; m["a"] = a; a[0] = 5; return m })
	try("332c", func() any { a := [2]int{1, 1}; p := genstar(a); p[0] = 5; return a })
	try("345", func() any { s := []int{1, 2}; seteq(s, 9); return s })
	try("386", func() any {
		return fmt.Sprintf("%T %v %v %v %v %v", any(uint8(3)+1), (1<<100)>>98, 300>>40, int(0.29*100), +half, 1<<(nn&63))
	})
	try("498", func() any {
		var v any = [3]int{}
		_, ok := v.([4]int)
		var c any = make(<-chan int)
		_, ok2 := c.(chan int)
		return fmt.Sprint(ok, ok2)
	})
	try("549", func() any { return fmt.Sprint(T{1, 7} == T{1, 8}, T{1, 7}) })
	try("564", func() any { s := []int{1, 2, 3, 4}; return (*[4]int)(s) == (*[4]int)(s) })
	try("579", func() any { act(func(string) { fmt.Print("func ") }).Invoke("a"); return "" })
	try("618", func() any { return vari(1) })
	try("635", func() any {
		next := first + 1
		const c = 3 + 0i
		return fmt.Sprint(struct{ any }{next}, struct{ any }{c}, next)
	})
	try("639", func() any { return fmt.Sprintf("%T", boxT[int]()) })
	try("645", func() any { return arrres() })
	try("657", func() any { var t T; parm(&t); return t.a })
	try("668", func() any {
		c := map[string]map[string]any{"s": {}}
		c["s"]["p"] = 8080
		p, ok := c["s"]["p"].(int)
		return fmt.Sprint(p, ok)
	})
	try("682", func() any { name := "x"; ch := make(chan any); go func(x any) { ch <- x }(name); return <-ch })
	try("696", func() any { var v any = service{base{mem{}}}; _, ok := v.(Store); return ok })
	try("714", func() any { b, err := json.Marshal(jz{zz{}}); return string(b) + fmt.Sprint(err) })
	try("743", func() any { h := hash(4000000000); return h + (1<<31 - 1) })
	try("747", func() any { var s []struct{}; return s[:0] == nil })
	try("823", func() any {
		x := [][2]int(nil)
		err := json.Unmarshal([]byte("[[1,2]]"), &x)
		return fmt.Sprint(x, err)
	})
	try("831", func() any {
		f := func([2]int) (r [3]int) { return }
		return fmt.Sprintf("%T %v", f, reflect.ValueOf(marr{"a": {}}).MapIndex(reflect.ValueOf("a")).Type())
	})
	try("1067", func() any {
		type ticks chan int
		c := make(ticks, 1)
		c <- 1
		i, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectRecv, Chan: reflect.ValueOf(c)}, {Dir: reflect.SelectDefault}})
		return i
	})
	try("1080", func() any {
		return fmt.Sprintf("%v %q", reflect.ValueOf(list{1, 2, 3}).Slice(0, 2).Type(), reflect.TypeOf(struct{ a int }{}).PkgPath())
	})
	try("1084", func() any { return reflect.TypeFor[Reader]().Implements(reflect.TypeFor[Source]()) })
	try("1103", func() any {
		_, ok := reflect.TypeOf(T{}).FieldByNameFunc(func(s string) bool { return s == "a" })
		return ok
	})
	try("1125", func() any { return reflect.TypeOf(&Svc{}).Method(0).Type })
	try("1130", func() any {
		return reflect.ValueOf(reflect.TypeOf(User{})).Pointer() != reflect.ValueOf(reflect.TypeOf(UserID{})).Pointer()
	})
	try("1137", func() any {
		var a any = 1
		i := 2
		v := reflect.ValueOf(&a).Elem()
		reflect.ValueOf(&i).Elem().Set(v)
		return i
	})
	try("1141", func() any { return reflect.TypeOf(1).ConvertibleTo(reflect.TypeOf(struct{ N int }{})) })
	try("998", func() any { s := []int{1, 2, 3, 4}; reflect.Copy(reflect.ValueOf(s[1:]), reflect.ValueOf(s)); return s })
	try("630", func() any { c := 1; return len(make([]int, 3, c)) })
	try("148", func() any { a := list{1, 2, 3, 4}; b := a[1:2:3]; a[1] = 9; return b[0] })
	fmt.Println(strings.Repeat("-", 3), slices.Contains([]int{1}, 1), os.Args[0] != "")
}
