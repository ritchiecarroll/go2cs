package main

import "fmt"

// A function's own struct type has the fields of an unnamed struct that the package asserts and a later function writes: two
// types. An alias declared in a function is the unnamed struct itself.

var (
	amountPointer any = &struct{ Amount int }{1}
	gramsSlice    any = []struct{ Grams int }{{1}}
	unitsMap      any = map[string]struct{ Units int }{"a": {1}}
	litresPointer any = &struct{ Litres int }{1}
)

func isAmount(v any) bool        { _, ok := v.(struct{ Amount int }); return ok }
func isAmountPointer(v any) bool { _, ok := v.(*struct{ Amount int }); return ok }
func isGrams(v any) bool         { _, ok := v.([]struct{ Grams int }); return ok }
func isUnits(v any) bool         { _, ok := v.(map[string]struct{ Units int }); return ok }
func isLitres(v any) bool        { _, ok := v.(*struct{ Litres int }); return ok }

func ownTypes() {
	type amount struct{ Amount int }
	type grams struct{ Grams int }
	type units struct{ Units int }
	type litres = struct{ Litres int }
	fmt.Printf("%T %T %T %T\n", amount{1}, []grams{{1}}, map[string]units{"a": {1}}, &litres{1})
	fmt.Println(isAmount(amount{1}), isAmountPointer(&amount{1}), isGrams([]grams{{1}}), isUnits(map[string]units{"a": {1}}), isLitres(&litres{1}))
}

type scale struct{}

func (scale) ownType() string {
	type weight struct{ Amount int }
	return fmt.Sprintf("%T", weight{1})
}

func unnamedAfterOwnTypes() {
	a, g, u, l := struct{ Amount int }{2}, struct{ Grams int }{2}, struct{ Units int }{2}, struct{ Litres int }{2}
	fmt.Printf("%T %T %T %T\n", a, g, u, l)
	fmt.Println(isAmount(a), isAmountPointer(&a), isGrams([]struct{ Grams int }{g}), isUnits(map[string]struct{ Units int }{"b": u}), isLitres(&l))
	fmt.Println(isAmountPointer(amountPointer), isGrams(gramsSlice), isUnits(unitsMap), isLitres(litresPointer))
	literal := func() string {
		type own struct{ Amount int }
		return fmt.Sprintf("%T %T", own{1}, struct{ Amount int }{3})
	}
	fmt.Println(literal(), scale{}.ownType())
}
