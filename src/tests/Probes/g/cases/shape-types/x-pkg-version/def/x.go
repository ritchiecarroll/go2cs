package def

import (
	"example.test/xpkgversion/api/v2"
	meta "example.test/xpkgversion/meta/v1"
)

type I interface {
	M(fn func(api.T, *meta.T) map[api.K]meta.K) string
}
