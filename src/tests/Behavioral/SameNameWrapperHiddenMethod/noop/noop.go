// Package noop has a struct over the sealed interface alone, with the other methods its own.
package noop

import "SameNameWrapperHiddenMethod/embedded"

type Span struct{ embedded.Span }

func (Span) Name() string { return "noop.Span" }
func (Span) End()         {}
