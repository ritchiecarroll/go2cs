package main

import (
	"bytes"
	"fmt"
	"io"

	"github.com/pierrec/lz4/v4"
)

func main() {
	src := bytes.Repeat([]byte("hello lz4 0123 "), 20000)
	for i := range src {
		if i%97 == 0 {
			src[i] = byte(i)
		}
	}
	for _, o := range [][]lz4.Option{nil, {lz4.CompressionLevelOption(lz4.Level5)}, {lz4.ChecksumOption(true), lz4.BlockSizeOption(lz4.Block64Kb)}, {lz4.ConcurrencyOption(3)}} {
		var b bytes.Buffer
		w := lz4.NewWriter(&b)
		fmt.Println(w.Apply(o...))
		n, err := w.Write(src)
		fmt.Println(n, err, w.Close(), b.Len())
		r, err := io.ReadAll(lz4.NewReader(&b))
		fmt.Println(bytes.Equal(r, src), err)
	}
	d := make([]byte, lz4.CompressBlockBound(len(src)))
	n, err := lz4.CompressBlock(src, d, nil)
	e := make([]byte, len(src))
	m, err2 := lz4.UncompressBlock(d[:n], e)
	fmt.Println(n, err, m, err2, bytes.Equal(e, src))
	n, err = lz4.CompressBlockHC(src, d, lz4.Level9, nil, nil)
	m, err2 = lz4.UncompressBlock(d[:n], e)
	fmt.Println(n, err, m, err2, bytes.Equal(e, src))
	_, err = lz4.UncompressBlock(d[:n/2], e[:10])
	fmt.Println(err)
}
