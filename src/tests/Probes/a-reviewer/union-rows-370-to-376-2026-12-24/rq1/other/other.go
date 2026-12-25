// Package other converts impl's pointers and values to the same interfaces; neither the type nor the interface is its own.
package other

import (
	"rq1/deep/v2/shapes"
	iface "rq1/go-iface"
	"rq1/impl"
	"rq1/plain"
)

func AsIface(t *impl.T) iface.Shower     { return t }
func AsPlain(t *impl.T) plain.Shower     { return t }
func AsShapes(t *impl.T) shapes.Shower   { return t }
func AsSized(t *impl.T) iface.Sized[int] { return t }
func VIface(v impl.V) iface.Shower       { return v }
func VPlain(v impl.V) plain.Shower       { return v }
