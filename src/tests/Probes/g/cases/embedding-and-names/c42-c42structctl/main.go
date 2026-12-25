package main

import (
	"fmt"
	"io"
)

type Reader interface {
	Read(p []byte) (int, error)
}

// X embeds Reader and its method set strictly contains io.ReadCloser, as in c42struct2, but it
// declares Read itself: the control.
type X interface {
	Reader
	Read(p []byte) (int, error)
	Close() error
	Extra() int
}

type impl struct{}

func (impl) Read(p []byte) (int, error) { return len(p), nil }
func (impl) Close() error               { return nil }
func (impl) Extra() int                 { return 3 }

func drain(r io.ReadCloser) int {
	n, _ := r.Read(make([]byte, 4))
	r.Close()
	return n
}

func main() {
	var x X = impl{}
	n, err := x.Read(make([]byte, 2))
	fmt.Println(n, err, x.Close(), x.Extra(), drain(x))
}
