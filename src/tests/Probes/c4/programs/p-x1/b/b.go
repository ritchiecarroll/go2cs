package b

import (
	"fmt"

	"x1/a"
)

func init() { a.Log = append(a.Log, "b.init") }

type H struct{ N int }

func (h H) hidden() string { return "b.hidden" }
func (h H) Pub() string    { return "b.Pub" }

type Wrap struct{ a.H }
type Over struct{ a.H }

func (o Over) hidden() string { return "b.over" }
func (o Over) Pub() string    { return "b.over.Pub" }
func (o Over) Call() string   { return o.hidden() }

type hid interface{ hidden() string }

func IsHidden(v any) bool { _, ok := v.(hid); return ok }
func Anon() any           { return struct{ X int }{1} }
func AnonLow() any        { return struct{ x int }{1} }

type Code uint8

func (c Code) String() string { return fmt.Sprint("b", uint8(c)) }

type Err struct{ Code a.Code }

func (e *Err) Error() string { return "b err" }

type Box[T any] struct{ V T }
