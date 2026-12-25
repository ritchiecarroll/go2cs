// Package mid passes lib's type on and asks for lib's interfaces.
package mid

import (
	"fmt"

	"go2cs/P3C6/lib"
)

type D struct{ lib.V }

type P struct{ *lib.V }

func New(n int) D { return D{lib.V{N: n}} }

func Check(value any) string {
	text := "none"
	if s, ok := value.(lib.Sized); ok {
		text = fmt.Sprint("sized ", lib.SizeOf(s))
	}
	if d, ok := value.(lib.Deep); ok {
		text += fmt.Sprint(" deep ", lib.DeepOf(d))
	}
	return text
}
