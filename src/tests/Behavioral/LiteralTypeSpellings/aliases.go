package main

import "fmt"

type C = string // hidden by the local ones

// One name for two types, declared in two blocks of one function and at package level.
func localAliases() {
	m := map[any]string{}
	var first, firstField any
	{
		type C = int32
		first = struct{ C }{1}
		firstField = struct{ F C }{1}
		s := struct{ F C }{1}
		s.F = C(5)
		fmt.Println(s.F, s)
		m[first] = "int32"
		_, ok := first.(struct{ C })
		fmt.Println(ok)
	}
	{
		type C = uint32
		var second any = struct{ C }{1}
		var secondField any = struct{ F C }{1}
		s := struct{ F C }{1}
		s.F = C(4000000000)
		fmt.Println(s.F, s, first == second, firstField == secondField)
		m[second] = "uint32"
		_, ok := first.(struct{ C })
		fmt.Println(ok)
	}
	var pkg any = struct{ C }{"x"}
	m[pkg] = "string"
	fmt.Println(len(m), pkg == first)
	{
		// One type written with two aliases, and without.
		type D = int32
		type E = int32
		a, b := any(struct{ F D }{3}), any(struct{ F E }{3})
		fmt.Println(a == b, a == any(struct{ F int32 }{3}))
	}
}

func firstC() any {
	type C = int32
	return struct{ C }{1}
}

func secondC() any {
	type C = int32
	return struct{ C }{1}
}

func thirdC() any {
	type C = int8
	return struct{ C }{1}
}
