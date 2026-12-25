package main

import "fmt"

type Box[T any] struct{ Value T }

func show[T any](v T) string { return fmt.Sprintf("%T %+v", v, v) }

func id[T any](v T) T { return v }

var first any = &Box[struct{ A int }]{struct{ A int }{0}}

func isAnon(v any) bool {
	_, ok := v.(struct{ A int })
	return ok
}

func isBox(v any) bool {
	_, ok := v.(*Box[struct{ A int }])
	return ok
}

func gen[E any](e E) any {
	type local struct{ A int }
	type over struct{ A E }
	fmt.Println(show(local{1}), show(over{e}), show(Box[local]{local{2}}), show(id[local](local{3})))
	w := struct{ A int }{4}
	fmt.Println(show(w), show(Box[struct{ A int }]{w}), isAnon(w), isBox(&Box[struct{ A int }]{w}))
	return local{5}
}

func (b Box[T]) method() string {
	type local struct{ A int }
	return show(local{6}) + " " + show(struct{ A int }{7})
}

func main() {
	fmt.Println(isBox(first))
	r := gen(1)
	fmt.Println(show(r), isAnon(r))
	r = gen("s")
	fmt.Println(show(r), isAnon(r))
	fmt.Println(Box[int]{}.method())
	v := struct{ A int }{8}
	b := &Box[struct{ A int }]{v}
	fmt.Println(show(v), show(b), isAnon(v), isBox(b), show(id(v)), show(id(&v)))
}
