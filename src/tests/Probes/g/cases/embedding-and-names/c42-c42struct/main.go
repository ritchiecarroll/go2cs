package main

import (
	"fmt"
	"io"
)

type reader interface {
	Read(p []byte) (int, error)
}

// X embeds reader, and its method set strictly contains io.ReadCloser, which also declares Read.
type X interface {
	reader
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
