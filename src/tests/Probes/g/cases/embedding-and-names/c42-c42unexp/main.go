package main

import "fmt"

type reader interface {
	Read(p []byte) (int, error)
}

// X is exported and embeds reader, an unexported interface of the same package.
type X interface {
	reader
	Extra() int
}

type impl struct{}

func (impl) Read(p []byte) (int, error) { return len(p), nil }
func (impl) Extra() int                 { return 3 }

func main() {
	var x X = impl{}
	n, err := x.Read(make([]byte, 2))
	fmt.Println(n, err, x.Extra())
}
