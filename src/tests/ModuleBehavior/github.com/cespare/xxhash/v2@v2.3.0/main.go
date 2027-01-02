package main

import (
	"encoding"
	"fmt"
	"hash"
	"io"
	"strings"

	"github.com/cespare/xxhash/v2"
)

func main() {
	for _, n := range []int{0, 1, 31, 32, 33, 1000} {
		s := strings.Repeat("go", n)[:n]
		fmt.Printf("%016x %016x\n", xxhash.Sum64String(s), xxhash.Sum64([]byte(s)))
	}
	d := xxhash.NewWithSeed(7)
	io.Copy(d, strings.NewReader("hello, world of hashes and more than thirty-two bytes"))
	c := *d
	d.WriteString("!")
	fmt.Println(c.Sum64(), d.Sum64(), d.Size(), d.BlockSize())
	b, err := d.MarshalBinary()
	e := xxhash.New()
	fmt.Println(err, len(b), e.UnmarshalBinary(b), e.Sum64() == d.Sum64())
	buf := []byte("x")
	fmt.Println(d.Sum(buf))
	var h hash.Hash64 = e
	_, ok := h.(encoding.BinaryMarshaler)
	h.Reset()
	fmt.Println(ok, h.Sum64(), e.UnmarshalBinary([]byte("no")))
}
