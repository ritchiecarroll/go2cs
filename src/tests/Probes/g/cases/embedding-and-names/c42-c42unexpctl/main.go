package main

import "fmt"

type reader interface {
	Read(p []byte) (int, error)
}

// x is unexported like the interface it embeds: the control.
type x interface {
	reader
	Extra() int
}

type impl struct{}

func (impl) Read(p []byte) (int, error) { return len(p), nil }
func (impl) Extra() int                 { return 3 }

func main() {
	var v x = impl{}
	n, err := v.Read(make([]byte, 2))
	fmt.Println(n, err, v.Extra())
}
