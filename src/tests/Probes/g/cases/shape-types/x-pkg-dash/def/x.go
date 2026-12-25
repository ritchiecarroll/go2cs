package def

import (
	"example.test/xpkgdash/my-lib.go"
)

type I interface {
	M(fn func(...*lib.T) map[lib.K]lib.E) int
}
