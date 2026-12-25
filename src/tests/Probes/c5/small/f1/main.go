package main

import (
	"fmt"
	"io"
	"strings"
)

func rd(r io.ReadCloser) io.ReadCloser {
	pr, pw := io.Pipe()
	go func() error {
		defer r.Close()
		if _, err := io.Copy(pw, r); err != nil {
			return pw.CloseWithError(err)
		}
		return pw.Close()
	}()
	return pr
}

func main() {
	b, err := io.ReadAll(rd(io.NopCloser(strings.NewReader("hello"))))
	fmt.Println(string(b), err)
}
