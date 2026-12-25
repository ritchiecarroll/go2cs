package main

import (
	"fmt"
	"sort"
	"strings"

	"github.com/buger/jsonparser"
	"github.com/d5/tengo/v2"
	"github.com/expr-lang/expr"
	"github.com/tidwall/btree"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/ugorji/go/codec"
	"github.com/valyala/fastjson"
	"github.com/vmihailenco/msgpack/v5"
)

type level float64
type name string
type inner struct {
	X  int32
	Y  *float32
	Zs []uint16
}
type rec struct {
	ID    int64             `codec:"id" msgpack:"id"`
	Name  name              `codec:"name" msgpack:"name"`
	Lv    level             `codec:"lv" msgpack:"lv"`
	Tags  []string          `codec:"tags" msgpack:"tags"`
	M     map[string]int    `codec:"m" msgpack:"m"`
	In    *inner            `codec:"in" msgpack:"in"`
	Arr   [3]int8           `codec:"arr" msgpack:"arr"`
	Any   interface{}       `codec:"any" msgpack:"any"`
	Raw   []byte            `codec:"raw" msgpack:"raw"`
	Mm    map[name][]level  `codec:"mm" msgpack:"mm"`
	OK    bool              `codec:"ok" msgpack:"ok"`
	U8    uint8             `codec:"u8" msgpack:"u8"`
	F32   float32           `codec:"f32" msgpack:"f32"`
	Empty map[string]string `codec:"empty,omitempty" msgpack:"empty,omitempty"`
}

func try(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(name, "PANIC", strings.SplitN(fmt.Sprint(r), "\n", 2)[0])
		}
	}()
	f()
}

func show(tag string, r rec) {
	fmt.Println(tag, r.ID, r.Name, r.Lv, r.Tags, r.M, r.Arr, r.Any, r.Raw, r.Mm, r.OK, r.U8, r.F32, len(r.Empty))
	if r.In != nil {
		fmt.Println(tag, "in", r.In.X, r.In.Y != nil && *r.In.Y == 1.5, r.In.Zs)
	}
}

func main() {
	y := float32(1.5)
	src := rec{ID: -5, Name: "né", Lv: 2.25, Tags: []string{"a", "b"}, M: map[string]int{"k": 7}, In: &inner{9, &y, []uint16{1, 65535}},
		Arr: [3]int8{1, -2, 3}, Any: map[string]interface{}{"q": "w"}, Raw: []byte{1, 2, 3}, Mm: map[name][]level{"z": {1, 2.5}}, OK: true, U8: 200, F32: 0.1}
	for _, h := range []struct {
		n string
		h codec.Handle
	}{{"json", func() codec.Handle { h := new(codec.JsonHandle); h.Canonical = true; return h }()},
		{"cbor", func() codec.Handle { h := new(codec.CborHandle); h.Canonical = true; return h }()},
		{"msgpack", func() codec.Handle { h := new(codec.MsgpackHandle); h.Canonical = true; h.WriteExt = true; return h }()},
		{"binc", func() codec.Handle { h := new(codec.BincHandle); h.Canonical = true; return h }()},
		{"simple", func() codec.Handle { h := new(codec.SimpleHandle); h.Canonical = true; return h }()}} {
		h := h
		try("codec "+h.n, func() {
			var b []byte
			err := codec.NewEncoderBytes(&b, h.h).Encode(&src)
			fmt.Printf("%s %d %q %v\n", h.n, len(b), b, err)
			var d rec
			err = codec.NewDecoderBytes(b, h.h).Decode(&d)
			fmt.Println(err)
			d.Any = nil
			show(h.n, d)
			var v interface{}
			err = codec.NewDecoderBytes(b, h.h).Decode(&v)
			fmt.Printf("%T %v\n", v, err)
			var ms map[string]interface{}
			err = codec.NewDecoderBytes(b, h.h).Decode(&ms)
			fmt.Println(len(ms), err)
			var fast []int64
			var fb []byte
			fmt.Println(codec.NewEncoderBytes(&fb, h.h).Encode([]int64{1, 2, 3}), codec.NewDecoderBytes(fb, h.h).Decode(&fast), fast)
		})
	}
	try("vmsg", func() {
		b, err := msgpack.Marshal(&src)
		fmt.Println(len(b), err)
		var d rec
		fmt.Println(msgpack.Unmarshal(b, &d))
		show("vmsg", d)
	})
	doc := `{"a":{"b":[1,2.5,"x\u00e9",{"c":true}]},"n":null,"s":"str"}`
	try("gjson", func() {
		r := gjson.Get(doc, "a.b.#")
		fmt.Println(r.Int(), gjson.Get(doc, "a.b.2").String(), gjson.Get(doc, "a.b.3.c").Bool(), gjson.GetBytes([]byte(doc), "a.b").Index, gjson.GetMany(doc, "s", "n", "a.b.1"))
		gjson.Parse(doc).ForEach(func(k, v gjson.Result) bool { fmt.Println(k, v.Type, v.Raw); return true })
		s, err := sjson.Set(doc, "a.b.1", map[string]int{"z": 1})
		fmt.Println(s, err)
		bs, err := sjson.SetBytes([]byte(doc), "new.deep", 3.5)
		fmt.Println(string(bs), err)
		s, err = sjson.Delete(doc, "a")
		fmt.Println(s, err)
	})
	try("fastjson", func() {
		var p fastjson.Parser
		v, err := p.Parse(doc)
		fmt.Println(err, v.GetFloat64("a", "b", "1"), string(v.GetStringBytes("a", "b", "2")), v.Get("n").Type())
		v.Set("s", fastjson.MustParse(`[1,2]`))
		fmt.Println(v.String(), string(v.MarshalTo([]byte("p:"))))
	})
	try("jsonparser", func() {
		v, t, off, err := jsonparser.Get([]byte(doc), "a", "b", "[1]")
		fmt.Println(string(v), t, off, err)
		s, err := jsonparser.GetString([]byte(doc), "a", "b", "[2]")
		fmt.Println(s, err)
		fmt.Println(jsonparser.ObjectEach([]byte(doc), func(k, v []byte, t jsonparser.ValueType, o int) error {
			fmt.Println(string(k), string(v), t, o)
			return nil
		}))
	})
	try("tengo", func() {
		s := tengo.NewScript([]byte(`fib := func(n) { if n < 2 { return n }; return fib(n-1) + fib(n-2) }
out := {f: fib(18), l: [1, 2.5, "s"], m: x * 2}
each := ""
for k, v in {a: 1} { each += k + string(v) }`))
		_ = s.Add("x", 21)
		c, err := s.Run()
		if err != nil {
			fmt.Println(err)
			return
		}
		m := c.Get("out").Map()
		fmt.Println(m["f"], m["l"], m["m"], c.Get("each"))
	})
	try("expr", func() {
		env := map[string]interface{}{"recs": []rec{src, {ID: 8, Name: "b", Lv: 9}}, "f": func(a int, b float64) float64 { return float64(a) * b }}
		for _, e := range []string{`filter(recs, .Lv > 3)[0].ID`, `f(3, 1.5) + sum(map(recs, .ID))`, `"né" in map(recs, string(.Name))`, `recs[0].M["k"] ** 2`, `{"a": 1..3}`, `recs[9].ID`} {
			p, err := expr.Compile(e, expr.Env(env))
			if err != nil {
				fmt.Println("compile", err)
				continue
			}
			v, err := expr.Run(p, env)
			fmt.Printf("%v %T %v\n", v, v, err)
		}
	})
	try("btree", func() {
		var t btree.Map[string, level]
		for i := 0; i < 3000; i++ {
			t.Set(fmt.Sprint(i*7919%3001), level(i))
		}
		c := t.Copy()
		for i := 0; i < 3000; i += 2 {
			t.Delete(fmt.Sprint(i))
		}
		var ks []string
		t.Ascend("29", func(k string, v level) bool { ks = append(ks, k); return len(ks) < 5 })
		g := btree.NewBTreeG(func(a, b rec) bool { return a.ID < b.ID })
		g.Set(src)
		g.Set(rec{ID: 1})
		mn, _ := g.Min()
		fmt.Println(t.Len(), c.Len(), ks, sort.StringsAreSorted(t.Keys()), mn.Name)
	})
}
