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

type nopRWC struct{ *strings.Reader }

func (nopRWC) Write(p []byte) (int, error) { return len(p), nil }
func (nopRWC) Close() error                { return nil }

func asRWC(c nopRWC) io.ReadWriteCloser { return c }

func asReader(rwc io.ReadWriteCloser) io.Reader { return rwc }

func localAsReader(rc localRC) io.Reader { return rc }

func main() {
	b, _ := io.ReadAll(asReader(asRWC(nopRWC{strings.NewReader("foreign")})))
	fmt.Println(string(b))
	c, _ := io.ReadAll(localAsReader(nopRWC{strings.NewReader("local")}))
	fmt.Println(string(c))
}
