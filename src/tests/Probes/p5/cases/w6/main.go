package main

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/RoaringBitmap/roaring/v2"
	"github.com/RoaringBitmap/roaring/v2/roaring64"
	"github.com/goccy/go-yaml"
	"github.com/gogo/protobuf/proto"
	"go.uber.org/dig"
)

type Color int32

const (
	Color_RED  Color = 0
	Color_BLUE Color = 1
)

func (c Color) String() string { return [...]string{"RED", "BLUE"}[c] }

type Inner struct {
	X    *int32    `protobuf:"varint,1,opt,name=x" json:"x,omitempty"`
	Name string    `protobuf:"bytes,2,opt,name=name,proto3" json:"name,omitempty"`
	Fs   []float32 `protobuf:"fixed32,3,rep,packed,name=fs,proto3" json:"fs,omitempty"`
}

func (m *Inner) Reset()         { *m = Inner{} }
func (m *Inner) String() string { return proto.CompactTextString(m) }
func (*Inner) ProtoMessage()    {}

type Msg struct {
	Id   int64            `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Tags []string         `protobuf:"bytes,2,rep,name=tags,proto3" json:"tags,omitempty"`
	In   *Inner           `protobuf:"bytes,3,opt,name=in,proto3" json:"in,omitempty"`
	Ins  []*Inner         `protobuf:"bytes,4,rep,name=ins,proto3" json:"ins,omitempty"`
	M    map[string]int32 `protobuf:"bytes,5,rep,name=m,proto3" json:"m,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"varint,2,opt,name=value,proto3"`
	Mm   map[int32]*Inner `protobuf:"bytes,6,rep,name=mm,proto3" json:"mm,omitempty" protobuf_key:"varint,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
	C    Color            `protobuf:"varint,7,opt,name=c,proto3" json:"c,omitempty"`
	Raw  []byte           `protobuf:"bytes,8,opt,name=raw,proto3" json:"raw,omitempty"`
	Z    []int32          `protobuf:"zigzag32,9,rep,packed,name=z,proto3" json:"z,omitempty"`
	D    float64          `protobuf:"fixed64,10,opt,name=d,proto3" json:"d,omitempty"`
	B    bool             `protobuf:"varint,11,opt,name=b,proto3" json:"b,omitempty"`
}

func (m *Msg) Reset()         { *m = Msg{} }
func (m *Msg) String() string { return proto.CompactTextString(m) }
func (*Msg) ProtoMessage()    {}

type person struct {
	ID   string
	Name string
	Age  int
}
type ycfg struct {
	A int              `yaml:"a"`
	B []string         `yaml:"b"`
	C map[string]*ycfg `yaml:"c,omitempty"`
	D *float64         `yaml:"d"`
	E any              `yaml:"e"`
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.SplitN(fmt.Sprint(r), "\n", 2)[0])
		}
	}()
	f()
}

func main() {
	try("gogo", func() {
		x := int32(-7)
		m := &Msg{Id: 1 << 40, Tags: []string{"a", "é"}, In: &Inner{X: &x, Name: "n", Fs: []float32{1.5, -2}}, Ins: []*Inner{{Name: "p"}, {}},
			M: map[string]int32{"k": 5}, Mm: map[int32]*Inner{3: {Name: "q"}}, C: Color_BLUE, Raw: []byte{0, 255}, Z: []int32{-1, 1, 300}, D: 2.25, B: true}
		b, err := proto.Marshal(m)
		fmt.Printf("%d %x %v %d\n", len(b), b, err, proto.Size(m))
		var d Msg
		fmt.Println(proto.Unmarshal(b, &d), proto.Equal(m, &d))
		fmt.Println(proto.CompactTextString(&d))
		c := proto.Clone(m).(*Msg)
		*c.In.X = 9
		c.Tags[0] = "zz"
		fmt.Println(*m.In.X, m.Tags, proto.Equal(m, c))
		proto.Merge(c, &Msg{Tags: []string{"mm"}, M: map[string]int32{"j": 1}, In: &Inner{Name: "over"}})
		fmt.Println(c.Tags, len(c.M), c.In.Name, *c.In.X)
		var t Msg
		fmt.Println(proto.UnmarshalText(`id: 5 tags: "u" in < x: 3 fs: 1 > mm: <key: 1 value: <name: "w">> c: 1`, &t), t.Id, t.Tags, *t.In.X, t.In.Fs, t.Mm[1].Name, t.C)
	})
	try("roaring", func() {
		a, b := roaring.New(), roaring.New()
		for i := uint32(0); i < 300000; i += 3 {
			a.Add(i)
		}
		b.AddRange(1000, 200000)
		b.RunOptimize()
		x := roaring.And(a, b)
		y := roaring.Xor(a, b)
		fmt.Println(x.GetCardinality(), y.GetCardinality(), roaring.Or(a, b).Maximum(), roaring.AndNot(b, a).Rank(5000))
		var buf bytes.Buffer
		n, err := y.WriteTo(&buf)
		fmt.Println(n, err)
		z := roaring.New()
		_, err = z.FromBuffer(buf.Bytes())
		fmt.Println(err, z.Equals(y), z.GetCardinality())
		f, _ := y.Freeze()
		w := roaring.New()
		fmt.Println(len(f), w.FrozenView(f), w.Equals(y))
		r6 := roaring64.BitmapOf(1, 1<<40, 1<<63)
		bs, err := r6.ToBytes()
		fmt.Println(len(bs), err, r6.ToArray())
	})
	try("yaml", func() {
		var c ycfg
		err := yaml.Unmarshal([]byte("a: 1\nb: [x, 'y z']\nc:\n  k: {a: 2, d: 1.5, e: [1, two, {z: 3}]}\ne: |\n  multi\n  line\n"), &c)
		fmt.Println(err, c.A, c.B, c.C["k"].A, *c.C["k"].D, c.C["k"].E, c.D == nil, c.E)
		b, err := yaml.Marshal(&c)
		fmt.Println(string(b), err)
		fmt.Println(yaml.Unmarshal([]byte("a: [1"), &c) != nil)
	})
	try("dig", func() {
		c := dig.New()
		fmt.Println(c.Provide(func() *person { return &person{Name: "dep"} }), c.Provide(func(p *person) (*ycfg, error) { return &ycfg{A: len(p.Name)}, nil }))
		fmt.Println(c.Invoke(func(y *ycfg, p *person) { fmt.Println(y.A, p.Name) }))
		fmt.Println(c.Invoke(func(f float64) {}) != nil)
	})
}
