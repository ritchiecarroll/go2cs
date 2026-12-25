package main

import (
	"fmt"

	"example.com/ali/lib"
	"example.com/ali/mid"
)

type tag struct{ n int }

func (t tag) Label() string { return "t" }
func (t tag) Size() int     { return t.n }
func (t tag) Extra() bool   { return true }

type own[S lib.Both] = lib.Holder[S]

func is[T any](v any) bool { _, ok := v.(T); return ok }

func local[S lib.Both](x S) any { return own[S]{V: x} }

func main() {
	x := tag{2}
	fmt.Println(is[lib.Holder[tag]](lib.ViaAlias(x)), is[lib.Alias[tag]](lib.ViaAlias(x)), is[lib.Holder[tag]](lib.ViaAgain(x)), is[lib.Again[tag]](lib.ViaAlias(x)))
	fmt.Println(is[lib.Pair[tag, tag]](lib.ViaSwap(x)), is[lib.Pair[tag, lib.Tag]](lib.ViaTagged(x)), is[lib.Tagged[tag]](lib.ViaTagged(x)))
	fmt.Println(is[map[string]*lib.Holder[tag]](lib.ViaMap(x)), is[lib.Map[tag]](lib.ViaMap(x)), is[func(tag) lib.Holder[tag]](lib.ViaFn(x)))
	var h *lib.Holder[tag] = lib.RetAlias(x)
	var f lib.Holder[lib.Tag] = lib.Fix(lib.Tag{N: 3})
	var s []lib.Holder[tag] = lib.Slice(x, x)
	fmt.Println(h.Text(), f.Text(), len(s), is[[]lib.Alias[tag]](s), is[lib.Fixed](f))
	fmt.Println(is[lib.Holder[tag]](mid.Make(x)), is[mid.Mine[tag]](mid.Make(x)), is[lib.Holder[tag]](mid.Make2(x)), is[*lib.Holder[tag]](mid.Make3(x)))
	fmt.Println(is[lib.Holder[tag]](local(x)), is[own[tag]](lib.ViaAlias(x)))
	switch v := lib.ViaAlias(x).(type) {
	case lib.Holder[lib.Tag]:
		fmt.Println("other", v.Text())
	case lib.Holder[tag]:
		fmt.Println("tag", v.Text())
	}
	fmt.Printf("%T %T\n", lib.ViaAlias(x), lib.ViaSwap(x))
}
