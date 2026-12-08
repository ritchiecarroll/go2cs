package main

import (
	"fmt"
	"io"
	"strings"
)

type localRC interface {
	io.Reader
	io.Closer
}

type deepRC interface {
	localRC
	Name() string
}

type lookalike interface {
	Read(p []byte) (int, error)
	Name() string
}

type nopRWC struct {
	*strings.Reader
	name string
}

func (nopRWC) Write(p []byte) (int, error) { return len(p), nil }
func (nopRWC) Close() error                { return nil }
func (n nopRWC) Name() string              { return n.name }

func asRWC(c nopRWC) io.ReadWriteCloser { return c } // converts TO io.ReadWriteCloser, after the use sites

func read(r io.Reader) string {
	b, _ := io.ReadAll(r)
	return string(b)
}

func main() {
	fmt.Println(read(foreignAsReader(asRWC(nopRWC{strings.NewReader("foreign"), "f"}))))
	fmt.Println(read(localAsReader(nopRWC{strings.NewReader("local"), "l"})))
	d := nopRWC{strings.NewReader("deep"), "d"}
	fmt.Println(read(deepAsReader(d)), deepAsCloser(d).Close() == nil)
	fmt.Println(read(lookalikeAsReader(nopRWC{strings.NewReader("lookalike"), "k"})))

	var r io.Reader = localAsReader(d)
	_, same := r.(nopRWC)
	fmt.Println("dynamic type kept:", same)
}
