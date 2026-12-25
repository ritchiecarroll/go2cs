package def

import (
	"example.test/xpkgkeyword/base"
	"example.test/xpkgkeyword/internal/event"
)

type I interface {
	M(fn func(base.T, event.T) map[event.K]base.AL) int
}
