// An untyped constant that meets a type parameter whose set admits a complex type. Go gives the constant the type of
// the parameter, so `var sum T = 0` declares a T and `v == 1` compares two of them, whichever type T is.
package main

import "fmt"

type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr
}

type Float interface{ ~float32 | ~float64 }

type Complex interface{ ~complex64 | ~complex128 }

type Wave complex64

type Phase complex128

type Celsius float64

type Count int32

// 1. Every numeric kind in one set, the shape of samber/lo's Sum, Product and Mean.
func sum[T Float | Integer | Complex](s []T) T {
	var sum T = 0
	for _, v := range s {
		sum += v
	}
	return sum
}

func product[T Float | Integer | Complex](s []T) T {
	if s == nil {
		return 1
	}
	var product T = 1
	for _, v := range s {
		product *= v
	}
	return product
}

func next[T Float | Integer | Complex](v T) T { return v + 1 }

func twice[T Float | Integer | Complex](v T) T { return 2*v - 1 }

func up[T Float | Integer | Complex](v T) T {
	v++
	v += 3
	v--
	return v
}

// 2. Comparisons, on either side, and switch labels.
func isZero[T Float | Integer | Complex](v T) bool { return v == 0 }

func notOne[T Complex](v T) bool { return 1 != v }

func isUnit[T Complex](v T) bool { return v == 1i }

func name[T Complex](v T) string {
	switch v {
	case 0:
		return "zero"
	case 1, -1:
		return "real unit"
	case 2i:
		return "two i"
	case 1 + 2i:
		return "one two i"
	}
	return "other"
}

func sign[T Complex](v T) string {
	switch {
	case v == 1:
		return "one"
	case v == -1i:
		return "minus i"
	}
	return "other"
}

// 3. A declaration, an assignment, a conversion, an argument, a composite literal, a channel and a map.
func add[T Complex](a, b T) T { return a + b }

func places[T Complex]() []T {
	var a, b T = 1, 2i
	c := T(3)
	d := T(0.5 + 1i)
	a = 4
	m := map[string]T{"k": 5}
	m["l"] = 6i
	ch := make(chan T, 1)
	ch <- 7
	p := struct{ v T }{v: 8}
	p.v += 0.25
	arr := [2]T{9, -10i}
	return append([]T{a, b, c, d, add(a, 1), add(2-1i, b), m["k"], m["l"], <-ch, p.v, arr[0], arr[1]}, 11, 12i)
}

func pair[T Complex]() (T, T) { return 1, -2i }

// 4. Named and folded constants. A constant with a zero imaginary part is the real number it equals.
const (
	one               = 1
	half              = 0.5
	unit              = 1i
	flat              = 3 + 0i
	big               = 1 << 40
	third             = 1.0 / 3
	corner            = third + third*1i
	tie               = 1 + 1.0/(1<<24) + 1.0/(1<<60)
	typed   complex64 = 2 - 3i
	tieHalf           = tie + 2i
)

func named[T Complex]() []T {
	return []T{one, half, unit, flat, big, third, corner, typed2[T](), tie, tieHalf, 1i * 1i, 5 - 0i, 'a', 1 << 40, (1 + 2i) * (3 - 4i), -unit}
}

func typed2[T Complex]() T { return T(typed) }

func wide[T Integer | Complex](v T) T { return v + (2 + 0i) }

func small[T ~int8 | ~complex64]() T { return 100 }

// 5. A function literal, a method of a generic type, and an interface holding the value.
type Acc[T Float | Complex] struct{ total T }

func (a *Acc[T]) Add(v T) *Acc[T] {
	if v == 0 {
		a.total = 0
		return a
	}
	a.total = a.total*2 + v/4
	return a
}

func boxed[T Complex]() any {
	f := func() T { return 1 }
	var v T = 1
	return f() == v
}

func holds[T Complex](v any) bool {
	t, ok := v.(T)
	return ok && t == 1
}

func anyOf[T Complex]() any {
	var v T = 1
	return v
}

func main() {
	fmt.Println(sum([]int{1, 2, 3}), sum([]uint8{200, 100}), sum([]float32{0.5, 1.25}), sum([]float64{}), sum([]Count{4, 5}), sum([]Celsius{1.5}))
	fmt.Println(sum([]complex64{1 + 2i, 3}), sum([]complex128{1i, 1i}), sum([]Wave{2, 1i}), sum([]Phase{0.5, 0.25i}), sum([]uintptr{7}))
	fmt.Println(product([]int8{2, 3}), product([]float64{0.5, 4}), product([]complex64{1i, 1i}), product([]complex128{2i, 3}), product([]Wave(nil)), product([]Phase{1i, 2}))
	fmt.Println(next(1), next(int16(-1)), next(uint64(9)), next(1.5), next(complex64(2i)), next(complex(1, 2)), next(Wave(1i)), next(Phase(3)))
	fmt.Println(twice(4), twice(Celsius(2.5)), twice(complex64(1+1i)), twice(complex(0, 2)), twice(Phase(1i)))
	fmt.Println(up(1), up(2.5), up(uint8(255)), up(complex64(1i)), up(complex(1, 1)), up(Wave(2)), up(Phase(-3)))

	fmt.Println(isZero(0), isZero(int64(3)), isZero(0.0), isZero(float32(1)), isZero(complex64(0)), isZero(complex(0, 1)), isZero(Wave(0)), isZero(Phase(1)))
	fmt.Println(notOne(complex64(1)), notOne(complex(1, 0)), notOne(Wave(1)), notOne(Phase(1)), notOne(complex(1, 1)))
	fmt.Println(isUnit(complex64(1i)), isUnit(complex(0, 1)), isUnit(Wave(1i)), isUnit(Phase(1i)), isUnit(Phase(1)))
	fmt.Println(name(complex64(0)), name(complex(-1, 0)), name(Wave(2i)), name(Phase(1+2i)), name(complex(3, 0)))
	fmt.Println(sign(complex64(1)), sign(complex(0, -1)), sign(Wave(-1i)), sign(Phase(2)))

	fmt.Println(places[complex64]())
	fmt.Println(places[complex128]())
	fmt.Println(places[Wave]())
	fmt.Println(places[Phase]())
	fmt.Println(pair[complex64]())
	fmt.Println(pair[Phase]())

	fmt.Println(named[complex64]())
	fmt.Println(named[complex128]())
	fmt.Println(named[Wave]())
	fmt.Println(named[Phase]())
	fmt.Println(wide(1), wide(uint8(254)), wide(complex64(1i)), wide(Phase(1i)), small[int8](), small[complex64](), small[Wave]())

	fmt.Println(new(Acc[complex128]).Add(4).Add(8i).total, new(Acc[Wave]).Add(2).total, new(Acc[float64]).Add(8).Add(0).Add(2).total)
	fmt.Println(boxed[complex64](), boxed[complex128](), boxed[Wave](), boxed[Phase]())
	fmt.Println(holds[complex128](complex(1, 0)), holds[complex128](1), holds[Phase](Phase(1)), holds[Phase](complex(1, 0)), holds[complex64](anyOf[complex64]()), holds[Wave](anyOf[complex64]()))
	fmt.Printf("%T %T %T %T\n", anyOf[complex64](), anyOf[complex128](), anyOf[Wave](), anyOf[Phase]())
}
