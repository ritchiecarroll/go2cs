package main

import (
	"fmt"

	"P3RA/array"
	"P3RA/builtin"
	"P3RA/channel"
	ev "P3RA/event"
	"P3RA/fixed"
	"P3RA/in"
	"P3RA/internal"
	"P3RA/lock"
	"P3RA/object"
	"P3RA/plain"
	"P3RA/ref"
	"P3RA/slice"
	"P3RA/sstring"
	tokens "P3RA/token"
	"P3RA/use"
)

type Encoder interface{ Encode(subject string) string }

type token struct{ kind int }

type event struct{ kind int }

type parser struct{ current token }

func (p *parser) token() token { return p.current }

func (p *parser) event() event { return event{p.current.kind} }

type holder struct{ Encoder }

func all[E Encoder](es ...E) (out string) {
	for _, e := range es {
		out += e.Encode("g") + ";"
	}
	return
}

func first[E Encoder](e E) Encoder { return e }

func main() {
	{
		p := &plain.Enc{}
		list := []Encoder{p, plain.Plain{Name: "x"}, &plain.Plain{Name: "pp"}, plain.Func(func(s string) string { return "f " + s }), plain.Level(3),
			plain.Box[int]{V: 4}, plain.Box[string]{V: "s"}, &plain.Box[Encoder]{V: plain.Level(1)}, plain.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c plain.Coder = p
		var mine Encoder = c
		var a any = plain.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case plain.Plain:
			kind = "plain " + v.Name
		case plain.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{plain.Wrap(plain.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{plain.Level(3): 1, plain.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], plain.Default.Encode("d"))
		fmt.Println(all(p, p), all(plain.Level(1), plain.Level(2)), first[plain.Plain](plain.Plain{Name: "g"}), use.Hold(plain.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &ev.Enc{}
		list := []Encoder{p, ev.Plain{Name: "x"}, &ev.Plain{Name: "pp"}, ev.Func(func(s string) string { return "f " + s }), ev.Level(3),
			ev.Box[int]{V: 4}, ev.Box[string]{V: "s"}, &ev.Box[Encoder]{V: ev.Level(1)}, ev.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c ev.Coder = p
		var mine Encoder = c
		var a any = ev.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case ev.Plain:
			kind = "plain " + v.Name
		case ev.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{ev.Wrap(ev.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{ev.Level(3): 1, ev.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], ev.Default.Encode("d"))
		fmt.Println(all(p, p), all(ev.Level(1), ev.Level(2)), first[ev.Plain](ev.Plain{Name: "g"}), use.Hold(ev.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &object.Enc{}
		list := []Encoder{p, object.Plain{Name: "x"}, &object.Plain{Name: "pp"}, object.Func(func(s string) string { return "f " + s }), object.Level(3),
			object.Box[int]{V: 4}, object.Box[string]{V: "s"}, &object.Box[Encoder]{V: object.Level(1)}, object.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c object.Coder = p
		var mine Encoder = c
		var a any = object.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case object.Plain:
			kind = "plain " + v.Name
		case object.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{object.Wrap(object.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{object.Level(3): 1, object.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], object.Default.Encode("d"))
		fmt.Println(all(p, p), all(object.Level(1), object.Level(2)), first[object.Plain](object.Plain{Name: "g"}), use.Hold(object.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &lock.Enc{}
		list := []Encoder{p, lock.Plain{Name: "x"}, &lock.Plain{Name: "pp"}, lock.Func(func(s string) string { return "f " + s }), lock.Level(3),
			lock.Box[int]{V: 4}, lock.Box[string]{V: "s"}, &lock.Box[Encoder]{V: lock.Level(1)}, lock.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c lock.Coder = p
		var mine Encoder = c
		var a any = lock.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case lock.Plain:
			kind = "plain " + v.Name
		case lock.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{lock.Wrap(lock.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{lock.Level(3): 1, lock.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], lock.Default.Encode("d"))
		fmt.Println(all(p, p), all(lock.Level(1), lock.Level(2)), first[lock.Plain](lock.Plain{Name: "g"}), use.Hold(lock.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &fixed.Enc{}
		list := []Encoder{p, fixed.Plain{Name: "x"}, &fixed.Plain{Name: "pp"}, fixed.Func(func(s string) string { return "f " + s }), fixed.Level(3),
			fixed.Box[int]{V: 4}, fixed.Box[string]{V: "s"}, &fixed.Box[Encoder]{V: fixed.Level(1)}, fixed.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c fixed.Coder = p
		var mine Encoder = c
		var a any = fixed.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case fixed.Plain:
			kind = "plain " + v.Name
		case fixed.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{fixed.Wrap(fixed.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{fixed.Level(3): 1, fixed.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], fixed.Default.Encode("d"))
		fmt.Println(all(p, p), all(fixed.Level(1), fixed.Level(2)), first[fixed.Plain](fixed.Plain{Name: "g"}), use.Hold(fixed.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &in.Enc{}
		list := []Encoder{p, in.Plain{Name: "x"}, &in.Plain{Name: "pp"}, in.Func(func(s string) string { return "f " + s }), in.Level(3),
			in.Box[int]{V: 4}, in.Box[string]{V: "s"}, &in.Box[Encoder]{V: in.Level(1)}, in.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c in.Coder = p
		var mine Encoder = c
		var a any = in.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case in.Plain:
			kind = "plain " + v.Name
		case in.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{in.Wrap(in.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{in.Level(3): 1, in.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], in.Default.Encode("d"))
		fmt.Println(all(p, p), all(in.Level(1), in.Level(2)), first[in.Plain](in.Plain{Name: "g"}), use.Hold(in.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &ref.Enc{}
		list := []Encoder{p, ref.Plain{Name: "x"}, &ref.Plain{Name: "pp"}, ref.Func(func(s string) string { return "f " + s }), ref.Level(3),
			ref.Box[int]{V: 4}, ref.Box[string]{V: "s"}, &ref.Box[Encoder]{V: ref.Level(1)}, ref.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c ref.Coder = p
		var mine Encoder = c
		var a any = ref.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case ref.Plain:
			kind = "plain " + v.Name
		case ref.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{ref.Wrap(ref.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{ref.Level(3): 1, ref.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], ref.Default.Encode("d"))
		fmt.Println(all(p, p), all(ref.Level(1), ref.Level(2)), first[ref.Plain](ref.Plain{Name: "g"}), use.Hold(ref.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &internal.Enc{}
		list := []Encoder{p, internal.Plain{Name: "x"}, &internal.Plain{Name: "pp"}, internal.Func(func(s string) string { return "f " + s }), internal.Level(3),
			internal.Box[int]{V: 4}, internal.Box[string]{V: "s"}, &internal.Box[Encoder]{V: internal.Level(1)}, internal.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c internal.Coder = p
		var mine Encoder = c
		var a any = internal.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case internal.Plain:
			kind = "plain " + v.Name
		case internal.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{internal.Wrap(internal.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{internal.Level(3): 1, internal.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], internal.Default.Encode("d"))
		fmt.Println(all(p, p), all(internal.Level(1), internal.Level(2)), first[internal.Plain](internal.Plain{Name: "g"}), use.Hold(internal.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &builtin.Enc{}
		list := []Encoder{p, builtin.Plain{Name: "x"}, &builtin.Plain{Name: "pp"}, builtin.Func(func(s string) string { return "f " + s }), builtin.Level(3),
			builtin.Box[int]{V: 4}, builtin.Box[string]{V: "s"}, &builtin.Box[Encoder]{V: builtin.Level(1)}, builtin.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c builtin.Coder = p
		var mine Encoder = c
		var a any = builtin.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case builtin.Plain:
			kind = "plain " + v.Name
		case builtin.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{builtin.Wrap(builtin.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{builtin.Level(3): 1, builtin.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], builtin.Default.Encode("d"))
		fmt.Println(all(p, p), all(builtin.Level(1), builtin.Level(2)), first[builtin.Plain](builtin.Plain{Name: "g"}), use.Hold(builtin.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &slice.Enc{}
		list := []Encoder{p, slice.Plain{Name: "x"}, &slice.Plain{Name: "pp"}, slice.Func(func(s string) string { return "f " + s }), slice.Level(3),
			slice.Box[int]{V: 4}, slice.Box[string]{V: "s"}, &slice.Box[Encoder]{V: slice.Level(1)}, slice.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c slice.Coder = p
		var mine Encoder = c
		var a any = slice.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case slice.Plain:
			kind = "plain " + v.Name
		case slice.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{slice.Wrap(slice.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{slice.Level(3): 1, slice.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], slice.Default.Encode("d"))
		fmt.Println(all(p, p), all(slice.Level(1), slice.Level(2)), first[slice.Plain](slice.Plain{Name: "g"}), use.Hold(slice.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &array.Enc{}
		list := []Encoder{p, array.Plain{Name: "x"}, &array.Plain{Name: "pp"}, array.Func(func(s string) string { return "f " + s }), array.Level(3),
			array.Box[int]{V: 4}, array.Box[string]{V: "s"}, &array.Box[Encoder]{V: array.Level(1)}, array.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c array.Coder = p
		var mine Encoder = c
		var a any = array.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case array.Plain:
			kind = "plain " + v.Name
		case array.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{array.Wrap(array.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{array.Level(3): 1, array.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], array.Default.Encode("d"))
		fmt.Println(all(p, p), all(array.Level(1), array.Level(2)), first[array.Plain](array.Plain{Name: "g"}), use.Hold(array.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &channel.Enc{}
		list := []Encoder{p, channel.Plain{Name: "x"}, &channel.Plain{Name: "pp"}, channel.Func(func(s string) string { return "f " + s }), channel.Level(3),
			channel.Box[int]{V: 4}, channel.Box[string]{V: "s"}, &channel.Box[Encoder]{V: channel.Level(1)}, channel.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c channel.Coder = p
		var mine Encoder = c
		var a any = channel.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case channel.Plain:
			kind = "plain " + v.Name
		case channel.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{channel.Wrap(channel.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{channel.Level(3): 1, channel.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], channel.Default.Encode("d"))
		fmt.Println(all(p, p), all(channel.Level(1), channel.Level(2)), first[channel.Plain](channel.Plain{Name: "g"}), use.Hold(channel.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &tokens.Enc{}
		list := []Encoder{p, tokens.Plain{Name: "x"}, &tokens.Plain{Name: "pp"}, tokens.Func(func(s string) string { return "f " + s }), tokens.Level(3),
			tokens.Box[int]{V: 4}, tokens.Box[string]{V: "s"}, &tokens.Box[Encoder]{V: tokens.Level(1)}, tokens.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c tokens.Coder = p
		var mine Encoder = c
		var a any = tokens.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case tokens.Plain:
			kind = "plain " + v.Name
		case tokens.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{tokens.Wrap(tokens.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{tokens.Level(3): 1, tokens.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], tokens.Default.Encode("d"))
		fmt.Println(all(p, p), all(tokens.Level(1), tokens.Level(2)), first[tokens.Plain](tokens.Plain{Name: "g"}), use.Hold(tokens.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &sstring.Enc{}
		list := []Encoder{p, sstring.Plain{Name: "x"}, &sstring.Plain{Name: "pp"}, sstring.Func(func(s string) string { return "f " + s }), sstring.Level(3),
			sstring.Box[int]{V: 4}, sstring.Box[string]{V: "s"}, &sstring.Box[Encoder]{V: sstring.Level(1)}, sstring.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c sstring.Coder = p
		var mine Encoder = c
		var a any = sstring.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case sstring.Plain:
			kind = "plain " + v.Name
		case sstring.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{sstring.Wrap(sstring.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{sstring.Level(3): 1, sstring.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], sstring.Default.Encode("d"))
		fmt.Println(all(p, p), all(sstring.Level(1), sstring.Level(2)), first[sstring.Plain](sstring.Plain{Name: "g"}), use.Hold(sstring.Level(9)).Encode("u"), p.Count)
	}
	q := &parser{token{7}}
	fmt.Println(q.token().kind, q.event().kind)
}
