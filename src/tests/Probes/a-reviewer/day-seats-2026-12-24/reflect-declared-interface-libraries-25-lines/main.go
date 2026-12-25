// Right Go programs that hand reflect a Value of an interface type: the standard library's users of reflect, and the
// idioms of libraries that copy, decode, inject and wrap. One line a unit.
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"sort"
	"strings"
	"text/template"

	"pg2/sub"
)

type Shape interface{ Area() int }
type Named interface {
	Shape
	fmt.Stringer
}
type Sq struct{ S int }

func (s Sq) Area() int        { return s.S * s.S }
func (s Sq) String() string   { return fmt.Sprintf("Sq(%d)", s.S) }
func (s Sq) Name() string     { return "sq" }
func (s *Sq) Grow(by int)     { s.S += by }
func (s Sq) With(o Shape) int { return s.Area() + o.Area() }
func (s Sq) All(os ...Shape) int {
	n := 0
	for _, o := range os {
		n += o.Area()
	}
	return n
}

type Doc struct {
	Title string         `json:"title" xml:"title"`
	Any   any            `json:"any" xml:"-"`
	Items []any          `json:"items" xml:"-"`
	Map   map[string]any `json:"map" xml:"-"`
	Shape Shape          `json:"shape" xml:"-"`
	Str   fmt.Stringer   `json:"str" xml:"-"`
	Err   error          `json:"-" xml:"-"`
	Inner *Doc           `json:"inner,omitempty" xml:"inner"`
}

type netErr interface {
	error
	Timeout() bool
}
type tErr struct{}

func (tErr) Error() string { return "timeout" }
func (tErr) Timeout() bool { return true }

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

// copyFields is what a copier does: every field of dst that src has by name and can take.
func copyFields(dst, src any) string {
	d, s := reflect.ValueOf(dst).Elem(), reflect.ValueOf(src)
	if s.Kind() == reflect.Pointer {
		s = s.Elem()
	}
	var done []string
	for i := 0; i < d.NumField(); i++ {
		name := d.Type().Field(i).Name
		f := s.FieldByName(name)
		if !f.IsValid() {
			continue
		}
		switch {
		case f.Type().AssignableTo(d.Field(i).Type()):
			d.Field(i).Set(f)
			done = append(done, name)
		case f.Type().ConvertibleTo(d.Field(i).Type()):
			d.Field(i).Set(f.Convert(d.Field(i).Type()))
			done = append(done, name+"(converted)")
		case f.Kind() == reflect.Interface && !f.IsNil() && f.Elem().Type().AssignableTo(d.Field(i).Type()):
			d.Field(i).Set(f.Elem())
			done = append(done, name+"(element)")
		}
	}
	return strings.Join(done, " ")
}

// decode is what a map decoder does: a map[string]any into a struct.
func decode(m map[string]any, out any) string {
	d := reflect.ValueOf(out).Elem()
	var notes []string
	it := reflect.ValueOf(m).MapRange()
	keys := map[string]reflect.Value{}
	var names []string
	for it.Next() {
		keys[it.Key().String()] = it.Value()
		names = append(names, it.Key().String())
	}
	sort.Strings(names)
	for _, k := range names {
		v := keys[k]
		f := d.FieldByName(k)
		if !f.IsValid() {
			notes = append(notes, k+":unknown")
			continue
		}
		if v.Kind() == reflect.Interface {
			if v.IsNil() {
				f.Set(reflect.Zero(f.Type()))
				notes = append(notes, k+":zero")
				continue
			}
			v = v.Elem()
		}
		if v.Type().AssignableTo(f.Type()) {
			f.Set(v)
			notes = append(notes, k+":set")
		} else if v.Type().ConvertibleTo(f.Type()) {
			f.Set(v.Convert(f.Type()))
			notes = append(notes, k+":converted")
		} else {
			notes = append(notes, k+":refused")
		}
	}
	return strings.Join(notes, " ")
}

// container is what an injector does: results of constructors kept by type, handed to the next constructor.
type container map[reflect.Type]reflect.Value

func (c container) provide(ctor any) {
	f := reflect.ValueOf(ctor)
	args := make([]reflect.Value, f.Type().NumIn())
	for i := range args {
		args[i] = c[f.Type().In(i)]
	}
	for i, r := range f.Call(args) {
		c[f.Type().Out(i)] = r
	}
}

// wrap is what a decorator does: a func of the same type that calls the first.
func wrap[F any](f F, log *[]string) F {
	v := reflect.ValueOf(f)
	w := reflect.MakeFunc(v.Type(), func(args []reflect.Value) []reflect.Value {
		*log = append(*log, fmt.Sprint(len(args)))
		return v.Call(args)
	})
	return w.Interface().(F)
}

func main() {
	sq := Sq{3}
	doc := Doc{Title: "t", Any: 7, Items: []any{1, "two", 3.5, nil, []any{true}, map[string]any{"k": Sq{1}}}, Map: map[string]any{"a": 1, "b": Sq{2}, "c": nil},
		Shape: sq, Str: sq, Err: errors.New("e"), Inner: &Doc{Title: "in", Any: "x"}}
	show("json: Marshal", func() string { b, err := json.Marshal(doc); return fmt.Sprint(string(b), err) })
	show("json: Unmarshal into any", func() string {
		var x any
		err := json.Unmarshal([]byte(`{"a":[1,"b",null,{"c":true}],"d":1.5}`), &x)
		return fmt.Sprint(x, err)
	})
	show("json: Unmarshal into a struct with interface fields", func() string {
		d := Doc{Any: 1, Items: []any{"old"}, Map: map[string]any{"keep": 1}}
		err := json.Unmarshal([]byte(`{"title":"n","any":{"x":1},"items":[1,[2],{"y":null}],"map":{"z":[1]},"inner":{"title":"i","any":null}}`), &d)
		return fmt.Sprintf("%v %v %v %v %v %v", d.Title, d.Any, d.Items, d.Map, d.Inner.Title, err)
	})
	show("json: Unmarshal into a non-empty interface holding a pointer", func() string {
		var s Shape = &Sq{1}
		err := json.Unmarshal([]byte(`{"S":9}`), &s)
		return fmt.Sprint(s.Area(), err)
	})
	show("json: Unmarshal into a map of interfaces and a slice of them", func() string {
		m := map[string]any{"old": 1}
		var l []any
		e1 := json.Unmarshal([]byte(`{"n":1,"s":"x"}`), &m)
		e2 := json.Unmarshal([]byte(`[1,"x",[2]]`), &l)
		return fmt.Sprint(len(m), m["n"], m["s"], l, e1, e2)
	})
	show("json: Indent and Encoder with a map of any", func() string {
		var b bytes.Buffer
		err := json.NewEncoder(&b).Encode(map[string]any{"z": []any{Sq{1}, &sq, nil}, "a": map[any]any(nil) == nil})
		return strings.TrimSpace(b.String()) + fmt.Sprint(err)
	})
	show("xml: Marshal and Unmarshal", func() string {
		b, err := xml.Marshal(doc)
		var d Doc
		err2 := xml.Unmarshal(b, &d)
		return fmt.Sprint(string(b), err, d.Title, d.Inner.Title, err2)
	})
	show("gob: a struct of interfaces through an encoder and back", func() string {
		type G struct {
			A any
			S Shape
			L []any
			M map[string]Shape
		}
		gob.Register(Sq{})
		gob.Register(map[string]any{})
		var b bytes.Buffer
		err := gob.NewEncoder(&b).Encode(G{A: Sq{2}, S: Sq{3}, L: []any{1, "s", Sq{4}}, M: map[string]Shape{"k": Sq{5}}})
		var g G
		err2 := gob.NewDecoder(&b).Decode(&g)
		return fmt.Sprint(g.A, g.S, g.L, g.M, err, err2)
	})
	show("template: fields, methods, index, range, call, printf over interface values", func() string {
		t := template.Must(template.New("t").Funcs(template.FuncMap{
			"area":  func(s Shape) int { return s.Area() },
			"join":  func(xs ...any) string { return fmt.Sprint(xs...) },
			"str":   func(s fmt.Stringer) string { return s.String() },
			"ident": func(x any) any { return x },
		}).Parse(`{{.Title}} {{.Any}} {{index .Items 1}} {{index .Map "b"}} {{.Shape.Area}} {{area .Shape}} {{area (index .Map "b")}} {{str .Str}} {{range .Items}}[{{.}}]{{end}} {{with .Inner}}{{.Title}}{{end}} {{join .Any .Shape (index .Items 0)}} {{.Shape.With .Shape}} {{.Shape.All .Shape (index .Map "b")}} {{len .Items}} {{eq .Any 7}} {{printf "%v-%v" .Str (ident .Shape)}} {{call .F .Shape}}`))
		var b bytes.Buffer
		err := t.Execute(&b, map[string]any{"Title": doc.Title, "Any": doc.Any, "Items": doc.Items, "Map": doc.Map, "Shape": doc.Shape, "Str": doc.Str,
			"Inner": doc.Inner, "F": func(s Shape) string { return fmt.Sprint("called ", s.Area()) }})
		return b.String() + fmt.Sprint(" ", err)
	})
	show("template: the same on the struct", func() string {
		t := template.Must(template.New("t").Parse(`{{.Title}} {{.Any}} {{.Shape.Area}} {{.Str}} {{.Err}} {{range $k, $v := .Map}}{{$k}}={{$v}};{{end}} {{.Inner.Any}}`))
		var b bytes.Buffer
		err := t.Execute(&b, doc)
		return b.String() + fmt.Sprint(" ", err)
	})
	show("fmt: nested interfaces", func() string { return fmt.Sprintf("%v %+v %v", doc.Items, doc.Map, []Shape{sq, &sq}) })
	show("errors.As into an interface that embeds error", func() string {
		var ne netErr
		ok := errors.As(fmt.Errorf("wrapped: %w", tErr{}), &ne)
		var te tErr
		ok2 := errors.As(fmt.Errorf("w: %w", tErr{}), &te)
		return fmt.Sprint(ok, ne != nil && ne.Timeout(), ok2)
	})
	show("DeepEqual, Copy, AppendSlice, Swapper over slices of interfaces", func() string {
		a, b := []any{1, sq, nil}, make([]any, 3)
		n := reflect.Copy(reflect.ValueOf(b), reflect.ValueOf(a))
		c := reflect.AppendSlice(reflect.ValueOf([]Shape{sq}), reflect.ValueOf([]Shape{Sq{4}, &sq})).Interface().([]Shape)
		reflect.Swapper(b)(0, 1)
		return fmt.Sprint(n, reflect.DeepEqual(a, []any{1, sq, nil}), b, len(c), c[2].Area())
	})
	show("copier: a struct of interface fields to the same struct", func() string {
		var d Doc
		return copyFields(&d, doc) + fmt.Sprint(" ", d.Any, d.Shape, d.Str, d.Err, len(d.Items))
	})
	show("copier: wider interface fields to narrower ones, and to any", func() string {
		type Src struct {
			A Named
			B Shape
			C io.ReadWriter
			D netErr
			E fmt.Stringer
			F interface{ Area() int }
			G Sq
			H any
		}
		type Dst struct {
			A Shape
			B any
			C io.Reader
			D error
			E interface{ String() string }
			F Shape
			G Shape
			H Shape
		}
		var d Dst
		s := Src{A: sq, B: sq, C: &bytes.Buffer{}, D: tErr{}, E: sq, F: sq, G: sq, H: sq}
		return copyFields(&d, s) + fmt.Sprint(" ", d.A, d.B, d.C != nil, d.D, d.E, d.F, d.G, d.H)
	})
	show("copier: another package's interfaces, an unnamed one and a sealed one", func() string {
		type Dst struct {
			Plain  sub.Namer
			Named  interface{ Name() string }
			Sealed sub.Namer
			Any    sub.Sealed
		}
		var d Dst
		return copyFields(&d, sub.New("n")) + fmt.Sprint(" ", d.Plain != nil, d.Named != nil, d.Sealed != nil, d.Any != nil)
	})
	show("decoder: a map of any into a struct", func() string {
		type Cfg struct {
			Port  int
			Name  string
			Shape Shape
			Any   any
			Ratio float64
			Err   error
			List  []any
		}
		var c Cfg
		n := decode(map[string]any{"Port": 80, "Name": "n", "Shape": sq, "Any": []int{1}, "Ratio": 2, "Err": nil, "List": []any{1}, "Nope": 1}, &c)
		return n + fmt.Sprint(" ", c.Port, c.Name, c.Shape, c.Any, c.Ratio, c.Err, c.List)
	})
	show("injector: constructors that return and take interfaces", func() string {
		c := container{}
		c.provide(func() Shape { return Sq{2} })
		c.provide(func() (fmt.Stringer, error) { return Sq{5}, nil })
		c.provide(func(s Shape, st fmt.Stringer, err error) string { return fmt.Sprint(s.Area(), st, err) })
		c.provide(func(s string, sh Shape) any { return s + "!" + fmt.Sprint(sh) })
		return fmt.Sprint(c[reflect.TypeFor[string]()], c[reflect.TypeFor[any]()], c[reflect.TypeFor[Shape]()].Kind(), c[reflect.TypeFor[error]()].IsNil())
	})
	show("decorator: a func with interface parameters and results wrapped by MakeFunc", func() string {
		var log []string
		f := wrap(func(s Shape, st fmt.Stringer, more ...any) (Shape, error, any) { return s, nil, fmt.Sprint(st, more) }, &log)
		g := wrap(func(e error, x any) (error, any) { return e, x }, &log)
		a, b, c := f(sq, sq, 1, nil, sq)
		a2, _, c2 := f(nil, nil)
		e, x := g(nil, nil)
		e2, x2 := g(tErr{}, sq)
		return fmt.Sprint(a, b, c, a2, c2, e, x, e2, x2, log)
	})
	show("methods called through reflect on interface-typed values", func() string {
		h := struct {
			S Shape
			N Named
		}{sq, sq}
		v := reflect.ValueOf(&h).Elem()
		r1 := v.Field(0).Method(0).Call(nil)[0].Int()
		r2 := v.Field(1).MethodByName("String").Call(nil)[0].String()
		r3 := reflect.ValueOf(sq).MethodByName("With").Call([]reflect.Value{v.Field(0)})[0].Int()
		r4 := reflect.ValueOf(sq).MethodByName("With").Call([]reflect.Value{v.Field(1)})[0].Int()
		r5 := reflect.ValueOf(sq).MethodByName("All").Call([]reflect.Value{v.Field(0), v.Field(1)})[0].Int()
		r6 := reflect.ValueOf(fmt.Sprint).Call([]reflect.Value{v.Field(0), v.Field(1), reflect.ValueOf(1)})[0].String()
		r7 := reflect.ValueOf(fmt.Sprint).CallSlice([]reflect.Value{reflect.ValueOf([]any{sq, 1})})[0].String()
		return fmt.Sprint(r1, r2, r3, r4, r5, r6, r7)
	})
	show("a mock's recorded arguments matched and returned", func() string {
		type call struct {
			args []any
			ret  []any
		}
		rec := call{args: []any{sq, nil, "s"}, ret: []any{Sq{9}, nil}}
		match := func(fn any, arg any) bool {
			f := reflect.ValueOf(fn)
			a := reflect.ValueOf(arg)
			if !a.IsValid() {
				a = reflect.Zero(f.Type().In(0))
			}
			if !a.Type().AssignableTo(f.Type().In(0)) {
				return false
			}
			return f.Call([]reflect.Value{a})[0].Bool()
		}
		m1 := match(func(s Shape) bool { return s != nil && s.Area() == 9 }, rec.args[0])
		m2 := match(func(s Shape) bool { return s == nil }, rec.args[1])
		m3 := match(func(e error) bool { return e == nil }, rec.args[1])
		m4 := match(func(s fmt.Stringer) bool { return true }, rec.args[2])
		out := reflect.New(reflect.TypeFor[Shape]()).Elem()
		out.Set(reflect.ValueOf(rec.ret[0]))
		outErr := reflect.New(reflect.TypeFor[error]()).Elem()
		if rec.ret[1] != nil {
			outErr.Set(reflect.ValueOf(rec.ret[1]))
		}
		return fmt.Sprint(m1, m2, m3, m4, out.Interface(), outErr.IsNil(), reflect.DeepEqual(rec.args, []any{sq, nil, "s"}))
	})
	show("a field reached through an embedded interface, and a pointer receiver through an interface", func() string {
		type E struct {
			Shape
			fmt.Stringer
		}
		e := E{sq, &sq}
		v := reflect.ValueOf(&e).Elem()
		f := v.FieldByName("Shape")
		g := v.FieldByIndex([]int{1})
		var dst Shape
		reflect.ValueOf(&dst).Elem().Set(f)
		var any2 any
		reflect.ValueOf(&any2).Elem().Set(g)
		g.Elem().MethodByName("Grow").Call([]reflect.Value{reflect.ValueOf(2)})
		return fmt.Sprint(f.Kind(), g.Kind(), dst, any2, sq.S, f.Elem().Kind(), g.Elem().Kind())
	})
	show("maps keyed by interfaces, read and written with interface-typed Values", func() string {
		m := map[any]Shape{1: sq, "k": Sq{2}, sq: Sq{4}}
		n := map[Shape]any{}
		mv, nv := reflect.ValueOf(m), reflect.ValueOf(n)
		keys := mv.MapKeys()
		sum := 0
		for _, k := range keys {
			e := mv.MapIndex(k)
			sum += e.Interface().(Shape).Area()
			nv.SetMapIndex(e, k)
		}
		nv.SetMapIndex(reflect.ValueOf(&sq).Elem().Addr().Elem(), reflect.ValueOf(true))
		holder := struct{ K any }{sq}
		got := mv.MapIndex(reflect.ValueOf(holder).Field(0))
		mv.SetMapIndex(reflect.ValueOf(holder).Field(0), reflect.Value{})
		return fmt.Sprint(sum, len(n), got.Interface(), len(m))
	})
	show("channels of interfaces: Send, Recv and Select with interface-typed Values", func() string {
		c := make(chan Shape, 3)
		a := make(chan any, 3)
		h := struct {
			S Shape
			N Named
		}{sq, sq}
		v := reflect.ValueOf(h)
		reflect.ValueOf(c).Send(v.Field(0))
		reflect.ValueOf(c).Send(v.Field(1))
		reflect.ValueOf(a).Send(v.Field(0))
		x, _ := reflect.ValueOf(c).Recv()
		reflect.ValueOf(a).Send(x)
		i, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(a), Send: v.Field(1)}})
		return fmt.Sprint(len(c), len(a), x.Kind(), i)
	})
	show("Convert between interface types and to the same type", func() string {
		h := struct {
			N Named
			A any
			E netErr
		}{sq, sq, tErr{}}
		v := reflect.ValueOf(h)
		c1 := v.Field(0).Convert(reflect.TypeFor[Shape]())
		c2 := v.Field(0).Convert(reflect.TypeFor[fmt.Stringer]())
		c3 := v.Field(0).Convert(reflect.TypeFor[any]())
		c4 := v.Field(0).Convert(reflect.TypeFor[Named]())
		c5 := v.Field(2).Convert(reflect.TypeFor[error]())
		c6 := v.Field(1).Convert(reflect.TypeFor[any]())
		c7 := v.Field(1).Elem().Convert(reflect.TypeFor[Shape]())
		c8 := v.Field(0).Convert(reflect.TypeFor[interface{ Area() int }]())
		return fmt.Sprint(c1.Type(), c2.Type(), c3.Type(), c4.Type(), c5.Type(), c6.Type(), c7.Type(), c8.Kind(), v.Field(0).CanConvert(reflect.TypeFor[Shape]()), v.Field(1).CanConvert(reflect.TypeFor[Shape]()))
	})
}
