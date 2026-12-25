package main

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"

	"P3PQ/lib/plib"
)

type small int

func (s small) String() string { return fmt.Sprint("small", int(s)) }
func (s small) Extra() int     { return int(s) * 2 }
func (s small) More() int      { return 1 }
func (s small) Error() string  { return "err" + s.String() }

type nopCloser struct{ *bytes.Buffer }

func (nopCloser) Close() error { return nil }

func f1[T plib.Big](x T) fmt.Stringer        { return x }
func f2[T io.ReadWriteCloser](x T) io.Reader { return x }
func f3[T io.ReadWriter](x T) io.Writer {
	var w io.Writer = x
	return w
}
func f4[T fs.File](x T) io.Reader { return x }
func f5[T interface {
	fmt.Stringer
	Extra() int
}](x T) fmt.Stringer                { return x }
func f6[T error](x T) error         { return x }
func f7[T fmt.Stringer](x T) any    { return x }
func f8[T plib.Big](x T) plib.Namer { return x }
func f9[T plib.Wide](x T) plib.Big  { return x }
func f10[T plib.Wide](x T) string   { return plib.Show(x) }

func main() {
	s := small(2)
	b := nopCloser{bytes.NewBufferString("abcd")}
	fmt.Println(f1(s).String(), f5(s).String(), f6(s).Error(), f7(s), f8(s).String(), f9(s).Extra(), f10(s))
	n, _ := f2(b).Read(make([]byte, 2))
	m, _ := f3(b).Write([]byte("xyz"))
	fmt.Println(n, m, b.Len())
	file, err := os.Open("go.mod")
	if err == nil {
		k, _ := f4[fs.File](file).Read(make([]byte, 3))
		fmt.Println(k)
		file.Close()
	}
	var nb plib.Big
	fmt.Println(f1(nb) == nil, f8(nb) == nil)
}
