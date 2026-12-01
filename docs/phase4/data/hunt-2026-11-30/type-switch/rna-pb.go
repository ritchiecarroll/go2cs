package main

import "fmt"

// k: the default arm takes the address of v
func k(x any) string {
	switch v := x.(type) {
	case int:
		return fmt.Sprint("k int ", v)
	default:
		p := &v
		*p = 7
		return fmt.Sprint("k default ", v)
	}
}

// l: a multi-type arm takes the address of v
func l(x any) string {
	switch v := x.(type) {
	case nil, bool:
		p := &v
		*p = 8
		return fmt.Sprint("l multi ", v)
	}
	return "l other"
}

// m: the nil arm takes the address and hands it to a function
func set(p *any) { *p = "set" }

func m(x any) string {
	switch v := x.(type) {
	case nil:
		set(&v)
		return fmt.Sprint("m nil ", v)
	}
	return "m other"
}

func main() {
	fmt.Println(k(nil), k(1))
	fmt.Println(l(nil), l(true))
	fmt.Println(m(nil))
}
