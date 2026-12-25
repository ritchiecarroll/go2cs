package main

import "fmt"

type G[T any] struct{ v T }
type P[K comparable, V any] struct {
	k K
	v V
}
type quad [4]int
type rows [][3]int
type lenner interface{ Len() int }
type bag [2]int

func (b bag) Len() int { return len(b) }

const N = 4

func sw1(v any) string {
	switch x := v.(type) {
	case G[[2]int]:
		return fmt.Sprint("G2 ", len(x.v))
	case G[[3]int]:
		return fmt.Sprint("G3 ", len(x.v))
	case G[int]:
		return fmt.Sprint("Gint ", x.v)
	case *G[[2]int]:
		return fmt.Sprint("*G2 ", len(x.v))
	case *G[[3]int]:
		return fmt.Sprint("*G3 ", len(x.v))
	case []G[[2]int]:
		return fmt.Sprint("[]G2 ", len(x))
	case []G[[3]int]:
		return fmt.Sprint("[]G3 ", len(x))
	case P[[2]int, [3]int]:
		return "P23"
	case P[[3]int, [2]int]:
		return "P32"
	}
	return "none"
}

func sw2(v any) string {
	switch x := v.(type) {
	case [N]int:
		return fmt.Sprint("[N]int ", x)
	case quad:
		return fmt.Sprint("quad ", x)
	case [N + 1]int:
		return fmt.Sprint("[N+1]int ", x)
	case [2]quad:
		return fmt.Sprint("[2]quad ", x)
	case [3]quad:
		return fmt.Sprint("[3]quad ", x)
	case rows:
		return fmt.Sprint("rows ", len(x))
	case [][3]int:
		return fmt.Sprint("[][3]int ", len(x))
	case [len("ab")]string:
		return fmt.Sprint("[2]string ", x)
	case bag:
		return fmt.Sprint("bag ", x)
	case [2]int:
		return fmt.Sprint("[2]int ", x)
	case nil:
		return "nil"
	default:
		return fmt.Sprintf("default %T", x)
	}
}

// A case between two lengths of one C# type.
func sw3(v any) string {
	switch x := v.(type) {
	case [2]int:
		return fmt.Sprint("two ", x)
	case fmt.Stringer:
		return "stringer"
	case any:
		return fmt.Sprintf("any %T", x)
	case [3]int:
		return fmt.Sprint("three ", x)
	}
	return "none"
}

func sw4(v any) string {
	switch x := v.(type) {
	case [][2]int:
		return fmt.Sprint("[][2]int ", len(x))
	case lenner:
		return fmt.Sprint("lenner ", x.Len())
	case []int, [][3]int:
		return fmt.Sprintf("multi %T", x)
	case [2]int, [3]int:
		return fmt.Sprintf("multi arrays %T", x)
	case *[2]int, nil:
		return fmt.Sprintf("ptr or nil %T", x)
	case [4]int:
		x[0] = 9
		return fmt.Sprint("[4]int ", x)
	}
	return "none"
}

func sw5(v any) string {
	switch v.(type) {
	case [2]int:
		return "[2]int"
	case [3]int:
		return "[3]int"
	case [][2]int, [][3]int:
		return "slices"
	case map[[2]int][3]int:
		return "map 2 3"
	case map[[3]int][2]int:
		return "map 3 2"
	case chan [2]int:
		return "chan 2"
	case <-chan [2]int:
		return "recv chan 2"
	case chan [3]int:
		return "chan 3"
	case struct{ a [2]int }:
		return "struct 2"
	case struct{ a [3]int }:
		return "struct 3"
	case [2][]int:
		return "[2][]int"
	case [3][]int:
		return "[3][]int"
	case []*[2]int:
		return "[]*[2]int"
	case []*[3]int:
		return "[]*[3]int"
	}
	return "none"
}

func gsw[T any](v any) string {
	switch x := v.(type) {
	case T:
		return fmt.Sprintf("T %v", x)
	case [4]int:
		return fmt.Sprint("[4]int ", x)
	case [3]int:
		return fmt.Sprint("[3]int ", x)
	}
	return "none"
}

func ghold[T any](v any) string {
	switch v.(type) {
	case G[T]:
		return "G[T]"
	case []T:
		return "[]T"
	case *T:
		return "*T"
	case map[string]T:
		return "map[string]T"
	}
	return "none"
}

func gassert[T any](v any) (bool, bool, bool) {
	_, a := v.(G[T])
	_, b := v.([]T)
	_, c := v.(*T)
	return a, b, c
}

func main() {
	g2 := G[[2]int]{}
	g3 := G[[3]int]{v: [3]int{1}}
	for _, v := range []any{g2, g3, G[[2]int]{v: [2]int{1}}, G[int]{5}, &g2, &g3, []G[[2]int]{{}}, []G[[3]int]{{}}, []G[[3]int]{},
		P[[2]int, [3]int]{}, P[[3]int, [2]int]{}, P[[3]int, [2]int]{k: [3]int{1}, v: [2]int{1}}} {
		fmt.Println(sw1(v))
	}
	_, a := any(g3).(G[[3]int])
	_, b := any(g3).(G[[2]int])
	_, c := any(g2).(G[[2]int])
	_, d := any(g2).(G[[3]int])
	fmt.Println("G assert", a, b, c, d)

	for _, v := range []any{[4]int{1}, quad{2}, [5]int{3}, [2]quad{}, [3]quad{}, rows{{1}}, [][3]int{{1}}, [2]string{"a"}, bag{1, 2}, [2]int{1, 2},
		nil, [3]int{}, [6]int{}, [4]quad{}, [3]string{}} {
		fmt.Println(sw2(v))
	}
	for _, v := range []any{[2]int{1}, [3]int{1}, bag{}, 5} {
		fmt.Println(sw3(v))
	}
	for _, v := range []any{[][2]int{{1}}, bag{}, []int{1}, [][3]int{{1}}, [2]int{}, [3]int{}, &[2]int{}, nil, [4]int{}, &[3]int{}, [][4]int{{1}}} {
		fmt.Println(sw4(v))
	}
	var ro <-chan [2]int = make(chan [2]int)
	for _, v := range []any{[2]int{}, [3]int{}, [][2]int{{}}, [][3]int{{}}, [][4]int{{}}, map[[2]int][3]int{{}: {}}, map[[3]int][2]int{{}: {}},
		make(chan [2]int), ro, make(chan [3]int), struct{ a [2]int }{}, struct{ a [3]int }{}, [2][]int{}, [3][]int{},
		[]*[2]int{{}}, []*[3]int{{}}, [4]int{}} {
		fmt.Println(sw5(v))
	}
	fmt.Println(gsw[[3]int]([3]int{1}), gsw[[3]int]([4]int{1}), gsw[[4]int]([4]int{1}), gsw[[4]int]([3]int{1}), gsw[int]([3]int{1}), gsw[quad](quad{}),
		gsw[quad]([4]int{}))
	p3 := &[3]int{}
	fmt.Println(ghold[[3]int](G[[3]int]{v: [3]int{}}), ghold[[3]int]([][3]int{{}}), ghold[[3]int](p3), ghold[[3]int](map[string][3]int{"a": {}}),
		ghold[[2]int](G[[3]int]{v: [3]int{}}), ghold[[2]int]([][3]int{{}}), ghold[[2]int](p3), ghold[[2]int](map[string][3]int{"a": {}}))
	fmt.Println(gassert[[3]int](G[[3]int]{v: [3]int{}}))
	fmt.Println(gassert[[3]int]([][3]int{{}}))
	fmt.Println(gassert[[3]int](p3))
	fmt.Println(gassert[[2]int]([][3]int{{}}))
	fmt.Println(gassert[[2]int](p3))
	fmt.Println(gassert[[3]int]([][3]int{}))
	fmt.Println(gassert[[3]int]((*[3]int)(nil)))
}
