package third

import "ws/lib"

type J interface {
	lib.I
	X() int
}

func Ask(v any) bool { _, ok := v.(J); return ok }
