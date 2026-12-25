// Package lib2 has an exported alias of an unexported defined type over a struct that embeds an interface.
package lib2

type Base struct{ error }

type hidden Base

type Open = hidden

type Shown Base
