package main

import (
	"fmt"
	"io"
	iofs "io/fs"
	"strings"
)

type reader struct {
	io.Reader
	mode iofs.FileMode
}

type Reader reader

type writerTo struct {
	io.WriterTo
	mode iofs.FileMode
}

func other() string {
	r := Reader{strings.NewReader("abc"), iofs.ModeDir}
	b, err := io.ReadAll(reader(r))
	var sb strings.Builder
	w := writerTo{strings.NewReader("xyz"), iofs.ModeSetuid}
	n, _ := w.WriteTo(&sb)
	return fmt.Sprint(string(b), err, r.mode, n, sb.String(), w.mode)
}
