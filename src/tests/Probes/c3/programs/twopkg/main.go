package main

import (
	"fmt"

	"twopkg/lib"
)

func main() {
	_, a := lib.Ptr().(*struct{ X int })
	_, b := lib.Val().(struct{ X int })
	_, c := any(lib.Pub).(*struct{ Y int })
	fmt.Println(a, b, c, lib.IsPtr(&struct{ X int }{2}), lib.IsPtr(lib.Ptr()))
	_, d := lib.Slice().([]struct{ S int })
	_, e := lib.Map().(map[string]struct{ M int })
	_, f := lib.Named().(*lib.N)
	_, g := any(lib.Rows()).([]struct{ R int })
	fmt.Println(d, e, f, g)
}
