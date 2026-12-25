package main

import "fmt"

type Name string

type N2 Name

type rec struct {
	f  Name
	fs []Name
}

var pkgv Name = "g"

func take(n Name) Name { return n }

func pick(n Name) string {
	if n == `a
b` || n == `c
d` || n == "\xff" {
		return "hit"
	}
	return "miss"
}

func ret(n Name) (Name, bool) {
	return n + `
r`, n != `x
y`
}

func main() {
	n := Name(`a
b`)
	r := rec{f: n, fs: []Name{n}}
	m := map[int]Name{1: n}
	p := &n
	r.f += `
1`
	r.fs[0] += `
2`
	m[1] += `
3`
	*p += `
4`
	pkgv += `
5`
	pkgv += "\xff"
	fmt.Printf("%q %q %q %q %q\n", r.f, r.fs[0], m[1], n, pkgv)
	inc := func() {
		n += `
6`
	}
	inc()
	fmt.Printf("%q\n", n)
	fmt.Println(pick(`a
b`), pick(`c
d`), pick("\xff"), pick("z"))
	v, ok := ret("q")
	fmt.Printf("%q %v\n", v, ok)
	n2 := N2(`a
b`)
	fmt.Printf("%T %q %v\n", n2+`
z`, n2+"\xff", n2 == `a
b`)
	fmt.Println(take("k") == `k
`, take(`k
`) == `k
`, Name(`k
`) == take(`k
`))
	ch := make(chan Name, 1)
	ch <- n + `
c`
	fmt.Printf("%q\n", <-ch)
	defer func(s Name) { fmt.Printf("%q\n", s) }(n + `
d`)
	x, y := n+`
x`, `y
`+n
	x, y = y+`
s`, x+"\xfe"
	fmt.Printf("%q %q\n", x, y)
	var arr [2]Name
	arr[0], arr[1] = `e
f`+n, n
	arr[1] += `
g`
	fmt.Printf("%q\n", arr)
	fmt.Println(n == `a
b
4
6`, len(n+`
`+`
`), n > `a
a`)
}
