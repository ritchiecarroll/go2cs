// A struct laid over bytes holds its arrays in its own memory. A field of a named array type, `Src addr` with `type addr [4]byte`, is
// that type all the same: read as a value, boxed, compared, stored, with its methods, through its address and by reflection.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"unsafe"
)

type addr [4]byte

func (a addr) String() string               { return fmt.Sprintf("%d.%d.%d.%d", a[0], a[1], a[2], a[3]) }
func (a addr) MarshalText() ([]byte, error) { return []byte("ip:" + a.String()), nil }
func (a addr) IsZero() bool                 { return a == addr{} }
func (a addr) With(i int, v byte) addr      { a[i] = v; return a }
func (a *addr) Inc()                        { a[3]++ }
func (a *addr) Load(s string) (*addr, error) {
	if len(s) != 4 {
		return a, errors.New("want 4")
	}
	copy(a[:], s)
	return a, nil
}

type be16 [2]byte

func (b be16) U() uint16     { return uint16(b[0])<<8 | uint16(b[1]) }
func (b *be16) Set(v uint16) { b[0], b[1] = byte(v>>8), byte(v) }

type words [2]uint32
type inner struct{ Net, Mask addr }
type header struct {
	Ver, TTL byte
	Len      be16
	Src, Dst addr
	In       inner
	W        words
	Plain    [4]byte
	Tab      [2]inner
}
type Stringer interface{ String() string }

func parse(b []byte) *header    { return (*header)(unsafe.Pointer(&b[0])) }
func pair(a addr) (addr, error) { return a.With(0, 1), nil }
func take(xs ...fmt.Stringer) (s string) {
	for _, x := range xs {
		s += x.String() + ";"
	}
	return
}
func ptr(a *addr) *byte              { a[0]++; return &a[1] }
func gen[T fmt.Stringer](x T) string { return "<" + x.String() + ">" }

func headers() {
	b := make([]byte, 64)
	for i := range b {
		b[i] = byte(i)
	}
	h := parse(b)
	fmt.Println(h.Src, h.Src.String(), h.Src.IsZero(), h.Src.With(1, 99), h.Src, h.Len.U())
	h.Len.Set(0x0a0b)
	h.Src.Inc()
	p, err := h.Dst.Load("abcd")
	p[0]++
	*ptr(&h.In.Net) = 200
	fmt.Println(b[:28], *p, err, p == &h.Dst)
	a := h.Src
	a[0] = 42
	h.Dst = a
	h.In.Mask = a.With(3, 7)
	h.Src, h.In.Net = h.In.Net, h.Src
	h.Plain = a
	h.Tab[1].Mask = a
	h.Tab[1].Net.Inc()
	fmt.Println(b, take(h.Src, h.Tab[1].Mask, &h.Dst), gen(h.Dst), gen(&h.In.Net))
	fmt.Println(h.Src == h.Dst, h.Dst == a, a == h.Dst, h.Dst != addr{42, 5, 6, 8}, h.Plain == h.Dst, addr(h.Plain))
	switch h.Dst {
	case addr{1}:
		fmt.Println("one")
	case a:
		fmt.Println("a")
	}
	m := map[addr]string{h.Dst: "dst"}
	m[h.Src] = "src"
	fmt.Println(m[a], len(m), m)
	f, g := h.Src.String, h.Src.Inc
	g()
	h.Src.Inc()
	fmt.Println(f(), h.Src)
	g2 := (*addr).Inc
	g2(&h.Src)
	fmt.Println(addr.IsZero(h.Src), h.Src[3], len(h.Src), string(h.Dst[:2]) == "*\x05", h.W, h.W[1])
	x := inner{Net: a, Mask: h.Src}
	y := *h
	y.Src[0]++
	h.Tab[0] = x
	fmt.Println(x, y.Src == h.Src, y.Tab[1], h.Tab, h.Tab[0].Net)
	for i, v := range h.Src {
		if i == 3 {
			fmt.Println(v)
		}
	}
	js, err := json.Marshal(h)
	fmt.Println(string(js), err)
	fmt.Printf("%+v %T %T\n", *h, h.W, &h.Src)
	v := reflect.ValueOf(h).Elem()
	for i := range v.NumField() {
		fmt.Print(v.Type().Field(i).Name, " ", v.Field(i).Type(), " ", v.Field(i).Type().NumMethod(), ";")
	}
	fmt.Println()
	sf := v.FieldByName("Src")
	sf.Set(reflect.ValueOf(addr{9, 9, 9, 9}))
	sf.Index(1).SetUint(8)
	sf.Addr().Interface().(*addr).Inc()
	fmt.Println(sf.Interface().(Stringer).String(), b[4:8], sf.Addr().MethodByName("String").Call(nil)[0], sf.Slice(1, 3).Bytes())
	copy(h.Src[:], "zz")
	c := h.Src
	var ip *addr = &h.Src
	*ip = addr{}
	fmt.Println(h.Src.IsZero(), c, b[4:8], *ip)
	defer func() { fmt.Println(recover(), h.Src) }()
	defer h.Src.Inc()
	i := 7
	h.Src[i%5+2]++
}

func main() {
	headers()
	locals()
	frames()
	nested()
	wires()
}
