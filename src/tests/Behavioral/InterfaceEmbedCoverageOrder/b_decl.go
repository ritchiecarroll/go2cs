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

// IN-FILE ORDER: each pair below has one site BEFORE what used to teach the converter the embeds (the local
// declaration; the first conversion TO io.ReadCloser) and one AFTER it, in this same file. Both emit bare.
func lateAsCloser(l lateRC) io.Closer { return l } // before lateRC is declared

type lateRC interface {
	io.Reader
	io.Closer
}

func lateAsReader(l lateRC) io.Reader { return l } // after

func rcAsReader(rc io.ReadCloser) io.Reader { return rc } // before the first conversion TO io.ReadCloser

func asRC(c nopRWC) io.ReadCloser { return c }

func rcAsCloser(rc io.ReadCloser) io.Closer { return rc } // after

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

	late := nopRWC{strings.NewReader("late"), "t"}
	fmt.Println(read(lateAsReader(late)), lateAsCloser(late).Close() == nil)
	rc := asRC(nopRWC{strings.NewReader("read closer"), "c"})
	fmt.Println(read(rcAsReader(rc)), rcAsCloser(rc).Close() == nil)

	var r io.Reader = localAsReader(d)
	_, same := r.(nopRWC)
	fmt.Println("dynamic type kept:", same)
}
