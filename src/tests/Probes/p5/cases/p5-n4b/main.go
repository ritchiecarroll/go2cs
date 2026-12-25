package main

import (
	"fmt"

	"example.com/nb/lib"
)

type MList lib.List[string]

type MDict lib.Dict[string, int]

type MArr lib.Arr[int]

type GList[T any] lib.List[T]

type MInts lib.Ints

func main() {
	il := lib.IList{1, 2}
	il[1] = 5
	pl := lib.PList[int]{7}
	fmt.Println(il[1], len(il), pl[0], lib.List[int](il).First())
	ml := MList{"a", "b"}
	md := MDict{"k": 1}
	md["z"] = 2
	ma := MArr{1, 2, 3}
	gl := GList[int]{4, 5}
	mi := MInts{8, 9}
	fmt.Println(ml[1], md["k"], len(md), ma[2], gl[1], mi[1], lib.IDict{"q": 3}["q"], lib.IInts{6}[0])
	ml = append(ml, "c")
	for i, s := range ml[1:] {
		fmt.Println(i, s)
	}
}
