// Package wide takes trace's interface into others. The main package does not import it: ask does.
package wide

import "SealedInterfaceBesideOwnMethod/trace"

type Counter interface {
	trace.Span
	Count() int
}

type Other interface {
	trace.Span
	Other()
}
