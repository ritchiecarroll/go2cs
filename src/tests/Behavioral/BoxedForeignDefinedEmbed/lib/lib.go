// Package lib holds defined types over structs: each has the fields of the struct it is defined over.
package lib

type Base struct{ Name string }

type Def Base

type DefDef Def

// Mid promotes Def's Name.
type Mid struct{ Def }

type In struct{ Tag string }

type Wrap struct{ In }

// DefWrap has Wrap's field In, and promotes its Tag.
type DefWrap Wrap

type Gen[T any] struct{ Item T }

type DefGen Gen[string]

// Far promotes Name from four embeds down.
type far1 struct{ Base }
type far2 struct{ far1 }
type Far struct{ far2 }
