package main

import "fmt"

type Name string

const nm Name = "nm"

func show(tag string, v any) { fmt.Printf("%s %T %q\n", tag, v, v) }

func gen[T any](v T) string { return fmt.Sprintf("%T", v) }

func main() {
	show("e14", nm+`
r`)
	fmt.Printf("e15 %T %d %s\n", any(nm+"\xff"), len(nm+"\xff"), gen(nm+`
g`))
	type holder struct{ f Name }
	h := holder{f: "h"}
	h.f += `
a`
	arr := []Name{"e"}
	arr[0] += `
b`
	mp := map[string]Name{"k": "m"}
	mp["k"] += `
c`
	p := &h.f
	*p += `
d`
	fmt.Printf("e16 %q %q %q %q\n", h.f, arr[0], mp["k"], *p)
	var ia any = nm + `
i`
	_, isName := ia.(Name)
	fmt.Println("e17", isName, len(nm+`
x`+"y"), nm+`
q` == Name("nm\nq"))
}
