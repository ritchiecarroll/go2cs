// EmbedNamedAsType calls pointer methods promoted through an embedded field that has the name of its own struct, `type Header
// struct{ in.Header }`, from types with other names. C# has no member named like its type, so the field is ΔHeader, and the
// walk has to say so at that hop: go-message's mail.InlineHeader over message.Header over textproto.Header.
package main

import (
	"fmt"

	"EmbedNamedAsType/in"
	"EmbedNamedAsType/mid"
)

type Inline struct{ mid.Header }

type Header struct{ mid.Header }

type Deep struct{ *Inline }

type Base struct{ mid.Base }

type Wrap struct{ Header }

type Both struct {
	Wrap
	name string
}

func (b *Both) fill() *Both {
	b.Set("both", b.name)
	b.Wrap.Set("wrap", "")
	b.Header.Set("head", "")
	return b
}

type Holder struct {
	Head Header
	Ptr  *Header
}

func initInline(h *Inline) {
	h.Set("a", "1")
	(*h).Set("b", "2")
	h.Header.Set("c", "3")
	h.Header.Header.Set("d", "4")
	if h.Len() > 3 {
		f := h.Set
		f("e", "5")
		defer h.Set("f", "6")
	}
	add(&h.Header)
	add2(&h.Header.Header)
}

func add(h *mid.Header)  { h.Set("g", "7") }
func add2(h *in.Header)  { h.Set("h", "8") }
func (h *Header) own()   { h.Set("own", fmt.Sprint(h.Len())); h.Header.Header.Set("x", "y") }
func value(h Header) int { h.Set("copy", ""); return h.Len() }

type setter interface {
	Set(k, v string)
	Len() int
}

func main() {
	i := &Inline{}
	initInline(i)
	fmt.Println(i.All(), i.Text())
	var h Header
	h.own()
	h.Set("z", "0")
	fmt.Println(value(h), h.All(), h.Header.All(), h.Text())
	d := Deep{i}
	d.Set("deep", "")
	(&d).Set("deeper", "")
	fmt.Println(d.Len(), i.Len())
	o := Holder{Ptr: &h}
	o.Head.Set("q", "r")
	o.Ptr.Set("s", "t")
	(&o).Head.Set("u", "v")
	fmt.Println(o.Head.All(), h.All())
	for _, s := range []setter{i, &h, d, &o.Head} {
		s.Set("i", "")
		fmt.Print(s.Len(), " ")
	}
	m := (*Inline).Set
	m(i, "m", "")
	arr := []Inline{{}, {}}
	arr[1].Set("arr", "")
	p := &arr[1]
	p.Set("p", "")
	b := Base{mid.Base{Base: &in.Base{}}}
	b.Inc()
	(&b).Inc()
	fmt.Println(i.Len(), arr[1].All(), b.N, b.Base.Base.N)
	fmt.Printf("%+v\n", h)
	w := Both{name: "n"}
	w.Set("w", "")
	fmt.Println(w.fill().Len(), w.All(), w.Text())
	bs := map[string]*Both{"b": &w}
	bs["b"].Set("m", "")
	f := bs["b"].Len
	fmt.Println(f(), new(Wrap).Len(), (*Both).Len(&w))
}
