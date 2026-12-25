package main

import (
	"bytes"
	"database/sql/driver"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html/template"
	"reflect"
	"strings"
	"time"
)

type gobber interface {
	GobEncode() ([]byte, error)
	GobDecode([]byte) error
}
type GV struct{ s string }

func (g *GV) GobEncode() ([]byte, error)  { return []byte("G" + g.s), nil }
func (g *GV) GobDecode(b []byte) error    { g.s = string(b); return nil }

type txt interface{ MarshalText() ([]byte, error) }
type both interface {
	MarshalText() ([]byte, error)
	UnmarshalText([]byte) error
}
type K struct{ V string }

func (k K) MarshalText() ([]byte, error) { return []byte("K" + k.V), nil }

type PK struct{ V string }

func (k *PK) MarshalText() ([]byte, error)  { return []byte("P" + k.V), nil }
func (k *PK) UnmarshalText(b []byte) error  { k.V = "u" + string(b); return nil }

type js interface {
	MarshalJSON() ([]byte, error)
	UnmarshalJSON([]byte) error
}
type J struct{ V string }

func (k *J) MarshalJSON() ([]byte, error)  { return json.Marshal("J" + k.V) }
func (k *J) UnmarshalJSON(b []byte) error  { k.V = "u" + string(b); return nil }

type xm interface {
	MarshalXML(*xml.Encoder, xml.StartElement) error
	UnmarshalXML(*xml.Decoder, xml.StartElement) error
}
type X struct{ V string }

func (x *X) MarshalXML(e *xml.Encoder, s xml.StartElement) error { return e.EncodeElement("X"+x.V, s) }
func (x *X) UnmarshalXML(d *xml.Decoder, s xml.StartElement) error {
	var v string
	err := d.DecodeElement(&v, &s)
	x.V = "u" + v
	return err
}

type val interface{ Value() (driver.Value, error) }
type VV struct{ N int64 }

func (v VV) Value() (driver.Value, error) { return v.N, nil }

type z interface{ IsZero() bool }

func try(n string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, "PANIC", r)
		}
	}()
	f()
}

func main() {
	try("gob", func() {
		type T struct {
			A int
			G gobber
		}
		var b bytes.Buffer
		fmt.Println("gob enc", gob.NewEncoder(&b).Encode(T{1, &GV{"x"}}), b.Len() > 0)
		o := T{G: &GV{}}
		fmt.Println("gob dec", gob.NewDecoder(&b).Decode(&o), o.A, o.G.(*GV).s)
	})
	try("gob nil", func() {
		type T struct {
			A int
			G gobber
		}
		var b bytes.Buffer
		fmt.Println("gob nil enc", gob.NewEncoder(&b).Encode(T{A: 1}))
	})
	try("json key", func() {
		j, err := json.Marshal(map[txt]int{K{"1"}: 1, K{"2"}: 2})
		fmt.Println(string(j), err)
		j, err = json.Marshal(map[both]int{&PK{"1"}: 1})
		fmt.Println(string(j), err)
		m := map[both]int{}
		fmt.Println(json.Unmarshal([]byte(`{"a":1}`), &m))
	})
	try("json dec", func() {
		type T struct {
			J js
			B both
			P *js
			Z z `json:",omitzero"`
			Y *z `json:",omitzero"`
			S []js
		}
		o := T{J: &J{}, B: &PK{}, Z: time.Time{}}
		fmt.Println(json.Unmarshal([]byte(`{"J":"a","B":"b"}`), &o), o.J.(*J).V, o.B.(*PK).V)
		var nj js
		o.P = &nj
		o.S = []js{&J{"1"}, nil, (*J)(nil)}
		j, err := json.Marshal(o)
		fmt.Println(string(j), err)
	})
	try("xml", func() {
		type T struct {
			A xm
			B both
			C both `xml:",attr"`
			L []xm
			N xm
		}
		o := T{A: &X{"1"}, B: &PK{"2"}, C: &PK{"3"}, L: []xm{&X{"4"}, &X{"5"}}}
		j, err := xml.Marshal(o)
		fmt.Println(string(j), err)
		p := T{A: &X{}, B: &PK{}, C: &PK{}}
		fmt.Println(xml.Unmarshal([]byte(`<T C="c"><A>a</A><B>b</B></T>`), &p), p.A, p.B, p.C)
	})
	try("driver", func() {
		var v val = VV{3}
		r, err := driver.DefaultParameterConverter.ConvertValue(v)
		fmt.Println(r, err)
		r, err = driver.DefaultParameterConverter.ConvertValue(&v)
		fmt.Println(r, err)
		var n val
		r, err = driver.DefaultParameterConverter.ConvertValue(&n)
		fmt.Println(r, err)
	})
	try("html", func() {
		var s fmt.Stringer = time.Duration(5)
		var o strings.Builder
		err := template.Must(template.New("t").Parse(`<a title="{{.S}}" onclick="f({{.J}})">{{.S}}</a>`)).Execute(&o, struct {
			S interface{ String() string }
			J interface{ MarshalJSON() ([]byte, error) }
		}{s, &J{"<h>"}})
		fmt.Println(o.String(), err)
	})
	try("field", func() {
		type T struct{ E interface{ String() string } }
		t := T{time.Duration(7)}
		var d struct{ E fmt.Stringer }
		reflect.ValueOf(&d).Elem().Field(0).Set(reflect.ValueOf(t).Field(0))
		fmt.Println(d.E, reflect.ValueOf(&d).Elem().Field(0).Type())
		s := reflect.MakeSlice(reflect.TypeFor[[]fmt.Stringer](), 0, 1)
		s = reflect.Append(s, reflect.ValueOf(t).Field(0))
		fmt.Println(s.Index(0), s.Type())
		m := reflect.MakeMap(reflect.TypeFor[map[fmt.Stringer]fmt.Stringer]())
		m.SetMapIndex(reflect.ValueOf(t).Field(0), reflect.ValueOf(t).Field(0))
		fmt.Println(m.Len(), m)
		var e error
		c := reflect.ValueOf(&e).Elem().Convert(reflect.TypeFor[interface{ Error() string }]())
		fmt.Println(c.Kind(), c.IsNil(), c.Type())
	})
}
