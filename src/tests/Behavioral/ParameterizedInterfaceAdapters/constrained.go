package main

import "fmt"

// Arguments and parameters with constraints: a generic type that C# checks an argument of, a constraint with a method, and
// more parameters than most types have.

type digits interface{ ~int | ~float64 }

type sum[N digits] struct{ n N }

func (s sum[N]) Total() N { return s.n }

type list[N digits] []N

type holder[N digits] struct{ l list[N] }

func (h holder[N]) List() list[N] { return h.l }

func (h *holder[N]) Add(n N) { h.l = append(h.l, n) }

type lister[K, L any] interface{ List() L }

type adder[K, N any] interface {
	Add(N)
	List() list[int]
}

type totaler[K, N any] interface{ Total() N }

func holderOf[K any, N digits](n N) lister[K, list[N]] { return holder[N]{list[N]{n}} }
func holderInt[K any]() lister[K, list[int]]           { return holder[int]{list[int]{4}} }
func adderInt[K any]() adder[K, int]                   { return &holder[int]{} }
func sumOf[K any, N digits](n N) totaler[K, N]         { return sum[N]{n} }

type sizer interface{ Size() int }

type byPointer struct{ n int }

func (b *byPointer) Size() int { return b.n }

type byValue int

func (b byValue) Size() int { return int(b) }

type sized[T sizer] struct{ v T }

func (s sized[T]) Name() string { return fmt.Sprint("sized ", s.v.Size()) }

type sizedPtr[T sizer] struct{ v T }

func (s *sizedPtr[T]) Name() string { return fmt.Sprint("sized pointer ", s.v.Size()) }

func sizedPointer[T any]() Option[T]           { return sized[*byPointer]{&byPointer{1}} }
func sizedValue[T any]() Option[T]             { return &sizedPtr[byValue]{2} }
func sizedOf[T any, S sizer](s S) Option[T]    { return sized[S]{s} }
func sizedPtrOf[T any, S sizer](s S) Option[T] { return &sizedPtr[S]{s} }

type Sized[T sizer] interface{ Name() string }

type SizedGet[T sizer, V any] interface{ Get() V }

type none struct{}

func (none) Name() string { return "none" }
func (none) Get() int     { return 5 }

func ofSized[T sizer]() Sized[T]            { return none{} }
func ofSizedGet[T sizer]() SizedGet[T, int] { return none{} }

func withSizer[T sizer](v T) any {
	type getter[E any] interface{ Get() E }
	type wrap[K any] struct{ base[K] }
	var g getter[int] = unit{7}
	var k keyed[string] = wrap[string]{base[string]{"k"}}
	fmt.Println(g.Get(), k.Key(), v.Size())

	return []getter[int]{g}
}

type nine[A, B, C, D, E, F, G, H, I any] interface{ Name() string }

type nineGet[A, B, C, D, E, F, G, H, V any] interface{ Get() V }

func ofNine[A, B, C, D, E, F, G, H, I any]() nine[A, B, C, D, E, F, G, H, I] { return none{} }

func ofNineGet[A, B, C, D, E, F, G, H any]() nineGet[A, B, C, D, E, F, G, H, int] { return none{} }

func constrained() {
	fmt.Println(holderOf[string](1.5).List(), holderInt[string]().List(), sumOf[bool](2).Total())
	fmt.Printf("%T %T\n", holderOf[string](1.5), holderOf[string](1.5).List())
	a := adderInt[bool]()
	a.Add(3)
	a.Add(4)
	fmt.Println(a.List(), a.(lister[string, list[int]]).List())

	fmt.Println(sizedPointer[int]().Name(), sizedValue[string]().Name(), sizedOf[int](byValue(3)).Name(), sizedPtrOf[int](&byPointer{4}).Name())
	fmt.Printf("%T %T\n", sizedPointer[int](), sizedPtrOf[int](byValue(5)))
	fmt.Println(ofSized[*byPointer]().Name(), ofSized[byValue]().Name(), ofSizedGet[byValue]().Get())
	x, y := withSizer(&byPointer{1}), withSizer(byValue(2))
	fmt.Printf("%T %T\n", x, y)

	fmt.Println(ofNine[int, int, int, int, int, int, int, int, int]().Name(), ofNineGet[int, int, int, int, int, int, int, int]().Get())
}
