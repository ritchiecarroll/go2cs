// Package managed re-exports a type of its internal package, as apimachinery's managedfields does.
package managed

import "ForeignAliasSpelling/managed/internal"

type Converter = internal.Converter

type upper struct{}

func (upper) Convert(s string) string { return "[" + s + "]" }

func Default() Converter { return upper{} }
