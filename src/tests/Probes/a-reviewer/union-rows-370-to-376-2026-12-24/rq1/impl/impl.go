// Package impl declares the types and converts its own pointers and values to each interface, so it publishes the adapters.
package impl

import (
	"fmt"

	sh "rq1/deep/v2/shapes"
	iface "rq1/go-iface"
	"rq1/plain"
)

type T struct{ N int }

func (t *T) Show() string { return fmt.Sprint("T", t.N) }
func (t *T) Size() int    { return t.N }

type V struct{ N int }

func (v V) Show() string { return fmt.Sprint("V", v.N) }

func AsIface(t *T) iface.Shower     { return t }
func AsPlain(t *T) plain.Shower     { return t }
func AsShapes(t *T) sh.Shower       { return t }
func AsSized(t *T) iface.Sized[int] { return t }
func AsError(t *T) fmt.Stringer     { return stringer{t} }
func VIface(v V) iface.Shower       { return v }
func VPlain(v V) plain.Shower       { return v }

type stringer struct{ t *T }

func (s stringer) String() string { return s.t.Show() }
