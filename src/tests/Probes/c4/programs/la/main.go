package main

import "fmt"

const (
	uInt   = 5
	uFloat = 2.5
	uRune  = 'r'
)

type S struct{ M map[any]string }

func key(m map[any]string) string {
	for k := range m {
		return fmt.Sprintf("%T", k)
	}
	return "none"
}

func main() {
	n := map[string]map[any]string{}
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		n[k] = map[any]string{}
	}
	n["a"][5] = "x"
	n["b"][7%4] = "x"
	n["c"][1+2] = "x"
	n["d"][2*uFloat] = "x"
	n["e"][uInt*2] = "x"
	n["f"][1<<3] = "x"
	n["g"]['a'+1] = "x"
	n["h"][uInt] = "x"
	n["i"][3/2.0] = "x"
	for _, k := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i"} {
		fmt.Println(k, key(n[k]))
	}
	fmt.Println(n["b"][3], n["c"][3], n["f"][8], n["e"][10])
}
