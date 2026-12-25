package gen

import "fmt"

type Action[T any] struct{ F func(T) }
type Func[A, B any] func(A) B
type Tuple[A, B any] struct {
	X A
	Y B
}
type Lazy[T any] func() T
type Span[T any] []T
type Nullable[T any] struct{ v *T }
type Exception[T any] struct{ V T }
type Comparison[T any] func(a, b T) int
type IEquatable[T any] interface{ Equals(T) bool }
type Num int

func (f Func[A, B]) Invoke(a A) B          { return f(a) }
func (f Func[A, B]) Method() string        { return "generic method" }
func (l Lazy[T]) Invoke() T                { return l() }
func (l Lazy[T]) Equals(o int) bool        { return o == 1 }
func (e Exception[T]) Error() string       { return fmt.Sprint("gen ", e.V) }
func (n Num) Equals(o Num) bool            { return n == o }
func (s Span[T]) Map(f func(T) T) Span[T]  { r := Span[T]{}; for _, x := range s { r = append(r, f(x)) }; return r }
func same[T IEquatable[T]](a, b T) bool    { return a.Equals(b) }


func Safe[T any](f func() T) (r T, err error) {
	defer func() {
		if x := recover(); x != nil {
			err = Exception[string]{fmt.Sprint(x)}
		}
	}()
	return f(), nil
}

func Run() {
	f := Func[int, string](func(i int) string { return fmt.Sprint("<", i, ">") })
	fmt.Println(f.Invoke(1), f.Method(), Func[int, string].Invoke(f, 4))
	Action[int]{func(i int) { fmt.Println("act", i) }}.F(5)
	fmt.Println(Tuple[int, string]{1, "a"}, Lazy[int](func() int { return 6 }).Invoke(), Lazy[int](nil).Equals(1), same(Num(1), Num(1)))
	fmt.Println(Span[int]{1, 2}.Map(func(i int) int { return i * i }), Nullable[int]{}.v == nil)
	fmt.Println(Safe(func() int { panic("g") }))
	fmt.Println(Safe(func() string { return "fine" }))
	fmt.Println(Comparison[int](func(a, b int) int { return a - b })(5, 3))
	fmt.Printf("%T %T\n", f, Exception[int]{1})
}
