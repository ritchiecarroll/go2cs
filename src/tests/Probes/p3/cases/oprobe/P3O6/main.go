// Review probe: a local type named nil, as reflect and fmt print it.
package main

import (
	"fmt"
	"reflect"
)

func localType() string {
	type nil struct{ v int }
	x := nil{4}
	var y any = x
	_, isIt := y.(nil)
	return fmt.Sprintf("%T %v %+v %s %s %v", x, x, x, reflect.TypeOf(x).Name(), reflect.TypeOf(x).String(), isIt)
}

func localKinds() string {
	type nil int
	type holder struct{ n nil }
	h := holder{3}
	m := map[string]nil{"k": 2}
	xs := []nil{1}
	p := &h.n
	*p += m["k"] + xs[0]
	return fmt.Sprintf("%T %T %T %T %v %s", h.n, m, xs, p, h, reflect.TypeOf(h).Field(0).Type)
}

func localAlias() string {
	type nil = string
	var s nil = "a"
	return fmt.Sprintf("%T %v", s, s)
}

func beside(p *int) string {
	isNil := p == nil
	type nil bool
	return fmt.Sprintf("%v %T", isNil, nil(isNil))
}

func main() {
	fmt.Println("01", localType())
	fmt.Println("02", localKinds())
	fmt.Println("03", localAlias())
	fmt.Println("04", beside(nil))
}
