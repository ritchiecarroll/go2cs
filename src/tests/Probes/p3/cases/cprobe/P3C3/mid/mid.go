// Review probe middle package: its own sealed interface whose method has the library's method name.
package mid

import "go2cs/P3C3/lib"

type Sized interface{ size() int }

type S struct{ K int }

func (s S) size() int { return 100 + s.K }

type A struct{ lib.V }

type Deep struct{ *A }

func Ask(value any) string {
	if s, ok := value.(Sized); ok {
		return " mid.size=" + string(rune('0'+s.size()-100))
	}
	return " mid.none"
}
