package main

import (
	"fmt"

	"kfd/lib"
	"kfd/other"
)

type box struct{ r lib.Release }

func take(r lib.Release) string    { return r.String() }
func give(p lib.Press) lib.Release { return lib.Release(p) }

var global = lib.Release(lib.Press{1, "global"})

type R = lib.Release

func main() {
	p := lib.Press{2, "p"}
	r := lib.Release(p)
	r.Code = 9
	fmt.Println(r, r.Code, p.Code, take(lib.Release(p)), give(p), global)
	fmt.Println(lib.Release(p).String(), lib.Release(p).Text, lib.Long(p), lib.Press(lib.Long(p)), lib.Press(lib.Long{4, "l"}), R(p))
	fmt.Println(lib.Long(lib.Key{5, "k"}), lib.Key(lib.Long{6, "m"}), lib.Release(lib.Key{7, "one"}))
	fmt.Println(other.Event(p), lib.Long(other.Event{8, "e"}), lib.Release(other.Key{9, "ok"}), other.Key(lib.Long{10, "lo"}).Code)
	fmt.Println(lib.Release(lib.Next()), lib.Calls(), lib.Release(p) == lib.Release(p), box{lib.Release(p)}.r)
	f := lib.File{"f", []byte("dat")}
	q := lib.Part(f)
	q.Data[0] = 'D'
	fmt.Println(q, string(f.Data))
	a := lib.A{N: 3, Cells: [3]int{3, 4, 5}}
	b := lib.B(a)
	b.Cells[0] = 100
	fmt.Println(b.First(), a.Cells[0], lib.B(a).First(), b.N)
	pa := &a
	bs := []lib.B{lib.B(*pa), lib.B(a)}
	bs[0].Cells[1] = 7
	fmt.Println(bs[0].Cells, bs[1].Cells, a.Cells)
	m := map[lib.Release]int{lib.Release(p): 1}
	m[lib.Release(p)]++
	fmt.Println(m[lib.Release{2, "p"}], len(m))
	var i any = lib.Release(p)
	_, isPress := i.(lib.Press)
	fmt.Printf("%T %v\n", i, isPress)
	func() { defer fmt.Println("deferred", lib.Release(p)); p.Text = "later" }()
}
