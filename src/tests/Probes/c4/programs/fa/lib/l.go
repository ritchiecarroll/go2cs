package lib

import "io"

type I interface {
	WriteTo(w io.Writer) (int64, error)
	Close() error
}
type B struct{ I }
