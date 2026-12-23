package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// A function literal bound with := keeps its DECLARED signature, here a result list that names an
// interface while the body returns the concrete *os.File, and so can be passed to a parameter of
// that function type afterwards.

func use(open func(string) (io.ReadCloser, error)) {
	rc, err := open("no-such-file-for-go2cs")
	fmt.Println(rc == nil, err != nil)
}

type closer struct{ io.Reader }

func (closer) Close() error { return nil }

func openText(text string) (io.ReadCloser, error) { return closer{strings.NewReader(text)}, nil }

type raw []byte

func rawText(text string) (raw, error) { return raw(text), nil }

// The declared result can also be one that the call's own result converts to without help: any, a smaller
// interface, or the unnamed type of a defined slice.

func useAny(open func(string) (any, error)) {
	v, err := open("any")
	b, _ := io.ReadAll(v.(io.Reader))
	fmt.Println(string(b), err)
}

func useReader(open func(string) (io.Reader, error)) {
	r, err := open("reader")
	b, _ := io.ReadAll(r)
	fmt.Println(string(b), err)
}

func useBytes(open func(string) ([]byte, error)) {
	b, err := open("bytes")
	fmt.Println(string(b), err)
}

func main() {
	open := func(name string) (io.ReadCloser, error) {
		return os.Open(name)
	}

	use(open)

	openAny := func(text string) (any, error) {
		return openText(text)
	}

	useAny(openAny)

	openReader := func(text string) (io.Reader, error) {
		return openText(text)
	}

	useReader(openReader)

	openBytes := func(text string) ([]byte, error) {
		return rawText(text)
	}

	useBytes(openBytes)

	var f any = openAny
	_, isAny := f.(func(string) (any, error))
	fmt.Println(isAny)
}
