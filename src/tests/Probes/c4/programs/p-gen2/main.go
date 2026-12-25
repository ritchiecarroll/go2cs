package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"iter"
	"maps"
	"math"
	"slices"
	"sort"
	"strings"
	"sync"
)

func T1[T any]() string { var z T; return fmt.Sprintf("%T", z) }
func Is[T any](v any) bool { _, ok := v.(T); return ok }

type Box[T any] struct{ V T }
type Named[T any] struct {
	Box[T]
	Name string
}
type Opt[T any] func(*T)
type Pt struct{ X, Y int }
type Num interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}
type UInt interface{ ~uint8 | ~uint16 | ~uint32 | ~uint64 }
type SInt interface{ ~int8 | ~int16 | ~int32 | ~int64 }

func (b Box[T]) Get() T    { return b.V }
func (b *Box[T]) Set(v T)  { b.V = v }
func (b Box[T]) Type() string { return fmt.Sprintf("%T", b.V) }

func Mean[T Num](xs []T) float64 {
	var s T
	for _, x := range xs {
		s += x
	}
	return float64(s) / float64(len(xs))
}
func Lerp[T ~float32 | ~float64](a, b, t T) T { return a + (b-a)*t }
func Clamp[T cmp.Ordered](v, lo, hi T) T        { return max(lo, min(v, hi)) }
func Abs[T Num](x T) T {
	if x < 0 {
		return -x
	}
	return x
}
func Hash[T UInt](x T) T          { x ^= x >> 3; x *= 37; x ^= x << 5; return ^x + 1 }
func Bits[T UInt](x T) (n int)    { for ; x != 0; x >>= 1 { n += int(x & 1) }; return }
func Inc[T Num](p *T, n T)        { *p += n; *p++ }
func Rot[T UInt](x T, k int) T    { return x<<k | x>>(8-k) }
func Half[T SInt](x T) (T, T, T)  { return x / 2, x >> 1, x % 2 }
func MaxOf[T UInt]() T            { return ^T(0) }
func ConstAdd[T Num](x T) T       { return x + 100 }
func Cmp[T Num](x T) (bool, bool) { return x > 100, x+100 > x }
func FromF[T Num](f float64) T    { return T(f) }
func ToAny[T Num](x T) []any      { return []any{x, x + 1, -x, x * 2, T(3), x == 0} }
func DivC[T Num](x T) T           { return x / 3 }
func Swap[T any](a, b *T)         { *a, *b = *b, *a }


func Filter[T any](s iter.Seq[T], f func(T) bool) iter.Seq[T] {
	return func(y func(T) bool) {
		for v := range s {
			if f(v) && !y(v) {
				return
			}
		}
	}
}
func MapSeq[A, B any](s iter.Seq[A], f func(A) B) iter.Seq[B] {
	return func(y func(B) bool) {
		s(func(a A) bool { return y(f(a)) })
	}
}
func Take[T any](s iter.Seq[T], n int) iter.Seq[T] {
	return func(y func(T) bool) {
		if n <= 0 {
			return
		}
		i := 0
		for v := range s {
			if !y(v) {
				return
			}
			if i++; i >= n {
				return
			}
		}
	}
}
func Nat() iter.Seq[int] { return func(y func(int) bool) { for i := 0; y(i); i++ {} } }

type Heap[T any] struct {
	d    []T
	less func(a, b T) bool
}

func (h *Heap[T]) Push(v T) {
	h.d = append(h.d, v)
	i := len(h.d) - 1
	for i > 0 {
		p := (i - 1) / 2
		if !h.less(h.d[i], h.d[p]) {
			break
		}
		h.d[i], h.d[p] = h.d[p], h.d[i]
		i = p
	}
}
func (h *Heap[T]) Pop() (r T, ok bool) {
	if len(h.d) == 0 {
		return
	}
	r = h.d[0]
	n := len(h.d) - 1
	h.d[0] = h.d[n]
	h.d = h.d[:n]
	i := 0
	for {
		c := 2*i + 1
		if c >= n {
			break
		}
		if c+1 < n && h.less(h.d[c+1], h.d[c]) {
			c++
		}
		if !h.less(h.d[c], h.d[i]) {
			break
		}
		h.d[i], h.d[c] = h.d[c], h.d[i]
		i = c
	}
	return r, true
}

type SafeMap[K comparable, V any] struct {
	mu sync.RWMutex
	m  map[K]V
}

func (s *SafeMap[K, V]) Update(k K, f func(V, bool) V) V {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = make(map[K]V)
	}
	old, ok := s.m[k]
	s.m[k] = f(old, ok)
	return s.m[k]
}

type Result[T any] struct {
	Val T     `json:"val"`
	Err error `json:"-"`
}

func Try[T any](f func() T) (r Result[T]) {
	defer func() {
		if e := recover(); e != nil {
			if er, ok := e.(error); ok {
				r.Err = er
			} else {
				r.Err = fmt.Errorf("%v", e)
			}
		}
	}()
	return Result[T]{Val: f()}
}

type Visitor[R any] interface {
	VisitA(int) R
	VisitB(string) R
}
type sv struct{}

func (sv) VisitA(i int) string    { return fmt.Sprint("A", i) }
func (sv) VisitB(s string) string { return "B" + s }
func Accept[R any](v Visitor[R]) []R { return []R{v.VisitA(1), v.VisitB("x")} }

type Enum interface{ ~int; String() string }
type Col int

func (c Col) String() string { return [...]string{"R", "G"}[c] }
func EnumNames[E Enum](es ...E) string {
	var sb strings.Builder
	for _, e := range es {
		sb.WriteString(e.String())
		fmt.Fprintf(&sb, "%d", int(e))
		fmt.Fprintf(&sb, "%v", e)
	}
	return sb.String()
}

type Cons[T any] struct {
	Head T
	Tail *Cons[T]
}

func FromSlice[T any](s []T) *Cons[T] {
	if len(s) == 0 {
		return nil
	}
	return &Cons[T]{s[0], FromSlice(s[1:])}
}
func (c *Cons[T]) Len() int {
	if c == nil {
		return 0
	}
	return 1 + c.Tail.Len()
}

type Getter[T any] interface{ Get() T }
type Pred[T any] func(T) bool

func (p Pred[T]) Not() Pred[T] { return func(v T) bool { return !p(v) } }

type Sl[T cmp.Ordered] []T

func (s Sl[T]) Len() int           { return len(s) }
func (s Sl[T]) Less(i, j int) bool { return s[i] < s[j] }
func (s Sl[T]) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }

func typeSw[T any](v T) string {
	switch any(v).(type) {
	case Box[int]:
		return "Box[int]"
	case Box[string]:
		return "Box[string]"
	case Box[T]:
		return "Box[T]"
	case Box[[2]int]:
		return "Box[[2]int]"
	case map[string]T:
		return "map"
	case Pt:
		return "Pt"
	case *T:
		return "*T"
	}
	return "none"
}
func Counter[T any]() func() int { n := 0; return func() int { n++; return n } }
func Group[K comparable, V any](s []V, f func(V) K) map[K][]V {
	m := map[K][]V{}
	for _, v := range s {
		m[f(v)] = append(m[f(v)], v)
	}
	return m
}

func main() {
	fmt.Println(T1[Box[int]](), T1[Box[Box[string]]](), T1[Named[Pt]](), T1[map[string]Box[[]int]](), T1[Opt[Pt]](), T1[Cons[int]](), T1[Box[any]](), T1[Box[error]](), T1[Box[func(int) string]](), T1[Box[struct{}]](), T1[Box[[2]int]](), T1[[2]Box[int]](), T1[Box[map[Pt]*Pt]](), T1[Sl[uint8]](), T1[Box[rune]](), T1[Box[byte]](), T1[Box[*int]]())
	fmt.Println(Is[Box[int]](Box[int]{}), Is[Box[int]](Box[int64]{}), Is[Box[any]](Box[int]{}), Is[Getter[int]](Box[int]{}), Is[Getter[string]](Box[int]{}), Is[Getter[int]](Named[int]{}), Is[interface{ Set(int) }](Box[int]{}), Is[interface{ Set(int) }](&Box[int]{}), Is[interface{ Set(int) }](&Named[int]{}), Is[Box[[2]int]](Box[[3]int]{}))
	fmt.Println(Mean([]int8{100, 100}), Mean([]float32{0.1, 0.2}), Mean([]uint8{255, 1}), Mean[int](nil))
	fmt.Println(Lerp(1.0, 2, 0.1), Lerp[float32](1, 2, 0.1), Clamp(5, 1, 3), Clamp("m", "a", "f"), Clamp(math.NaN(), 0, 1), Abs(int8(-128)), Abs(-2.5), Abs(uint8(200)), Abs(math.Copysign(0, -1)))
	fmt.Println(Hash(uint8(200)), Hash(uint16(200)), Hash(uint32(1<<31)), Hash(uint64(1<<63)), Bits(uint8(255)), Bits(uint64(math.MaxUint64)), Rot(uint8(0x81), 1), Rot(uint16(0x81), 1))
	var i8 int8 = 126
	Inc(&i8, 1)
	var f3 float32 = 0.1
	Inc(&f3, 0.2)
	fmt.Println(i8, f3, MaxOf[uint8](), MaxOf[uint16](), MaxOf[uint32](), MaxOf[uint64]())
	fmt.Println(Half(int8(-128)))
	fmt.Println(ConstAdd(int8(100)), ConstAdd(uint8(200)), ConstAdd(0.5), DivC(uint8(200)), DivC(int8(-100)), DivC(float32(1)))
	h1, h2, h3 := Half(int64(-5))
	fmt.Println(h1, h2, h3)
	c1, c2 := Cmp(uint8(200))
	c3, c4 := Cmp(int8(100))
	fmt.Println(c1, c2, c3, c4, FromF[int8](-3.7), FromF[uint8](3.7), FromF[float32](0.1))
	for _, l := range [][]any{ToAny(int8(127)), ToAny(uint8(255)), ToAny(uint16(1)), ToAny(uint32(1)), ToAny(float32(0.1)), ToAny(int16(-32768))} {
		for _, x := range l {
			fmt.Printf("%T(%v) ", x, x)
		}
	}
	fmt.Println()
	fmt.Println(slices.Collect(Take(MapSeq(Filter(Nat(), func(i int) bool { return i%3 == 0 }), func(i int) string { return fmt.Sprint(i * i) }), 4)))
	h := Heap[Pt]{less: func(a, b Pt) bool { return a.X*a.Y < b.X*b.Y }}
	for i := range 7 {
		h.Push(Pt{i * 5 % 7, 2})
	}
	for v, ok := h.Pop(); ok; v, ok = h.Pop() {
		fmt.Print(v, " ")
	}
	fmt.Println()
	sm := &SafeMap[string, []int]{}
	sm.Update("a", func(o []int, ok bool) []int { return append(o, 1) })
	fmt.Println(sm.Update("a", func(o []int, ok bool) []int { fmt.Print(ok); return append(o, 2) }))
	r := Try(func() int { var a []int; return a[3] })
	fmt.Println(r.Val, r.Err, Try(func() string { panic("s") }).Err, Try(func() Pt { return Pt{1, 2} }))
	b, _ := json.Marshal([]any{Result[[]Pt]{Val: []Pt{{1, 2}}}, Named[*int]{Name: "n"}, Box[Box[string]]{Box[string]{"q"}}})
	fmt.Println(string(b))
	var nb Named[map[string]int]
	fmt.Println(json.Unmarshal([]byte(`{"V":{"a":1},"Name":"z"}`), &nb), nb, nb.Get()["a"], nb.Type())
	fmt.Println(Accept[string](sv{}), EnumNames(Col(0), Col(1)), FromSlice([]string{"a", "b"}).Len(), FromSlice([]string{"a", "b"}).Tail.Head)
	even := Pred[int](func(i int) bool { return i%2 == 0 })
	fmt.Println(even(2), even.Not()(2), even.Not().Not()(2))
	sl := Sl[string]{"c", "a", "b"}
	sort.Sort(sl)
	fmt.Println(sl, sort.IsSorted(sort.Reverse(sl)))
	fmt.Println(typeSw(Box[int]{}), typeSw(Box[string]{}), typeSw(Box[[2]int]{}), typeSw(Box[[3]int]{}), typeSw(Pt{}), typeSw(1), typeSw(map[string]int{}))
	ct1, ct2 := Counter[int](), Counter[int]()
	ct1()
	fmt.Println(ct1(), ct2())
	g := Group([]string{"a", "bb", "c", "dd"}, func(s string) int { return len(s) })
	fmt.Println(g, slices.Sorted(maps.Keys(g)))
	x, y := Pt{1, 2}, Pt{3, 4}
	Swap(&x, &y)
	s := []int{1, 2}
	Swap(&s[0], &s[1])
	fmt.Println(x, y, s, any(Box[int]{1}) == any(Box[int]{1}), any(Box[int]{1}) == any(Box[int8]{1}), Box[any]{1} == Box[any]{int8(1)}, Box[float64]{math.NaN()} == Box[float64]{math.NaN()})
	mb := map[Box[float64]]int{{math.NaN()}: 1}
	mb[Box[float64]{math.NaN()}]++
	ma := map[any]int{Box[int]{1}: 1, Box[int8]{1}: 2, Box[string]{"1"}: 3, 1: 4}
	fmt.Println(len(mb), len(ma), ma[Box[int8]{1}], ma[Box[int]{1}])
	fmt.Println(slices.MinFunc([]Pt{{3, 1}, {1, 2}, {1, 1}}, func(a, b Pt) int { return cmp.Compare(a.X, b.X) }), slices.Equal([]float64{math.NaN()}, []float64{math.NaN()}), slices.Contains([]any{1, "a"}, any("a")), slices.IndexFunc([]int{1, 2}, func(i int) bool { return i > 5 }))
	fmt.Println(cmp.Compare(math.NaN(), 1), cmp.Less(math.NaN(), math.Inf(-1)), cmp.Compare(math.Copysign(0, -1), 0), errors.Is(Try(func() any { panic(errors.ErrUnsupported) }).Err, errors.ErrUnsupported))
}
