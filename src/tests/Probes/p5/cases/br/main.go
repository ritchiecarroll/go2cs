package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"strings"

	"github.com/andybalholm/brotli"
)

func main() {
	src := strings.Repeat("the quick brown fox jumps over the lazy dog 0123456789\n", 400)
	for _, q := range []int{0, 1, 4, 6, 9, 11} {
		var b bytes.Buffer
		w := brotli.NewWriterLevel(&b, q)
		io.WriteString(w, src)
		w.Close()
		h := sha256.Sum256(b.Bytes())
		r, err := io.ReadAll(brotli.NewReader(&b))
		fmt.Printf("%d %d %x %v %v\n", q, b.Len(), h[:6], string(r) == src, err)
	}
}
