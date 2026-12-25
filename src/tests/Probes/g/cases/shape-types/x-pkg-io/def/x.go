package def

import (
	"example.test/xpkgio/deep/io"
	sio "io"
)

type I interface {
	M(fn func(io.T, sio.Reader) io.K, m map[io.K]sio.Reader) string
}
