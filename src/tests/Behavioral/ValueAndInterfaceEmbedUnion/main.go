package main

import "fmt"

// A struct that embeds a VALUE struct and an INTERFACE meets a union interface through both: each method
// comes from the one embed that declares it (ugorji/go/codec's bytesExtWrapper and interfaceExtWrapper).
type Writer interface{ Write() string }
type Converter interface{ Convert() string }

type Both interface {
	Writer
	Converter
}

type convertFailer struct{}

func (convertFailer) Convert() string { return "convert unsupported" }

type writeFailer struct{}

func (writeFailer) Write() string { return "write unsupported" }

type writeWrapper struct {
	convertFailer
	Writer
}

type convertWrapper struct {
	writeFailer
	Converter
}

type w struct{ s string }

func (x w) Write() string { return "written " + x.s }

type c struct{}

func (c) Convert() string { return "converted" }

func use(b Both) string { return b.Write() + " / " + b.Convert() }

func main() {
	var b Both = writeWrapper{Writer: w{"value"}}
	fmt.Println("value:", use(b))

	b = &writeWrapper{Writer: w{"pointer"}}
	fmt.Println("pointer:", use(b))

	fmt.Println("other side:", use(convertWrapper{Converter: c{}}), "|", use(&convertWrapper{Converter: c{}}))

	// The value arm holds a copy; the pointer arm sees a later store to the interface field.
	ww := &writeWrapper{Writer: w{"before"}}
	var bv Both = *ww
	var bp Both = ww
	ww.Writer = w{"after"}
	fmt.Println("after a store:", bv.Write(), "|", bp.Write())
}
