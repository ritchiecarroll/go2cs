package main

import (
	"fmt"
	"io/fs"
	"testing/fstest"

	"P3PL/lib/plib"
)

func g1[T any](b plib.Box[T]) string { return plib.Name(b) }

func main() {
	var gb plib.Box[int] = ib(2)
	var sl plib.Sealed = plib.NewSealed(4)
	var lb lbox[int] = ib(3)
	var es errStr = es1("e")
	fmt.Println(plib.Name(gb), plib.Name(sl), plib.Name(lb), plib.Name(es), g1(gb), g1[int](ib(5)))

	var fsys fs.FS = fstest.MapFS{"a": {Data: []byte("abcd")}}
	f, err := fsys.Open("a")
	fmt.Println(plib.Rd(f), err)

	var pb pbig = ib(6)
	bs := []pbig{pb, ib(7)}
	fmt.Println(plib.First(bs).Get(), plib.All(bs...), plib.All(pb, pb), plib.First([]plib.Sealed{sl}) == sl)
}
