package main

import (
	"fmt"

	"example.com/probe/lib"
)

type Sealed struct{ lib.Sealed }
type Doc struct{ Sealed }
type PDoc struct{ *Sealed }
type Deep struct{ Doc }
type Mark struct{ lib.Mark }
type MDoc struct{ Mark }
type Both struct {
	Sealed
	Mark
}
type holder struct{ lib.Sealed }
type Hid struct {
	holder
	Sealed string
}
type Own struct {
	Sealed
	n string
}

func (o Own) Name() string { return "own " + o.n }

type sealer struct{ lib.Sealed }
type Other struct{ sealer }

type Mine struct{ holder }

func (Mine) sealed() {}

type Gen[T any] struct {
	Sealed
	v T
}

func main() {
	s := Sealed{lib.Seal{S: "d"}}
	h := holder{lib.Seal{S: "h"}}
	m := Mark{lib.Marked(7)}
	vs := []any{s, &s, Doc{s}, &Doc{s}, PDoc{&s}, &PDoc{&s}, Deep{Doc{s}}, &Deep{Doc{s}}, m, MDoc{m}, &MDoc{m}, Both{s, m}, &Both{s, m},
		Hid{h, "x"}, &Hid{h, "x"}, Own{s, "o"}, &Own{s, "o"}, Other{sealer{lib.Seal{S: "q"}}}, Mine{h}, &Mine{h}, Gen[int]{s, 1}, &Gen[string]{s, ""},
		struct{ Sealed }{s}, lib.Seal{S: "z"}, 5}
	for i, v := range vs {
		_, ok := v.(lib.Sealed)
		_, okm := v.(lib.Mark)
		_, named := v.(interface{ Name() string })
		_, mine := v.(interface{ sealed() })
		fmt.Println(i, ok, okm, named, mine, lib.Take(v))
	}
	type L struct{ Sealed }
	fmt.Println(lib.Take(L{s}), lib.Take(&L{s}))
	fmt.Println(Doc{s}.Name(), Deep{Doc{s}}.Name(), Both{s, m}.Name())
}
