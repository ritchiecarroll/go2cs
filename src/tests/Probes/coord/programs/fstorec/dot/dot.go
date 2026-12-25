package dot

import (
	. "fmt"
	. "unicode/utf8"
)

type W func(string) int

type Sprinter func(string, ...any) string

var Pkg W = RuneCountInString

var Table = map[string]Sprinter{"s": Sprintf}

func Get() Sprinter { return Sprintf }

type Opt struct {
	Count W
	Fmt   Sprinter
}

func Default() (o Opt) {
	o.Count = RuneCountInString
	o.Fmt = (Sprintf)
	return
}
