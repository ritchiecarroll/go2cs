package main

import (
	stdjson "encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/dolthub/maphash"
	"github.com/dolthub/swiss"
	"github.com/puzpuzpuz/xsync/v3"
	sjson "github.com/segmentio/encoding/json"
	"github.com/segmentio/encoding/proto"
)

type level float64
type name string
type small int8
type color uint8

func (c color) MarshalText() ([]byte, error) { return []byte(fmt.Sprintf("c%d", uint8(c))), nil }
func (c *color) UnmarshalText(b []byte) error {
	_, err := fmt.Sscanf(string(b), "c%d", (*uint8)(c))
	return err
}

type embedded struct {
	E1 int    `json:"e1"`
	E2 string `json:"e2,omitempty"`
}
type rec struct {
	embedded
	N    name               `json:"n"`
	L    level              `json:"l"`
	S    small              `json:"s,string"`
	C    color              `json:"c"`
	Any  any                `json:"any"`
	M    map[name]level     `json:"m"`
	MC   map[color]small    `json:"mc"`
	Ls   []level            `json:"ls"`
	Arr  [3]small           `json:"arr"`
	P    *rec               `json:"p,omitempty"`
	PP   **level            `json:"pp"`
	B    []byte             `json:"b"`
	Raw  stdjson.RawMessage `json:"raw"`
	Skip func()             `json:"-"`
	F32  float32            `json:"f32"`
	U    uint64             `json:"u"`
	Bo   bool               `json:"bo"`
}

type msg struct {
	A int64    `protobuf:"varint,1,opt,name=a" thrift:"1"`
	B string   `protobuf:"bytes,2,opt,name=b" thrift:"2"`
	C []string `protobuf:"bytes,3,rep,name=c" thrift:"3"`
	D float64  `protobuf:"fixed64,4,opt,name=d" thrift:"4"`
}

func show(tag string, v any, err error) { fmt.Printf("%s %v %v\n", tag, v, err) }

func main() {
	l := level(-2.5)
	pl := &l
	r := rec{embedded: embedded{E1: 300}, N: "q<>&\u2028", L: 1e21, S: -7, C: 9, Any: map[string]any{"z": level(300), "a": []any{small(1), name("x"), nil, 1.5}},
		M: map[name]level{"b": 257, "a": 0.1}, MC: map[color]small{3: 4, 2: 5}, Ls: []level{0, 128, 1e-7}, Arr: [3]small{1, -2, 3}, PP: &pl,
		B: []byte("hello"), Raw: stdjson.RawMessage(`{"k":[1,2]}`), F32: 3.1415927, U: 1<<63 + 1, Bo: true}
	r.P = &rec{N: "inner", PP: &pl, Raw: stdjson.RawMessage("null")}
	want, err := stdjson.Marshal(&r)
	show("std", string(want), err)
	for _, c := range []struct {
		n string
		m func(any) ([]byte, error)
		u func([]byte, any) error
	}{{"segment", sjson.Marshal, sjson.Unmarshal}} {
		b, err := c.m(&r)
		show(c.n, string(b) == string(want), err)
		b, err = c.m(r)
		show(c.n, len(b), err)
		var back rec
		err = c.u(want, &back)
		show(c.n, fmt.Sprint(back.N, back.L, back.S, back.C, back.Any, back.M, back.MC, back.Ls, back.Arr, back.P.N, **back.PP, string(back.B), string(back.Raw), back.F32, back.U, back.Bo, back.E1), err)
		var a any
		show(c.n, a, c.u([]byte(`{"x":[1,300.5,"s",true,null,{"y":-9}]}`), &a))
		show(c.n, a, nil)
		for _, v := range []any{l, name("w"), small(3), []any{l, &l, pl}, map[string]level{"k": 500}, [2]level{1, 2}, struct{ X any }{l}, &r.Ls, color(8), nil, (*rec)(nil)} {
			b, err := c.m(v)
			show(c.n, string(b), err)
		}
		var bad struct{ N small }
		show(c.n, bad, c.u([]byte(`{"N":"text"}`), &bad))
	}
	m := msg{A: 300, B: "x", C: []string{"p", "qq"}, D: 256.25}
	pb, err := proto.Marshal(&m)
	show("proto", fmt.Sprintf("%x", pb), err)
	var m2 msg
	err = proto.Unmarshal(pb, &m2)
	show("proto", m2, err)
	h := maphash.NewHasher[name]()
	fmt.Println(h.Hash("a") == h.Hash("a"), h.Hash("a") == h.Hash("b"))
	h2 := maphash.NewHasher[struct {
		A int
		B string
	}]()
	fmt.Println(h2.Hash(struct {
		A int
		B string
	}{1, "x"}) == h2.Hash(struct {
		A int
		B string
	}{1, strings.Repeat("x", 1)}))
	sw := swiss.NewMap[name, level](8)
	for i := 0; i < 1000; i++ {
		sw.Put(name(fmt.Sprint(i)), level(i))
	}
	for i := 0; i < 1000; i += 3 {
		sw.Delete(name(fmt.Sprint(i)))
	}
	var sum level
	sw.Iter(func(k name, v level) bool { sum += v; return false })
	fmt.Println(sw.Count(), sum)
	xm := xsync.NewMapOf[name, level]()
	for i := 0; i < 500; i++ {
		xm.Store(name(fmt.Sprint(i%100)), level(i))
	}
	var ks []string
	xm.Range(func(k name, v level) bool { ks = append(ks, fmt.Sprint(k, v)); return true })
	sort.Strings(ks)
	fmt.Println(xm.Size(), ks[:5])
	c := xsync.NewCounter()
	c.Add(41)
	c.Inc()
	fmt.Println(c.Value())
}
