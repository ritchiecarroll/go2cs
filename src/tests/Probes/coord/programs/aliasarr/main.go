package main

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const trailerLen = 5

type Trailer = [trailerLen]byte
type Key = [sha256.Size]byte
type Hash = [8]uint32
type raw = [4]uint64

func makeTrailer(blockType byte, checksum uint32) (t Trailer) { // pebble v2
	t[0] = blockType
	binary.LittleEndian.PutUint32(t[1:5], checksum)
	return t
}

func fileCacheKey(id []byte) (ret Key) { // wazero
	s := sha256.New()
	s.Write(id)
	binary.LittleEndian.PutUint64(ret[:8], 77)
	s.Write(ret[:8])
	s.Sum(ret[:0])
	return
}

func vortex(x []uint32) Hash { // gnark-crypto
	var (
		res   Hash
		state [24]uint32
	)
	for i := range state {
		state[i] = x[i%len(x)] + uint32(i)
	}
	copy(res[:], state[:])
	return res
}

func th(b []byte) (out [4]byte) { copy(out[:], b); return out }

func mul(out *raw, a uint64) { out[0], out[3] = a, a*2 }

func fromMont(a uint64) (out raw) { mul(&out, a); return } // circl

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", r)
		}
	}()
	f()
}

func main() {
	try("pebble", func() { fmt.Println("pebble", makeTrailer(3, 0x01020304)) })
	try("wazero", func() { k := fileCacheKey([]byte("id")); fmt.Printf("wazero %x\n", k[:]) })
	try("gnark", func() { fmt.Println("gnark", vortex([]uint32{5, 6, 7})) })
	try("geth", func() { fmt.Println("geth", th([]byte{1, 2, 3, 4, 5})) })
	try("circl", func() { fmt.Println("circl", fromMont(9)) })
}
