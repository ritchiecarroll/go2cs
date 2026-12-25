package main

import "fmt"

const (
	c = 5
	s = "k"
	f = 2.5
)

type E interface{}

type Str string

func main() {
	n := map[string]map[any]string{"a": {}}
	n["a"][""] = "empty"
	n["a"]["a"+"b"] = "cat"
	n["a"][s] = "const"
	n["a"][s+"x"] = "constcat"
	n["a"][s+""] = "again"
	n["a"][7%4] = "mod"
	n["a"][1+2] = "sum"
	n["a"][c*2] = "mul"
	n["a"][2*f] = "float"
	n["a"][-c] = "neg"
	n["a"][^c] = "xor"
	n["a"][c == 5] = "bool"
	n["a"][2i] = "cplx"
	n["a"]['a'+1] = "rune"
	n["a"][len("abc")*100] = "len"
	n["a"][Str("k")] = "named"
	n["a"][(c)] = "paren"
	for _, k := range []any{"", "ab", "k", "kx", 3, 10, 5.0, -5, -6, true, 2i, 'b', 300, Str("k"), 5} {
		fmt.Printf("%T %v=%s ", k, k, n["a"][k])
	}
	fmt.Println(len(n["a"]))
	e := map[int]map[E]int{1: {}}
	e[1][""] = 1
	e[1]["a"+"b"] = 2
	e[1][c] = 3
	e[1][s] = 4
	fmt.Println(e[1][""], e[1]["ab"], e[1][5], e[1]["k"], len(e[1]))
	v := map[string]map[int]any{"a": {}}
	v["a"][0] = ""
	v["a"][1] = "a" + "b"
	v["a"][2] = s + "x"
	v["a"][3] = c == 5
	v["a"][4] = 7 % 4
	v["a"][5] = 2 * f
	v["a"][6] = (c)
	for i := range 7 {
		fmt.Printf("%T %v ", v["a"][i], v["a"][i])
	}
	fmt.Println()
	st := map[string]map[string]string{"a": {}}
	st["a"][""] = ""
	st["a"]["x"+s] = "y" + s
	st["a"][s] = s
	fmt.Println(st, len(st["a"]))
	ss := map[string]map[Str]Str{"a": {}}
	ss["a"][""] = ""
	ss["a"]["x"+s] = "y" + s
	ss["a"][s] = s
	fmt.Println(ss, len(ss["a"]))
}
