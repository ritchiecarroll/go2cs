package main

import (
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"math/big"
	"math/rand/v2"
	"os"
	"strings"
	"time"
	"unicode/utf8"
)

type Number interface {
	~int | ~int64 | ~float64
}

type Matrix[T Number] struct {
	rows, cols int
	data       []T
}

func New[T Number](r, c int, f func(i, j int) T) *Matrix[T] {
	m := &Matrix[T]{r, c, make([]T, r*c)}
	for i := range r {
		for j := range c {
			*m.At(i, j) = f(i, j)
		}
	}
	return m
}

func (m *Matrix[T]) At(i, j int) *T { return &m.data[i*m.cols+j] }

func (m *Matrix[T]) Mul(o *Matrix[T]) (res *Matrix[T], err error) {
	if m.cols != o.rows {
		return nil, fmt.Errorf("shape %dx%d * %dx%d", m.rows, m.cols, o.rows, o.cols)
	}
	return New(m.rows, o.cols, func(i, j int) (sum T) {
		for k := range m.cols {
			sum += *m.At(i, k) * *o.At(k, j)
		}
		return
	}), nil
}

func (m Matrix[T]) String() string {
	var sb strings.Builder
	for i := range m.rows {
		fmt.Fprintln(&sb, m.data[i*m.cols:][:m.cols])
	}
	return sb.String()
}

type header struct {
	Magic   [4]byte
	Version uint16
	Flags   uint16
	Size    uint32
}

type countingReader struct {
	io.Reader
	n int64
}

func (c *countingReader) Read(p []byte) (n int, err error) {
	n, err = c.Reader.Read(p)
	c.n += int64(n)
	return
}

func readFrame(r io.Reader) (h header, body []byte, err error) {
	defer func() {
		if errors.Is(err, io.ErrUnexpectedEOF) {
			err = fmt.Errorf("short frame %q v%d: %w", h.Magic, h.Version, err)
		}
	}()
	if err = binary.Read(r, binary.BigEndian, &h); err != nil {
		return h, nil, err
	}
	body = make([]byte, h.Size)
	_, err = io.ReadFull(r, body)
	return h, body, err
}

type Weekday = time.Weekday

func main() {
	a := New(2, 3, func(i, j int) int { return i*3 + j })
	b := New(3, 2, func(i, j int) int { return i - j })
	c, err := a.Mul(b)
	fmt.Print(c, err, "\n")
	_, err = a.Mul(a)
	fmt.Println(err)
	fmt.Printf("%v%T\n", *New(1, 2, func(i, j int) float64 { return float64(j) / 3 }), c)

	raw := []byte("GO2C\x00\x02\x00\x01\x00\x00\x00\x05helloxx")
	cr := &countingReader{Reader: strings.NewReader(string(raw))}
	h, body, err := readFrame(cr)
	fmt.Printf("%+v %s %v %d\n", h, body, err, cr.n)
	_, _, err = readFrame(strings.NewReader("GO2C\x00\x07\x00\x01\x00\x00\x00\x05he"))
	fmt.Println(err)
	fmt.Print(hex.Dump(raw))
	fmt.Printf("%08x\n", crc32.ChecksumIEEE(raw))

	f := big.NewInt(1)
	for i := int64(2); i <= 30; i++ {
		f.Mul(f, big.NewInt(i))
	}
	fmt.Println(f, new(big.Rat).SetFrac64(6, -8))

	rng := rand.New(rand.NewPCG(1, 2))
	fmt.Println(rng.IntN(100), rng.IntN(100), rng.Perm(5))

	cr2 := csv.NewReader(strings.NewReader("name,qty\n\"a, b\",3\nc,\"4\"\"\"\nbad\n"))
	for {
		rec, err := cr2.Read()
		if err == io.EOF {
			break
		}
		var pe *csv.ParseError
		if errors.As(err, &pe) {
			fmt.Println(pe.Line, pe.Err, rec)
			continue
		}
		fmt.Printf("%q\n", rec)
	}
	d := time.Date(2024, 2, 28, 23, 0, 0, 0, time.UTC).Add(25 * time.Hour)
	fmt.Println(d.Format(time.RFC1123), d.YearDay(), Weekday(3), d.AddDate(1, 0, 0).Format("Jan _2 2006"))
	s := "héllo, 世界\xff"
	for i, r := range s {
		if r > 127 {
			fmt.Print(i, ":", string(r), utf8.RuneLen(r), " ")
		}
	}
	fmt.Println(len(s), utf8.ValidString(s), strings.ToTitle(s[:6]))
	if len(os.Args) > 5 {
		os.Exit(3)
	}
	var np *Matrix[int]
	defer fmt.Println("deferred before crash")
	fmt.Println(np.rows)
}
