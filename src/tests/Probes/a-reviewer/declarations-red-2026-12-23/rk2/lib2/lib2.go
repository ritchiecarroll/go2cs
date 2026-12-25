// Package lib2 has unexported types with an embedded interface, each reachable from outside in one way.
package lib2

import "errors"

type Base struct{ error }

type hidden Base

type Open = hidden // an exported alias of an unexported defined type over the struct

type hid2 struct{ error }

type Open2 = hid2 // an exported alias of an unexported struct

type Wrap struct{ hidden } // an exported struct that embeds the unexported defined type

type Shown Base // an exported defined type

func NewOpen(s string) Open   { return Open{errors.New(s)} }
func NewOpen2(s string) Open2 { return Open2{errors.New(s)} }
func NewWrap(s string) Wrap   { return Wrap{hidden{errors.New(s)}} }
func NewShown(s string) Shown { return Shown{errors.New(s)} }
