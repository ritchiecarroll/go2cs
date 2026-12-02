package main

import (
	"encoding/binary"
	"fmt"
)

// klauspost/compress's internal/le (purego): a slice bound of an integer TYPE PARAMETER.
type Indexer interface {
	int | int8 | int16 | int32 | int64 | uint | uint8 | uint16 | uint32 | uint64
}

func Load8[I Indexer](b []byte, i I) byte { return b[i] }

func Load16[I Indexer](b []byte, i I) uint16 { return binary.LittleEndian.Uint16(b[i:]) }

func Window[I Indexer](b []byte, lo, hi I) []byte { return b[lo:hi] }

func Capped[I Indexer](b []byte, lo, hi, max I) []byte { return b[lo:hi:max] }

func main() {
	b := []byte{1, 2, 3, 4, 5, 6}
	fmt.Println(Load8(b, uint8(2)), Load16(b, int64(1)), Load16(b, uint32(4)))
	fmt.Println(Window(b, 1, 4), Window(b, uint16(0), uint16(2)))
	c := Capped(b, int8(1), int8(3), int8(5))
	fmt.Println(c, len(c), cap(c))
}
