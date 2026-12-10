package main

import (
	"fmt"
	"hash"
	"io"
)

// ShakeHash has the shape of x/crypto's sha3.ShakeHash: it embeds hash.Hash and
// io.Reader, so its method set also covers hash.XOF. C# inherits hash.XOF as a
// base so the upgrade below converts, and hash.Hash and hash.XOF each declare
// BlockSize and Reset.
type ShakeHash interface {
	hash.Hash
	io.Reader
	Clone() ShakeHash
}

type shake struct {
	resets int
	buf    []byte
}

func (s *shake) Write(p []byte) (int, error) {
	s.buf = append(s.buf, p...)
	return len(p), nil
}

func (s *shake) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = byte(len(s.buf) + i)
	}
	return len(p), nil
}

func (s *shake) Sum(b []byte) []byte { return append(b, byte(len(s.buf))) }
func (s *shake) Reset()              { s.buf = nil; s.resets++ }
func (s *shake) Size() int           { return 1 }
func (s *shake) BlockSize() int      { return 136 }

func (s *shake) Clone() ShakeHash {
	c := *s
	c.buf = append([]byte(nil), s.buf...)
	return &c
}

func main() {
	// Calls through ShakeHash itself.
	var h ShakeHash = &shake{}
	h.Write([]byte("abc"))
	fmt.Println(h.BlockSize(), h.Size(), h.Sum(nil))
	h.Reset()
	fmt.Println(h.Sum(nil))

	// The upgrade to hash.XOF, then the same members through it.
	var x hash.XOF = h
	x.Write([]byte("de"))
	fmt.Println(x.BlockSize())
	p := make([]byte, 3)
	x.Read(p)
	fmt.Println(p)
	x.Reset()

	// The same members through hash.Hash.
	var hh hash.Hash = h
	hh.Write([]byte("f"))
	fmt.Println(hh.BlockSize(), hh.Sum(nil))
	hh.Reset()

	// A dynamic upgrade from an empty interface.
	if u, ok := any(h).(hash.XOF); ok {
		fmt.Println("upgrade", u.BlockSize())
	}

	c := h.Clone()
	c.Write([]byte("z"))
	fmt.Println(c.Sum(nil), h.Sum(nil), h.(*shake).resets)
}
