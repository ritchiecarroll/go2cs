package main

import (
	"fmt"

	"P3RB/base"
	"P3RB/checked"
	"P3RB/fixed"
	"P3RB/in"
	"P3RB/internal"
	"P3RB/lock"
	"P3RB/object"
	"P3RB/params"
	"P3RB/plain"
	"P3RB/ref"
	"P3RB/use"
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
		p := &params.Enc{}
		list := []Encoder{p, params.Plain{Name: "x"}, &params.Plain{Name: "pp"}, params.Func(func(s string) string { return "f " + s }), params.Level(3),
			params.Box[int]{V: 4}, params.Box[string]{V: "s"}, &params.Box[Encoder]{V: params.Level(1)}, params.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c params.Coder = p
		var mine Encoder = c
		var a any = params.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case params.Plain:
			kind = "plain " + v.Name
		case params.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{params.Wrap(params.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{params.Level(3): 1, params.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], params.Default.Encode("d"))
		fmt.Println(all(p, p), all(params.Level(1), params.Level(2)), first[params.Plain](params.Plain{Name: "g"}), use.Hold(params.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &base.Enc{}
		list := []Encoder{p, base.Plain{Name: "x"}, &base.Plain{Name: "pp"}, base.Func(func(s string) string { return "f " + s }), base.Level(3),
			base.Box[int]{V: 4}, base.Box[string]{V: "s"}, &base.Box[Encoder]{V: base.Level(1)}, base.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c base.Coder = p
		var mine Encoder = c
		var a any = base.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case base.Plain:
			kind = "plain " + v.Name
		case base.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{base.Wrap(base.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{base.Level(3): 1, base.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], base.Default.Encode("d"))
		fmt.Println(all(p, p), all(base.Level(1), base.Level(2)), first[base.Plain](base.Plain{Name: "g"}), use.Hold(base.Level(9)).Encode("u"), p.Count)
	}
	{
		p := &checked.Enc{}
		list := []Encoder{p, checked.Plain{Name: "x"}, &checked.Plain{Name: "pp"}, checked.Func(func(s string) string { return "f " + s }), checked.Level(3),
			checked.Box[int]{V: 4}, checked.Box[string]{V: "s"}, &checked.Box[Encoder]{V: checked.Level(1)}, checked.List{"a", "b"}}
		for _, e := range list {
			fmt.Printf("%T %s\n", e, e.Encode("a"))
		}
		var c checked.Coder = p
		var mine Encoder = c
		var a any = checked.Level(5)
		e2, ok := a.(Encoder)
		kind := "none"
		switch v := a.(type) {
		case checked.Plain:
			kind = "plain " + v.Name
		case checked.Coder:
			kind = "coder " + v.Encode("sw")
		}
		h := holder{checked.Wrap(checked.Plain{Name: "h"})}
		var he Encoder = h
		m := map[Encoder]int{checked.Level(3): 1, checked.Plain{Name: "x"}: 2}
		fmt.Println(p.Count, ok, e2.Encode("b"), mine == Encoder(p), mine == list[0], kind, he.Encode("e"), m[list[4]], m[list[1]], checked.Default.Encode("d"))
		fmt.Println(all(p, p), all(checked.Level(1), checked.Level(2)), first[checked.Plain](checked.Plain{Name: "g"}), use.Hold(checked.Level(9)).Encode("u"), p.Count)
	}
	q := &parser{token{7}}
	fmt.Println(q.token().kind, q.event().kind)
}
