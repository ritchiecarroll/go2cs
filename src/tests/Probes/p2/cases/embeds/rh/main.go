package main

import (
	"fmt"

	"example.com/probe/lib"
)

type AB struct{ lib.Below }
type AK struct{ lib.WrapKept[int] }

func main() {
	b := lib.NewBelow()
	k := lib.NewKept()
	ab, ak := AB{b}, AK{k}
	fmt.Println(lib.Call(b, &b, ab, &ab))
	fmt.Println(lib.Call(k, &k, ak, &ak))
	var q lib.Kept[int] = ak
	fmt.Println(q.Keep(4), q.Name())
}
