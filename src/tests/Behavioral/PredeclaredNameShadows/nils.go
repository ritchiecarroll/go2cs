package main

import "fmt"

func early(p *int) (bool, string) {
	isNil := p == nil
	nil := "s"
	return isNil, nil
}

func param(nil int, p *int) (int, bool) { return nil + 1, p != &nil }

func result() (nil error) {
	if nil == fmt.Errorf("x") {
		return
	}
	return
}

func constant() (int, [5]int) {
	const nil = 4
	return nil * 2, [5]int{nil: 7}
}

func nilsInside(p *int) string {
	s := ""
	for nil := 0; nil < 2; nil++ {
		s += fmt.Sprint(nil)
	}
	if nil, ok := map[int]int{1: 2}[1]; ok {
		s += fmt.Sprint(nil)
	}
	f := func() int { nil := 5; nil++; return nil }
	if p == nil {
		s += "nil"
	}
	return s + fmt.Sprint(f())
}

func boxed() int {
	nil := 1
	q := &nil
	*q = 6
	return nil
}

type keyed struct{ nil int }

// A struct literal's key is a field, whatever a local of its name is; a map's or an array's key is a use. elsewhere is
// declared in main.go.
func keys(nil int) string {
	one := keyed{nil: nil}
	many := []keyed{{nil: nil + 1}, {nil: 7}}
	by := map[string]*keyed{"a": {nil: nil + 2}}
	other := elsewhere{nil: nil + 3, list: elsewheres{{nil: 9}}}
	return fmt.Sprint(one, many, *by["a"], other, map[int]string{nil: "x"})
}

type keyedList[T any] []T

type keyedMap[K comparable, V any] map[K]V

type keyedPtrs[E any] keyedList[*E]

type keyedPair[A, B any] struct {
	nil A
	b   B
}

type keyedRows = keyedList[keyed]

// An elided literal inside a generic slice or map type has the type argument as its type, so its key is a field as
// well: through a type parameter, a pointer, a generic type declared over another, an alias and a generic struct. A key
// of the generic map itself is a use. elsewhereList is declared in main.go.
func genericKeys(nil int) string {
	list := keyedList[keyed]{{nil: nil}, {nil: nil + 1}}
	byName := keyedMap[string, keyed]{"k": {nil: nil + 2}}
	byKey := keyedMap[keyed, *keyed]{{nil: nil}: {nil: nil + 3}}
	ptrs := keyedPtrs[keyed]{{nil: nil + 4}}
	pairs := keyedList[keyedPair[int, keyed]]{{nil: nil, b: keyed{nil: nil + 5}}}
	rows := keyedRows{{nil: nil + 6}}
	nested := keyedList[keyedList[keyed]]{{{nil: nil + 7}}}
	other := elsewhereList[elsewhere]{{nil: nil + 8}}

	type localList[T any] []T
	local := localList[keyed]{{nil: nil + 9}}

	return fmt.Sprint(list, byName, *byKey[keyed{nil: nil}], *ptrs[0], pairs, rows, nested, other, local, keyedMap[int, string]{nil: "x"})
}

// A local type keeps its name, which %T prints.
func localType() any {
	type nil struct{ v int }
	return nil{4}
}

func boolean() (bool, int) {
	t := true
	true := 3
	return t, true
}

func nils() {
	fmt.Println(early(nil))
	x := 1
	fmt.Println(early(&x))
	fmt.Println(param(3, &x))
	fmt.Println(result() == nil, nilsInside(nil), boxed())
	fmt.Println(constant())
	fmt.Println(boolean())
	fmt.Println(keys(3))
	fmt.Println(genericKeys(3))
	foreignKeys(3)
	foreignMapKeys()
	nilFields()
	fmt.Printf("%T %+v\n", localType(), localType())
}
