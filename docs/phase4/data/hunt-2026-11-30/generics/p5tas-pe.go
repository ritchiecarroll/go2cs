package main

import (
	"fmt"
	"time"
)

type myStr string

type myInt int

const (
	ks        = "k"
	kt  myStr = "t"
	ki  myInt = 4
	kd        = 2 * time.Second
	big       = 1 << 40
)

func nstr[S ~[]myStr](s S) S                   { return append(s, "x", ks, kt, ks+"y") }
func plainN(s []myStr) []myStr                 { return append(s, "x", ks, kt, ks+"y") }
func typed[S ~[]myInt](s S) S                  { return append(s, ki, ki+1, 2) }
func dur[S ~[]time.Duration](s S) S            { return append(s, kd, time.Second, 5) }
func plainD(s []time.Duration) []time.Duration { return append(s, kd, time.Second, 5) }
func i64[S ~[]int64](s S) S                    { return append(s, big, 1<<62) }
func u8[S ~[]uint8](s S, v uint8) S            { return append(s, 255, v, 'a'-'A') }
func f32[S ~[]float32](s S) S                  { return append(s, 1.5, 1/3.0, 2) }
func str2[S ~[]string](s S, v string) S {
	return append(s, v, "lit"+ks, `raw"q`)
}

func main() {
	fmt.Println(nstr([]myStr{"a"}), plainN(nil), typed([]myInt{1}))
	fmt.Println(dur([]time.Duration{1}), plainD(nil), i64([]int64{0}))
	fmt.Println(u8([]uint8{1}, 7), f32([]float32{0}), str2([]string{"a"}, "v"))
}
