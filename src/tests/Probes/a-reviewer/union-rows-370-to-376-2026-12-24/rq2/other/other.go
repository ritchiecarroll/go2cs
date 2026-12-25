// Package other converts impl's pointer and value to the interface.
package other

import (
	"rq2/iface"
	"rq2/impl"
)

func AsIface(t *impl.T) iface.Shower { return t }
func VIface(v impl.V) iface.Shower   { return v }
func AsError(t *impl.T) any          { return t }
