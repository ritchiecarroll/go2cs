package lib

import "P3PQ/lib2"

type B19 struct {
	*lib2.AD16
	ID int
}

func (v *B19) Kind() string { return "B19:" + v.AD16.Kind }

func NewB19() *B19 { return &B19{lib2.NewAD16("k"), 19} }

type b7 struct {
	lib2.A15
	n int
}

type bd17 b7

type BD18 bd17

func (v *BD18) Kind() string { return "BD18:" + v.A15.Kind }

func NewBD18() *BD18 { return &BD18{lib2.A15{Kind: "q"}, 18} }
