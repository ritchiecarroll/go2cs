// Empty arrays of unnamed arrays: what reflect, interfaces and maps tell apart (J252).
package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

func run(label string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(label, "| STOPPED:", r)
		}
	}()
	f()
}

type holder struct {
	A [0][2]int
	B [0][3]int
	C [2][0][2]int
	D [2][0][3]int
}

type E2 [2]int

func typeOf[T any]() reflect.Type { return reflect.TypeFor[T]() }

func which(v any) string {
	switch v.(type) {
	case [0][3]int:
		return "[0][3]int"
	case [0][2]int:
		return "[0][2]int"
	case [2][0][3]int:
		return "[2][0][3]int"
	case [2][0][2]int:
		return "[2][0][2]int"
	case [3][0][2]int:
		return "[3][0][2]int"
	case [0][0]int:
		return "[0][0]int"
	}
	return "other"
}

func main() {
	a02, a03 := [0][2]int{}, [0][3]int{}
	b202, b203, b302 := [2][0][2]int{}, [2][0][3]int{}, [3][0][2]int{}
	run("01", func() { fmt.Println("01 Len", reflect.TypeOf(a02).Len(), reflect.TypeOf(a03).Len()) })
	run("02", func() {
		fmt.Println("02 Len", reflect.TypeOf(b202).Len(), reflect.TypeOf(b203).Len(), reflect.TypeOf(b302).Len())
	})
	run("03", func() { fmt.Println("03 String", reflect.TypeOf(a02).String(), reflect.TypeOf(a03).String()) })
	run("04", func() {
		fmt.Println("04 String", reflect.TypeOf(b202).String(), reflect.TypeOf(b203).String(), reflect.TypeOf(b302).String())
	})
	run("05", func() { fmt.Printf("05 %%T %T %T %T %T %T\n", a02, a03, b202, b203, b302) })
	run("06", func() {
		fmt.Println("06 type ==", reflect.TypeOf(a02) == reflect.TypeOf(a03), reflect.TypeOf(a02) == reflect.TypeOf([0][2]int{}))
	})
	run("07", func() {
		fmt.Println("07 type ==", reflect.TypeOf(b202) == reflect.TypeOf(b203), reflect.TypeOf(b202) == reflect.TypeOf(b302), reflect.TypeOf(b202) == reflect.TypeOf([2][0][2]int{}))
	})
	run("08", func() {
		m := map[reflect.Type]string{}
		m[reflect.TypeOf(a02)] = "a02"
		m[reflect.TypeOf(a03)] = "a03"
		m[reflect.TypeOf(b202)] = "b202"
		m[reflect.TypeOf(b203)] = "b203"
		m[reflect.TypeOf(b302)] = "b302"
		fmt.Println("08 map of types", len(m), m[reflect.TypeOf(a02)], m[reflect.TypeOf(a03)], m[reflect.TypeOf(b202)], m[reflect.TypeOf(b203)], m[reflect.TypeOf(b302)])
	})
	run("09", func() {
		fmt.Println("09 any ==", any(a02) == any(a03), any(a02) == any([0][2]int{}), any(b202) == any(b203), any(b202) == any(b302), any(b202) == any([2][0][2]int{}))
	})
	run("10", func() {
		m := map[any]string{}
		m[a02] = "a02"
		m[a03] = "a03"
		m[b202] = "b202"
		m[b203] = "b203"
		m[b302] = "b302"
		fmt.Println("10 map of any", len(m), m[a02], m[a03], m[b202], m[b203], m[b302])
	})
	run("11", func() {
		fmt.Println("11 switch", which(a02), which(a03), which(b202), which(b203), which(b302), which([0][0]int{}))
	})
	run("12", func() {
		_, ok1 := any(a02).([0][3]int)
		_, ok2 := any(a02).([0][2]int)
		_, ok3 := any(b202).([2][0][3]int)
		_, ok4 := any(b202).([2][0][2]int)
		fmt.Println("12 assert", ok1, ok2, ok3, ok4)
	})
	run("13", func() {
		fmt.Println("13 DeepEqual", reflect.DeepEqual(a02, a03), reflect.DeepEqual(a02, [0][2]int{}), reflect.DeepEqual(b202, b203), reflect.DeepEqual(b202, [2][0][2]int{}))
	})
	run("14", func() { fmt.Println("14 Elem", reflect.TypeOf(a02).Elem().String(), reflect.TypeOf(a02).Elem().Len()) })
	run("15", func() {
		fmt.Println("15 Elem", reflect.TypeOf(b202).Elem().String(), reflect.TypeOf(b202).Elem().Len())
	})
	run("16", func() {
		fmt.Println("16 Elem Elem", reflect.TypeOf(b203).Elem().Elem().String(), reflect.TypeOf(b203).Elem().Elem().Len())
	})
	run("17", func() {
		fmt.Println("17 ArrayOf", reflect.ArrayOf(0, reflect.TypeOf([2]int{})) == reflect.TypeOf(a02), reflect.ArrayOf(0, reflect.TypeOf([2]int{})) == reflect.TypeOf(a03), reflect.ArrayOf(0, reflect.TypeOf([2]int{})).String())
	})
	run("18", func() {
		fmt.Println("18 Size", reflect.TypeOf(a02).Size(), reflect.TypeOf(b203).Size(), unsafe.Sizeof(a02), unsafe.Sizeof(b203))
	})
	run("19", func() {
		fmt.Println("19 Value", reflect.ValueOf(a02).Len(), reflect.ValueOf(b203).Len(), reflect.ValueOf(b203).Index(1).Len(), reflect.ValueOf(b203).Index(1).Type().String())
	})
	run("20", func() {
		fmt.Println("20 Zero New", reflect.Zero(reflect.TypeOf(a03)).Len(), reflect.New(reflect.TypeOf(b302)).Elem().Len(), reflect.New(reflect.TypeOf(a02)).Type().String())
	})
	run("21", func() {
		fmt.Println("21 TypeFor", typeOf[[0][2]int]().String(), typeOf[[0][3]int]().String(), typeOf[[0][2]int]() == typeOf[[0][3]int](), typeOf[[0][2]int]().Len())
	})
	run("22", func() {
		fmt.Println("22 TypeFor", typeOf[[2][0][2]int]().String(), typeOf[[2][0][3]int]().String(), typeOf[[2][0][2]int]() == typeOf[[2][0][3]int](), typeOf[[2][0][3]int]().Len())
	})
	run("23", func() {
		t := reflect.TypeOf(holder{})
		fmt.Println("23 fields", t.Field(0).Type.String(), t.Field(1).Type.String(), t.Field(2).Type.String(), t.Field(3).Type.String(), t.Field(0).Type == t.Field(1).Type, t.Field(2).Type == t.Field(3).Type)
	})
	run("24", func() {
		t := reflect.TypeOf(holder{})
		fmt.Println("24 fields Len", t.Field(0).Type.Len(), t.Field(1).Type.Len(), t.Field(2).Type.Len(), t.Field(3).Type.Len(), t.Field(0).Type == reflect.TypeOf(a02), t.Field(1).Type == reflect.TypeOf(a02))
	})
	run("25", func() {
		v := reflect.ValueOf(holder{})
		fmt.Println("25 field values", v.Field(0).Type().String(), v.Field(1).Type().String(), v.Field(0).Type() == v.Field(1).Type(), v.Field(0).Len(), v.Field(3).Len(), v.Field(3).Type().String())
	})
	run("26", func() {
		fmt.Println("26 pointer", reflect.TypeOf(&a02).String(), reflect.TypeOf(&a02).Elem().Len(), reflect.TypeOf(&a02) == reflect.TypeOf(&a03), reflect.TypeOf(&b202) == reflect.TypeOf(&b203))
	})
	run("27", func() {
		fmt.Println("27 slice", reflect.TypeOf([][0][2]int{}).String(), reflect.TypeOf([][0][2]int{{}}).Elem().Len(), reflect.TypeOf([][0][2]int{{}}) == reflect.TypeOf([][0][3]int{{}}))
	})
	run("28", func() {
		fmt.Println("28 convert", reflect.TypeOf(a02).ConvertibleTo(reflect.TypeOf(a03)), reflect.TypeOf(a02).AssignableTo(reflect.TypeOf(a03)), reflect.TypeOf(b202).AssignableTo(reflect.TypeOf(b203)), reflect.TypeOf(a02).Comparable())
	})
	run("29", func() {
		x := any(a02).([0][3]int)
		fmt.Println("29 assert must panic", len(x))
	})
	run("30", func() {
		fmt.Println("30 defined elem", reflect.TypeOf([0]E2{}).String(), reflect.TypeOf([0]E2{}).Elem().Len(), reflect.TypeOf([0]E2{}) == reflect.TypeOf(a02), any([0]E2{}) == any(a02))
	})
	run("31", func() {
		fmt.Println("31 others", reflect.TypeOf([0][0]int{}).String(), reflect.TypeOf([3][0]int{}).String(), reflect.TypeOf([0][2][3]int{}).Len(), reflect.TypeOf([1][0][2]int{}) == reflect.TypeOf([1][0][3]int{}), reflect.TypeOf([0][2]string{}) == reflect.TypeOf(a02))
	})
	run("32", func() { fmt.Println("32 Sprint", fmt.Sprint(a02), fmt.Sprint(b203), fmt.Sprintf("%v %#v", a02, b202)) })
	run("33", func() {
		var i, j any = &a02, &a03
		_, ok := i.(*[0][3]int)
		fmt.Println("33 pointers in any", i == j, ok, fmt.Sprintf("%T %T", i, j))
	})
	run("34", func() {
		m := map[any]int{}
		m[[1][0][2]int{}]++
		m[[1][0][3]int{}]++
		m[[0][2]string{}]++
		m[[0][2]int{}]++
		m[[0][2]int{}]++
		fmt.Println("34 map of any", len(m))
	})
	run("35", func() {
		v := reflect.ValueOf(&b203).Elem()
		v.Index(0).Set(reflect.ValueOf([0][3]int{}))
		fmt.Println("35 Set same type ok")
		v.Index(0).Set(reflect.ValueOf([0][2]int{}))
		fmt.Println("35 Set other type did not panic")
	})
	run("36", func() {
		c := make(chan any, 2)
		c <- a02
		c <- a03
		x, y := <-c, <-c
		fmt.Println("36 chan", x == y, which(x), which(y))
	})
}
