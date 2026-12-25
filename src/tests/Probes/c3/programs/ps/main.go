package main

import "fmt"

func kind(x any) string {
	switch v := x.(type) {
	case *struct{ c int }:
		return fmt.Sprint("pointer ", v.c)
	case []struct{ d int }:
		return fmt.Sprint("slice ", len(v))
	case map[string]struct{ e int }:
		return fmt.Sprint("map ", len(v))
	}
	return "other"
}

func assert(x any) string {
	_, a := x.(*struct{ c int })
	_, b := x.([]struct{ d int })
	_, c := x.(map[string]struct{ e int })
	return fmt.Sprint(a, b, c)
}

func main() {
	p, s, m := &struct{ c int }{3}, []struct{ d int }{{4}}, map[string]struct{ e int }{}
	fmt.Println(kind(p), kind(s), kind(m))
	fmt.Println(assert(p), assert(s), assert(m))
}
