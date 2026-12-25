package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/base64"
	"crypto/md5"
	"crypto/sha256"
	"fmt"
	"hash/crc32"
	"os"
	"sort"
	"strings"
	"time"
	"unsafe"
)

type Animal interface {
	Name() string
	Speak() string
}
type Walker interface{ Walk() int }
type AnimalWalker interface {
	Animal
	Walker
}
type base struct {
	name string
	legs int
}

func (b *base) Name() string { return b.name }
func (b base) Walk() int     { return b.legs }

type Dog struct {
	base
	tricks map[string]func(int) string
}
type Puppy struct {
	*Dog
	Age int
}

func (d *Dog) Speak() string  { return d.name + ": woof" }
func (p Puppy) Speak() string { return strings.ToLower(p.Dog.Speak()) + "?" }

type Temp float64
type byTemp []Temp

func (b byTemp) Len() int           { return len(b) }
func (b byTemp) Less(i, j int) bool { return b[i] < b[j] }
func (b byTemp) Swap(i, j int)      { b[i], b[j] = b[j], b[i] }

type Header struct {
	Magic   uint32
	Version uint16
	Flags   [2]uint8
	Size    int64
}

func apply(nums []int, fs ...func(int) int) []int {
	out := make([]int, len(nums))
	copy(out, nums)
	for _, f := range fs {
		for i := range out {
			out[i] = f(out[i])
		}
	}
	return out
}
func compose[A, B, C any](f func(A) B, g func(B) C) func(A) C { return func(a A) C { return g(f(a)) } }
func ptr[T any](v T) *T                                       { return &v }
func deferOrder() (s string) {
	for i := 0; i < 3; i++ {
		defer func() { s += fmt.Sprint(i) }()
	}
	x := 1
	defer fmt.Println("x was", x)
	x = 2
	return "r"
}
func early(n int) (res string) {
	defer func() {
		if res == "" {
			res = "empty"
		}
	}()
	if n > 1 {
		return "big"
	}
	return
}
func retry(n int, f func(try int) error) (err error) {
	for i := 1; i <= n; i++ {
		if err = f(i); err == nil {
			return nil
		}
	}
	return fmt.Errorf("after %d tries: %w", n, err)
}

func main() {
	d := &Dog{base: base{"Rex", 4}, tricks: map[string]func(int) string{"sit": func(n int) string { return strings.Repeat("sit ", n) }}}
	p := Puppy{d, 1}
	p.name = "Bit"
	p.legs--
	d.tricks["roll"] = func(int) string { return "roll" }
	zoo := []Animal{d, p, &p}
	for i, a := range zoo {
		w, ok := a.(Walker)
		_, aw := a.(AnimalWalker)
		fmt.Println(i, a.Name(), a.Speak(), ok, aw, w.Walk())
	}
	fmt.Println(d.tricks["sit"](2), p.tricks["roll"](0), d.tricks["none"] == nil, len(p.tricks))
	type pair struct {
		a, b any
	}
	type pairs []pair
	ps := pairs{{1, "x"}, {nil, 2.5}, {[]int{1}, map[string]int{"a": 1}}, {ptr(3) != nil, struct{}{}}}
	for _, q := range ps {
		fmt.Printf("%v|%T|%T\n", q, q.a, q.b)
	}
	temps := byTemp{30.5, -2, 15}
	sort.Sort(temps)
	fmt.Println(temps, sort.SearchFloat64s([]float64{1, 2, 3}, 2.5))
	fmt.Printf("%.1f %5.1f %v\n", temps[0], temps, temps[1:])
	fmt.Println(apply([]int{1, 2, 3}, func(i int) int { return i + 1 }, func(i int) int { return i * i }))
	f := compose(func(i int) string { return fmt.Sprint(i) }, func(s string) []byte { return []byte(s + "!") })
	fmt.Println(string(f(42)), deferOrder(), early(1), early(2))
	fmt.Println(retry(3, func(t int) error {
		if t < 3 {
			return fmt.Errorf("try %d", t)
		}
		return nil
	}), retry(2, func(t int) error { return os.ErrClosed }))
	var buf bytes.Buffer
	h := Header{0xCAFEBABE, 2, [2]uint8{1, 255}, -5}
	fmt.Println(binary.Write(&buf, binary.BigEndian, h), hex.EncodeToString(buf.Bytes()))
	var h2 Header
	fmt.Println(binary.Read(&buf, binary.BigEndian, &h2), h2 == h, binary.Size(h), unsafe.Sizeof(h))
	b8 := make([]byte, 8)
	binary.LittleEndian.PutUint32(b8[2:], 0x01020304)
	fmt.Println(b8, binary.BigEndian.Uint16(b8[2:4]), hex.Dump(b8[:4]))
	fmt.Printf("%x\n%x\n%08x\n", md5.Sum([]byte("hello")), sha256.Sum256([]byte("hello")), crc32.ChecksumIEEE([]byte("hello")))
	enc := base64.StdEncoding.EncodeToString([]byte("hello?>"))
	dec, err := base64.URLEncoding.DecodeString(enc)
	fmt.Println(enc, string(dec), err)
	loc := time.FixedZone("EST", -5*3600)
	t := time.Date(2023, 12, 31, 22, 15, 0, 5e8, loc)
	fmt.Println(t, t.UTC(), t.Unix(), t.Month(), int(t.Month()), t.Format("02/01/06 15:04:05.000 -0700"), t.IsZero())
	y, w := t.ISOWeek()
	fmt.Println(y, w, t.AddDate(0, 2, 0).Format(time.DateOnly), t.Equal(t.UTC()), t.UTC().After(t), t.Before(t.Add(1)))
	t2, err := time.Parse(time.RFC3339, "2024-02-30T10:00:00Z")
	fmt.Println(t2, err)
	t2, err = time.ParseInLocation("2006-01-02 15:04", "2024-02-29 10:00", loc)
	fmt.Println(t2, err, t2.Sub(t).Round(time.Hour), t2.Sub(t).String())
	x, y2 := 10, 3
	x, y2 = y2, x%y2
	x ^= y2
	x |= 1 << 4
	fmt.Println(x, y2, x&-x, x&^3, -x/3, uint32(-x))
	switch h := t.Hour(); {
	case h < 12:
		fmt.Println("am")
	case h < 24, h == 99:
		fmt.Println("pm")
	}
	var np *Dog
	var na Animal
	var nd Animal = np
	fmt.Println(np == nil, na == nil, nd == nil, nd != nil)
	pa := &[3]int{1, 2, 3}
	for i := range pa {
		pa[i] *= i
	}
	s2 := pa[:2]
	s2 = append(s2, 100)
	fmt.Println(*pa, len(pa), s2, pa[2])
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		_ = na.Name()
	}()
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		_ = any("s").(int)
	}()
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		var a Animal = d
		_ = a.(interface{ Fly() })
	}()
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		z := 0
		fmt.Println(1 / z)
	}()
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		s := []int{1}
		fmt.Println(s[:5])
	}()
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		n := -1
		_ = make([]int, n)
	}()
	func() {
		defer func() { fmt.Println("rec:", recover()) }()
		var c chan int
		close(c)
	}()
}
