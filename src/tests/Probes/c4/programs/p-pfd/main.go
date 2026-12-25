// A struct that takes only some methods of an interface embedded further down gets a forwarder for each. Go still
// reaches such a method where the interface is, so where the struct is embedded in turn, a method that lies less deep
// wins over it, one as deep ties with it and leaves neither, and one deeper loses. The forwarder did not say how deep
// its method is, and go2cs-gen read it as one the struct declares:
//
//	type wrap struct{ Plain }              // Take is wrap's own
//	type middle struct{ wrap }             // Decode is two levels down, in Plain
//	type top struct { middle; V }          // Decode is V's, one level down
//
// top had no Decode at all (CS1929), and a tie that Go refuses called the forwarder's.
package main

import (
	"fmt"
	"reflect"

	"PromotedForwarderDepth/lib"
)

type Plain interface {
	Decode() string
	Take() int
}

type V struct{ Name string }

func (v V) Decode() string { return "V.Decode " + v.Name }
func (v V) Take() int      { return len(v.Name) }

type wrap struct{ Plain }

func (wrap) Take() int { return 90 }

// ptrWrap's own Take has a pointer receiver, so ptrWrap itself is no Plain.
type ptrWrap struct{ Plain }

func (*ptrWrap) Take() int { return 91 }

// The forwarder is on middle for a method two levels down, on third three and on fourth four.
type middle struct{ wrap }
type third struct{ middle }
type fourth struct{ third }

// v1 has V's methods one level down, v2 two, v3 three and v4 four.
type v1 struct{ V }
type v2 struct{ v1 }
type v3 struct{ v2 }
type v4 struct{ v3 }

// V's methods lie above.
type above struct {
	middle
	V
}
type aboveByOne struct {
	middle
	v1
}
type otherOrder struct {
	v1
	middle
}
type aboveThird struct {
	third
	v2
}
type aboveFourth struct {
	fourth
	v3
}
type aboveOne struct {
	ptrWrap
	V
}

// V's Decode lies as deep, so Go has none; Take is wrap's, which lies above V's.
type tied struct {
	middle
	v2
}
type tiedThird struct {
	third
	v3
}
type tiedOne struct {
	ptrWrap
	v1
}

// Both of V's lie below.
type below struct {
	middle
	v3
}
type belowThird struct {
	third
	v4
}
type belowOne struct {
	ptrWrap
	v2
}

// The same through pointers.
type abovePointer struct {
	*middle
	V
}
type aboveBothPointers struct {
	*middle
	*v1
}
type tiedPointer struct {
	*middle
	v2
}
type belowPointer struct {
	*middle
	v3
}
type viaPointer struct{ *wrap }
type aboveViaPointer struct {
	viaPointer
	V
}

// One level further out, by a defined type and by a generic one.
type outside struct{ above }
type defined above
type generic[T any] struct {
	middle
	V
	held T
}
type genericMiddle[T any] struct {
	wrap
	held T
}
type overGeneric struct {
	genericMiddle[int]
	V
}

// And of another package's structs.
type libAbove struct {
	lib.Middle
	V
}
type libBoth struct {
	lib.Middle
	lib.V
}
type libTied struct {
	lib.Middle
	v2
}
type libBelow struct {
	lib.Middle
	v3
}
type libPointer struct {
	*lib.Middle
	V
}
type libHidden struct {
	lib.Hidden
	v2
}
type libAboveHidden struct {
	lib.Hidden
	v1
}
type libHiddenBelow struct {
	lib.Hidden
	v4
}
type hereOverLib struct{ lib.Wrap }
type hereAbove struct {
	hereOverLib
	V
}

func show(name string, value any) {
	line := name + ":"

	if p, ok := value.(Plain); ok {
		line += fmt.Sprintf(" %s, %d;", p.Decode(), p.Take())
	} else {
		line += " no Plain;"
	}

	for _, method := range []string{"Decode", "Take"} {
		if m := reflect.ValueOf(value).MethodByName(method); m.IsValid() {
			line += fmt.Sprint(" ", method, " ", m.Call(nil)[0])
		} else {
			line += " no " + method
		}
	}

	fmt.Println(line, reflect.TypeOf(value).NumMethod())
}

func main() {
	p := V{"deep"}
	v := V{"v"}
	m := middle{wrap{p}}
	t := third{m}
	one := ptrWrap{p}

	a := above{m, v}
	fmt.Println(a.Decode(), a.Take())
	decode := a.Decode
	fmt.Println(decode(), above.Decode(a), (*above).Decode(&a))
	var plain Plain = a
	fmt.Println(plain.Decode(), plain.Take())
	plain = &a
	fmt.Println(plain.Decode(), plain.Take())
	b := below{m, v3{v2{v1{v}}}}
	fmt.Println(b.Decode(), b.Take(), tied{m, v2{v1{v}}}.Take())

	show("above", a)
	show("*above", &a)
	show("aboveByOne", aboveByOne{m, v1{v}})
	show("otherOrder", otherOrder{v1{v}, m})
	show("aboveThird", aboveThird{t, v2{v1{v}}})
	show("aboveFourth", aboveFourth{fourth{t}, v3{v2{v1{v}}}})
	show("aboveOne", aboveOne{one, v})
	show("*aboveOne", &aboveOne{one, v})
	show("tied", tied{m, v2{v1{v}}})
	show("*tied", &tied{m, v2{v1{v}}})
	show("tiedThird", tiedThird{t, v3{v2{v1{v}}}})
	show("tiedOne", tiedOne{one, v1{v}})
	show("*tiedOne", &tiedOne{one, v1{v}})
	show("below", b)
	show("*below", &b)
	show("belowThird", belowThird{t, v4{v3{v2{v1{v}}}}})
	show("belowOne", belowOne{one, v2{v1{v}}})
	show("*belowOne", &belowOne{one, v2{v1{v}}})
	show("abovePointer", abovePointer{&m, v})
	show("aboveBothPointers", aboveBothPointers{&m, &v1{v}})
	show("tiedPointer", tiedPointer{&m, v2{v1{v}}})
	show("belowPointer", belowPointer{&m, b.v3})
	show("aboveViaPointer", aboveViaPointer{viaPointer{&m.wrap}, v})
	show("outside", outside{a})
	show("*outside", &outside{a})
	show("defined", defined(a))
	show("generic", generic[int]{middle: m, V: v})
	show("*generic", &generic[string]{middle: m, V: v})
	show("overGeneric", overGeneric{genericMiddle[int]{wrap: m.wrap}, v})

	far := lib.Middle{Wrap: lib.Wrap{Plain: p}}
	show("libAbove", libAbove{far, v})
	show("libBoth", libBoth{far, lib.V{Name: "lib"}})
	show("libTied", libTied{far, v2{v1{v}}})
	show("libBelow", libBelow{far, b.v3})
	show("libPointer", libPointer{&far, v})
	show("libHidden", libHidden{lib.NewHidden(p), v2{v1{v}}})
	hidden := libAboveHidden{lib.NewHidden(p), v1{v}}
	show("libAboveHidden", hidden)
	show("libHiddenBelow", libHiddenBelow{lib.NewHidden(p), v4{b.v3}})
	show("hereAbove", hereAbove{hereOverLib{far.Wrap}, v})
	fmt.Println(hidden.Decode(), hidden.Take(), libAbove{far, v}.Decode(), hereAbove{hereOverLib{far.Wrap}, v}.Decode())

	defer func() { fmt.Println("nil:", recover()) }()
	var none *middle
	fmt.Println(reflect.ValueOf(none).MethodByName("Decode").Call(nil))
}
