package main

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"strings"

	"github.com/andybalholm/brotli"
	"github.com/cespare/xxhash/v2"
	"github.com/golang/snappy"
	"github.com/klauspost/compress/flate"
	"github.com/klauspost/compress/gzip"
	"github.com/klauspost/compress/s2"
	"github.com/klauspost/compress/zstd"
	"github.com/pierrec/lz4/v4"
	"github.com/ulikunitz/xz"
)

func main() {
	r := rand.New(rand.NewPCG(3, 4))
	random := make([]byte, 100000)
	for i := range random {
		random[i] = byte(r.Uint32())
	}
	mixed := []byte(strings.Repeat("the quick brown fox jumps over the lazy dog. ", 3000))
	for i := 0; i < len(mixed); i += 97 {
		mixed[i] = byte(r.IntN(256))
	}
	for name, data := range map[string][]byte{"empty": {}} {
		_, _ = name, data
	}
	for _, in := range []struct {
		name string
		data []byte
	}{{"empty", nil}, {"short", []byte("abc")}, {"zeros", make([]byte, 300000)}, {"random", random}, {"mixed", mixed}} {
		check := func(kind string, packed, back []byte, err error) {
			fmt.Printf("%s %s %d %x ok=%v %v\n", in.name, kind, len(packed), sha256.Sum256(packed), bytes.Equal(back, in.data), err)
		}
		for _, l := range []zstd.EncoderLevel{zstd.SpeedFastest, zstd.SpeedDefault, zstd.SpeedBestCompression} {
			e, _ := zstd.NewWriter(nil, zstd.WithEncoderLevel(l), zstd.WithEncoderConcurrency(1))
			p := e.EncodeAll(in.data, nil)
			d, _ := zstd.NewReader(nil, zstd.WithDecoderConcurrency(1))
			b, err := d.DecodeAll(p, nil)
			check("zstd"+l.String(), p, b, err)
			d.Close()
		}
		p := s2.EncodeBetter(nil, in.data)
		b, err := s2.Decode(nil, p)
		check("s2", p, b, err)
		p = snappy.Encode(nil, in.data)
		b, err = snappy.Decode(nil, p)
		check("snappy", p, b, err)
		for _, l := range []int{1, 5, 9, -2} {
			var buf bytes.Buffer
			w, _ := flate.NewWriter(&buf, l)
			w.Write(in.data)
			w.Close()
			p := append([]byte(nil), buf.Bytes()...)
			b, err := io.ReadAll(flate.NewReader(&buf))
			check(fmt.Sprint("flate", l), p, b, err)
		}
		var buf bytes.Buffer
		gw := gzip.NewWriter(&buf)
		gw.Write(in.data)
		gw.Close()
		p = append([]byte(nil), buf.Bytes()...)
		gr, _ := gzip.NewReader(&buf)
		b, err = io.ReadAll(gr)
		check("gzip", p, b, err)
		for _, q := range []int{1, 5, 11} {
			buf.Reset()
			w := brotli.NewWriterLevel(&buf, q)
			w.Write(in.data)
			w.Close()
			p := append([]byte(nil), buf.Bytes()...)
			b, err := io.ReadAll(brotli.NewReader(&buf))
			check(fmt.Sprint("brotli", q), p, b, err)
		}
		buf.Reset()
		lw := lz4.NewWriter(&buf)
		lw.Apply(lz4.CompressionLevelOption(lz4.Level5), lz4.ConcurrencyOption(1))
		lw.Write(in.data)
		lw.Close()
		p = append([]byte(nil), buf.Bytes()...)
		b, err = io.ReadAll(lz4.NewReader(&buf))
		check("lz4", p, b, err)
		buf.Reset()
		xw, _ := xz.NewWriter(&buf)
		xw.Write(in.data)
		xw.Close()
		p = append([]byte(nil), buf.Bytes()...)
		xr, err := xz.NewReader(&buf)
		b, err2 := io.ReadAll(xr)
		check("xz", p, b, errors.Join(err, err2))
		fmt.Println(in.name, xxhash.Sum64(in.data))
	}
	d, _ := zstd.NewReader(nil)
	_, err := d.DecodeAll([]byte("garbage!"), nil)
	fmt.Println(err, errors.Is(err, zstd.ErrMagicMismatch))
	_, err = snappy.Decode(nil, []byte{0xff, 0xff, 0xff})
	fmt.Println(err)
	_, err = io.ReadAll(brotli.NewReader(strings.NewReader("\xff\xff\xff")))
	fmt.Println(err)
}
