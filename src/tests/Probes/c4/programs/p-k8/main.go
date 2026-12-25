package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
)

type Set[T comparable] = map[T]struct{}
type Vec[T any] = []T
type IntSet = Set[int]
type Number interface {
	~int | ~int8 | ~uint8 | ~float64
}
type MyInt int
type Celsius float64

func Sum[S ~[]E, E Number](s S) (t E) {
	for _, v := range s {
		t += v
	}
	return
}
func Kind[T any]() string {
	var z T
	switch any(z).(type) {
	case nil:
		return "iface"
	case int:
		return "int"
	case string:
		return "string"
	case MyInt:
		return "MyInt"
	case []T:
		return "[]T"
	case error:
		return "error"
	case fmt.Stringer:
		return "stringer"
	}
	return fmt.Sprintf("%T", z)
}
func Ptr[T any](v T) *T { return &v }
func Zero[T any]() T   { var z T; return z }
func IsZero[T comparable](v T) bool {
	return v == Zero[T]()
}

type Result[T any] struct {
	Val T     `json:"val"`
	Err error `json:"-"`
	Opt *T    `json:"opt,omitempty"`
}

func (r Result[T]) Or(d T) T {
	if r.Err != nil {
		return d
	}
	return r.Val
}

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v ...T) *Stack[T] { s.items = append(s.items, v...); return s }
func (s *Stack[T]) Pop() (v T, ok bool) {
	if len(s.items) == 0 {
		return
	}
	v = s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

type Num interface{ int | uint8 | int8 }

func Wrap[T Num](a, b T) (T, T, T, T) { return a + b, a - b, a * b, a << 1 }
func Shr[T Num](a T, n uint) T       { return a >> n }
func Neg[T Num](a T) T               { return -a }
func Not[T Num](a T) T               { return ^a }
func AddC[T Num](a T) T              { return a + 100 }
func Conv[T, U Num](a T) U           { return U(a) }
func Div[T Num](a, b T) T            { return a / b }

type Shape interface {
	Area() float64
	comparable
}
type Sq struct{ s float64 }

func (s Sq) Area() float64 { return s.s * s.s }
func Largest[S Shape](ss ...S) (m S, eq bool) {
	for _, s := range ss {
		if s.Area() > m.Area() {
			m = s
		}
	}
	return m, m == ss[0]
}

type PtrTo[T any] interface {
	*T
	Set(string)
}
type Conf struct{ v string }

func (c *Conf) Set(s string) { c.v = s }
func Build[T any, P PtrTo[T]](s string) T {
	var t T
	P(&t).Set(s)
	return t
}

func Map[T, U any](s []T, f func(T) U) []U {
	r := make([]U, 0, len(s))
	for _, v := range s {
		r = append(r, f(v))
	}
	return r
}
func Reduce[T, A any](s []T, a A, f func(A, T) A) A {
	for _, v := range s {
		a = f(a, v)
	}
	return a
}
func Keys[M ~map[K]V, K cmp.Ordered, V any](m M) []K {
	r := make([]K, 0)
	for k := range m {
		r = append(r, k)
	}
	slices.Sort(r)
	return r
}

type counter[T any] struct{ n int }

func (c *counter[T]) inc() int { c.n++; return c.n }

type Base struct {
	ID   int       `json:"id"`
	When time.Time `json:"when"`
}
type Iface interface{ Hi() string }
type Emb struct {
	Base
	Iface `json:"iface"`
	Extra map[string]any  `json:"extra"`
	Raw   json.RawMessage `json:"raw"`
	Dur   time.Duration
	Arr   [2]int8
	B     []byte
	U     *uint8 `json:",string"`
	priv  int
	Sk    string `json:"-,"`
	Z     time.Time `json:"z,omitzero"`
}
type hi struct{ N string }

func (h hi) Hi() string { return h.N }

type En int

func (e En) MarshalText() ([]byte, error) { return []byte(fmt.Sprintf("en%d", int(e))), nil }
func (e *En) UnmarshalText(b []byte) error {
	_, err := fmt.Sscanf(string(b), "en%d", (*int)(e))
	return err
}

func main() {
	fmt.Println(Sum([]int{1, 2}), Sum([]uint8{200, 100}), Sum(Vec[Celsius]{1.5, 2}), Sum([]MyInt{4}))
	fmt.Printf("%T %T %T\n", Sum([]MyInt{4}), Set[string]{}, IntSet{})
	fmt.Println(Kind[int](), Kind[MyInt](), Kind[error](), Kind[any](), Kind[string](), Kind[[]int](), Kind[time.Duration](), Kind[*int](), Kind[struct{}](), Kind[map[string]int](), Kind[func()](), Kind[fmt.Stringer]())
	fmt.Println(*Ptr(3), *Ptr("a"), Ptr(MyInt(3)) == Ptr(MyInt(3)), IsZero(0), IsZero(""), IsZero(MyInt(1)), IsZero[any](nil), IsZero[error](nil), IsZero([2]int{}), IsZero(struct{ a, b string }{}))
	fmt.Println(Result[int]{Val: 3}.Or(4), Result[int]{Err: errors.New("x")}.Or(4))
	st := (&Stack[string]{}).Push("a", "b")
	fmt.Println(st.Pop())
	fmt.Println(st.Pop())
	fmt.Println(st.Pop())
	fmt.Println(Wrap(uint8(200), 100))
	fmt.Println(Wrap(int8(100), 100))
	fmt.Println(Shr(int8(-128), 9), Shr(uint8(128), 7), Shr(-1, 70), Neg(uint8(1)), Neg(int8(-128)), Not(uint8(0)), Not(int8(0)), AddC(uint8(200)), AddC(int8(100)))
	fmt.Println(Conv[int, uint8](300), Conv[int, int8](200), Conv[uint8, int8](200), Conv[int8, int](-3), Conv[int8, uint8](-1), Div(int8(-128), -1), Div(-7, 2))
	fmt.Println(Largest(Sq{1}, Sq{3}))
	fmt.Println(Build[Conf]("hey"))
	fmt.Println(Map([]int{1, 2}, func(i int) string { return strings.Repeat("x", i) }), Reduce([]int{1, 2, 3}, "", func(a string, i int) string { return a + fmt.Sprint(i) }), Keys(map[MyInt]bool{3: true, 1: true}), Keys(IntSet{2: {}, 1: {}}))
	c1, c2 := &counter[int]{}, &counter[string]{}
	fmt.Println(c1.inc(), c1.inc(), c2.inc(), any(c1) == any(c2))
	fmt.Printf("%v %+v %T\n", Result[MyInt]{Val: 1}, Result[[]int]{}, Result[map[string]Celsius]{})
	u := uint8(7)
	e := Emb{Base: Base{1, time.Date(2024, 1, 2, 3, 4, 5, 6000, time.UTC)}, Iface: hi{"n"}, Extra: map[string]any{"b": 1.5, "a": []int{1}, "<": nil}, Raw: json.RawMessage(`{"q": 1}`), Dur: time.Second, B: []byte("hi"), U: &u, Sk: "s"}
	b, err := json.Marshal(e)
	fmt.Println(string(b), err)
	var back struct {
		Base
		Extra map[string]any
		Dur   time.Duration
		Arr   [3]int8
		B     []byte
		U     *uint8 `json:",string"`
	}
	fmt.Println(json.Unmarshal(b, &back), back.ID, back.When, back.Extra, back.Dur, back.Arr, string(back.B), *back.U)
	var e2 Emb
	fmt.Println(json.Unmarshal(b, &e2))
	b, err = json.Marshal(map[En]En{1: 2, 0: 3})
	fmt.Println(string(b), err)
	var me map[En]En
	fmt.Println(json.Unmarshal(b, &me), len(me), int(me[1]))
	b, err = json.Marshal(Result[string]{Val: "<a>\u2028", Opt: Ptr("o")})
	fmt.Println(string(b), err)
	var rs []Result[int]
	fmt.Println(json.Unmarshal([]byte(`[{"val":1},{"VAL":2,"opt":5}]`), &rs), rs[1].Val, *rs[1].Opt)
	for _, bad := range []string{`{"val":"x"}`, `{"val":1.5}`, `{"val":300}`, `{`, `[1]`, `{"val":1}x`, `nul`, `{"val":-1}`} {
		var r Result[uint8]
		err := json.Unmarshal([]byte(bad), &r)
		var ute *json.UnmarshalTypeError
		var se *json.SyntaxError
		fmt.Println(err, errors.As(err, &ute), errors.As(err, &se), r.Val)
	}
	ps := []struct {
		n string
		a int
	}{{"a", 2}, {"b", 1}, {"c", 2}, {"d", 1}}
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].a < ps[j].a })
	fmt.Println(ps)
	slices.SortStableFunc(ps, func(x, y struct {
		n string
		a int
	}) int {
		return cmp.Or(-cmp.Compare(x.a, y.a), strings.Compare(y.n, x.n))
	})
	fmt.Println(ps)
}
