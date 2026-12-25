// Builtin names in a block, as range variables, in an if init, and as a closure's parameter and result.
package main

import "fmt"

func main() {
	var out []string
	{
		len := 3
		cap := len * 2
		out = append(out, fmt.Sprint(len, cap))
	}
	out = append(out, fmt.Sprint(len("abcd"), cap(make([]int, 1, 5))))
	for len, cap := range []string{"a", "b"} {
		out = append(out, fmt.Sprint(len, cap))
	}
	if true := len(out); true > 2 {
		out = append(out, fmt.Sprint("init", true))
	}
	f := func(string int) (int int) {
		int = string * 2
		return
	}
	out = append(out, fmt.Sprint(f(4)))
	var p *int
	out = append(out, fmt.Sprint(p == nil, true, string(rune(65)), int(2.0)))
	g := func() (out []string) {
		nil := 0
		true := "yes"
		out = append(out, fmt.Sprint(nil, true))
		return
	}
	out = append(out, g()...)
	fmt.Println(out, len(out))
}
