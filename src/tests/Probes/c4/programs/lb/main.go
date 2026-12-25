package main

import "fmt"

const uFloat = 2.5

func key(m map[any]string) string {
	for k := range m {
		return fmt.Sprintf("%T", k)
	}
	return "none"
}

type S struct{ M map[any]string }

func main() {
	a, b, c, d := map[any]string{}, map[any]string{}, S{map[any]string{}}, []map[any]string{{}, {}}
	a[7%4] = "x"
	b[2*uFloat] = "x"
	c.M[7%4] = "x"
	d[0][7%4] = "x"
	d[1][2*uFloat] = "x"
	fmt.Println(key(a), key(b), key(c.M), key(d[0]), key(d[1]))
	e := map[string]map[any]int{"a": {}, "b": {}}
	e["a"][7%4]++
	e["b"][7%4] += 2
	for k := range e["a"] {
		fmt.Printf("%T\n", k)
	}
	for k := range e["b"] {
		fmt.Printf("%T\n", k)
	}
	_, ok := e["a"][7%4]
	delete(e["a"], 7%4)
	fmt.Println(ok, len(e["a"]), e["b"][3])
}
