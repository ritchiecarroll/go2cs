package main

import (
	"fmt"

	"aliaslocal/lib"
)

type entry = struct{ ID any }

func f() any {
	type t = struct{ A int }
	return []t{{1}}
}

func g() any {
	type t = struct{ B string }
	return []t{{"g"}}
}

func h() any {
	type t = struct{ A int }
	return []t{{3}}
}

func i() any {
	type t = interface{ M() }
	var x t
	return &x
}

func j() any {
	type t = interface{ N() }
	var x t
	return &x
}

func main() {
	for _, v := range []any{f(), g(), h(), i(), j(), lib.Pairs(), lib.Local(), lib.Other(), entry{1}} {
		_, a := v.([]struct{ A int })
		_, b := v.([]struct{ B string })
		_, c := v.([]struct{ A, B int })
		_, d := v.(struct{ X int })
		_, e := v.(struct{ Y string })
		_, m := v.(*interface{ M() })
		_, n := v.(*interface{ N() })
		_, k := v.(struct{ ID interface{} })
		fmt.Printf("%T %v %v %v %v %v %v %v %v\n", v, a, b, c, d, e, m, n, k)
	}
}
