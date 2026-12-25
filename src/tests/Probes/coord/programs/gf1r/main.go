// A type declared in a generic function is a type of its own for each instantiation: %T, ==, a map key, an assertion
// and a type switch across two instantiations, reflect.
package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
)

// a struct that names T, one that does not, a number, a string
func mkStruct[T any](v T) any {
	type local struct{ v T }
	return local{v}
}

func mkFixed[T any]() any {
	type fixed struct{ N int }
	return fixed{1}
}

func mkNum[T any](n int) any {
	type num int
	return num(n)
}

func mkStr[T, U any]() any {
	type name string
	return name("s")
}

// the assertion and the switch are made inside the instantiation
func probe[T any](x any) (made any, isNum bool, kind string) {
	type num int
	type rec struct{ a, b T }
	_, isNum = x.(num)
	switch x.(type) {
	case num:
		kind = "num"
	case rec:
		kind = "rec"
	case *num:
		kind = "*num"
	case []num:
		kind = "[]num"
	case nil:
		kind = "nil"
	default:
		kind = "other"
	}
	return num(7), isNum, kind
}

func mkRec[T any](a, b T) any {
	type rec struct{ a, b T }
	return rec{a, b}
}

// the same instantiation reached another way
func outer[U any](n int) any { return mkNum[U](n) }

type Box[T any] struct{ v T }

func (b Box[T]) local() any {
	type inBox struct{ v T }
	return inBox{b.v}
}

func (b Box[T]) fixed() any {
	type inBoxFixed int
	return inBoxFixed(3)
}

// two blocks of one function declare the same name
func blocks[T any](first bool) any {
	if first {
		type t int
		return t(1)
	}
	type t string
	return t("1")
}

// a closure in a generic function declares a type
func inClosure[T any]() any {
	f := func() any {
		type deep struct{ n int }
		return deep{2}
	}
	return f()
}

// a plain function, for comparison
func plain() any {
	type num int
	return num(7)
}

type Exported[T any] struct{ V T }

func jsonOf[T any](v T) string {
	type Rec struct {
		V    T   `json:"v"`
		N    int `json:"n,omitempty"`
		Skip int `json:"-"`
	}
	b, err := json.Marshal(Rec{V: v, N: 2, Skip: 9})
	var back Rec
	err2 := json.Unmarshal(b, &back)
	return fmt.Sprint(string(b), err, err2, back.N, reflect.TypeOf(back).NumField())
}

func main() {
	fmt.Printf("01 %T %T %T %T\n", mkStruct(1), mkStruct("s"), mkStruct([]int{1}), mkStruct(struct{ a int }{1}))
	fmt.Printf("02 %T %T %T %T\n", mkFixed[int](), mkFixed[string](), mkNum[int](1), mkNum[map[string][]bool](1))
	fmt.Printf("03 %T %T %T\n", mkStr[int, string](), mkStr[string, int](), plain())
	fmt.Printf("04 %v %+v %#v\n", mkStruct(1), mkStruct("s"), mkStruct(2.5))
	fmt.Printf("05 %v %+v %#v %d\n", mkFixed[int](), mkFixed[bool](), mkFixed[string](), mkNum[int8](5))

	fmt.Println("06 same instantiation", mkNum[int](1) == mkNum[int](1), mkFixed[int]() == mkFixed[int](), mkStruct(1) == mkStruct(1))
	fmt.Println("07 two instantiations", mkNum[int](1) == mkNum[string](1), mkFixed[int]() == mkFixed[string](), mkStr[int, string]() == mkStr[string, int]())
	fmt.Println("08 against the plain one", mkNum[int](7) == plain(), mkNum[int](7) == any(7), outer[int](4) == mkNum[int](4), outer[string](4) == mkNum[int](4))

	m := map[any]int{}
	for _, k := range []any{mkNum[int](1), mkNum[string](1), mkNum[int](1), mkFixed[int](), mkFixed[bool](), mkFixed[int](), plain(), 1, mkStruct(1), mkStruct(int8(1)), mkStruct(1)} {
		m[k]++
	}
	counts := []int{}
	for _, c := range m {
		counts = append(counts, c)
	}
	sort.Ints(counts)
	fmt.Println("09 map keys", len(m), counts, m[mkNum[int](1)], m[mkNum[bool](1)], m[mkFixed[int]()])

	vInt, _, _ := probe[int](nil)
	vStr, _, _ := probe[string](nil)
	_, a1, k1 := probe[int](vInt)
	_, a2, k2 := probe[string](vInt)
	_, a3, k3 := probe[string](vStr)
	_, a4, k4 := probe[int](plain())
	fmt.Println("10 assertion", a1, a2, a3, a4, k1, k2, k3, k4)
	_, _, k5 := probe[int](mkRec(1, 2))
	_, _, k6 := probe[string](mkRec(1, 2))
	_, _, k7 := probe[int](nil)
	_, _, k8 := probe[int](7)
	fmt.Println("11 switch", k5, k6, k7, k8, mkRec(1, 2) == mkRec(1, 2), mkRec(1, 2) == mkRec(2, 1))

	ti, ts := reflect.TypeOf(mkNum[int](1)), reflect.TypeOf(mkNum[string](1))
	fmt.Println("12 reflect", ti == ts, ti == reflect.TypeOf(mkNum[int](9)), ti.Name(), ts.Name(), ti.String(), ti.Kind(), ti.PkgPath(), ti.Size())
	tf := reflect.TypeOf(mkFixed[float64]())
	tl := reflect.TypeOf(mkStruct(uint8(1)))
	fmt.Println("13 reflect", tf.Name(), tf.NumField(), tf.Field(0).Name, tl.Name(), tl.Field(0).Type, tl.Size(), tl.Comparable(), tf.ConvertibleTo(reflect.TypeOf(mkFixed[int]())))
	fmt.Println("14 reflect convert", reflect.ValueOf(mkNum[int](5)).Convert(ts).Interface() == mkNum[string](5), reflect.ValueOf(mkNum[int](5)).Int(), reflect.New(ti).Elem().Interface() == mkNum[int](0))

	fmt.Printf("15 %T %T %T %T\n", Box[int]{1}.local(), Box[string]{"s"}.local(), Box[int]{}.fixed(), Box[bool]{}.fixed())
	fmt.Println("16 methods", Box[int]{1}.local() == Box[int]{1}.local(), Box[int]{}.fixed() == Box[bool]{}.fixed(), Box[int]{}.fixed() == Box[int]{}.fixed())
	fmt.Printf("17 %T %T %T %T %v\n", blocks[int](true), blocks[int](false), blocks[string](true), inClosure[int](), blocks[int](true) == blocks[string](true))
	fmt.Println("18 closure", inClosure[int]() == inClosure[int](), inClosure[int]() == inClosure[string]())
	fmt.Println("19 json", jsonOf(1), jsonOf("s"), jsonOf([]int{1}), jsonOf(Exported[bool]{true}))
}
