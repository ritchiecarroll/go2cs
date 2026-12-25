// Encoders and templates over fields, elements and keys whose static type is an interface that implements the
// encoder's own interface: the paths that ask reflect whether one interface implements another.
package main

import (
	"bytes"
	"encoding"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"strings"
	"text/template"
)

type JM interface {
	json.Marshaler
	Tag() string
}

type TM interface {
	encoding.TextMarshaler
	Tag() string
}

type Zer interface{ IsZero() bool }

type both string

func (b both) MarshalJSON() ([]byte, error) { return []byte(`"J:` + string(b) + `"`), nil }
func (b both) MarshalText() ([]byte, error) { return []byte("T:" + string(b)), nil }
func (b both) Tag() string                  { return "tag-" + string(b) }
func (b both) String() string               { return "S:" + string(b) }
func (b both) Error() string                { return "E:" + string(b) }
func (b both) IsZero() bool                 { return b == "" || b == "zero" }
func (b both) GobEncode() ([]byte, error)   { return []byte("G:" + string(b)), nil }

type ptr struct{ s string }

func (p *ptr) MarshalJSON() ([]byte, error) {
	if p == nil {
		return []byte(`"nilptr"`), nil
	}
	return []byte(`"P:` + p.s + `"`), nil
}
func (p *ptr) Tag() string { return "ptr" }

type xm string

func (x xm) MarshalXML(e *xml.Encoder, start xml.StartElement) error {
	return e.EncodeElement("X:"+string(x), start)
}
func (x xm) MarshalXMLAttr(name xml.Name) (xml.Attr, error) {
	return xml.Attr{Name: name, Value: "A:" + string(x)}, nil
}

type XM interface {
	xml.Marshaler
	xml.MarshalerAttr
}

type J struct {
	E   error
	S   fmt.Stringer
	M   json.Marshaler
	T   encoding.TextMarshaler
	X   JM
	Y   TM
	A   any
	Nil JM
	P   JM
	Z   Zer `json:",omitzero"`
	Z2  Zer `json:",omitzero"`
	Z3  Zer `json:",omitzero"`
	O   JM  `json:",omitempty"`
	St  JM  `json:",string"`
}

type XD struct {
	XMLName xml.Name      `xml:"d"`
	At      XM            `xml:"at,attr"`
	At2     fmt.Stringer  `xml:"at2,attr"`
	At3     TM            `xml:"at3,attr"`
	El      XM            `xml:"el"`
	El2     xml.Marshaler `xml:"el2"`
	El3     TM            `xml:"el3"`
	Nil     XM            `xml:"nil"`
	Ch      TM            `xml:",chardata"`
}

type G struct {
	N int
	E gob.GobEncoder
}

type TD struct {
	E  error
	S  fmt.Stringer
	X  JM
	Y  TM
	A  any
	N  fmt.Stringer
	Xs []JM
	M  map[string]TM
}

func (TD) Take(s fmt.Stringer) string                 { return "take " + s.String() }
func (TD) TakeErr(e error) string                     { return "err " + e.Error() }
func (TD) TakeAny(v any) string                       { return fmt.Sprintf("any %v", v) }
func (TD) TakeTag(x interface{ Tag() string }) string { return "tag " + x.Tag() }
func (TD) Many(xs ...fmt.Stringer) string             { return fmt.Sprint("many ", len(xs)) }
func (TD) Fail() (string, error)                      { return "", errors.New("failed") }

func show(tag string, b []byte, err error) {
	if err != nil {
		fmt.Println(tag, "error:", err)
		return
	}
	fmt.Println(tag, string(b))
}

func main() {
	j := J{E: both("e"), S: both("s"), M: both("m"), T: both("t"), X: both("x"), Y: both("y"), A: both("a"), P: (*ptr)(nil),
		Z: both("zero"), Z2: both("full"), Z3: nil, St: both("st")}
	b, err := json.Marshal(j)
	show("json 01", b, err)
	b, err = json.Marshal(&j)
	show("json 02", b, err)
	b, err = json.Marshal([]JM{both("a"), nil, &ptr{"p"}, (*ptr)(nil)})
	show("json 03", b, err)
	b, err = json.Marshal(map[TM]int{both("k1"): 1, both("k2"): 2})
	show("json 04", b, err)
	b, err = json.Marshal(map[encoding.TextMarshaler]JM{both("k"): both("v")})
	show("json 05", b, err)
	b, err = json.Marshal(map[fmt.Stringer]int{both("k"): 1})
	show("json 06", b, err)
	b, err = json.Marshal(map[JM]int{both("k"): 1})
	show("json 07", b, err)
	b, err = json.Marshal([2]TM{both("a"), both("b")})
	show("json 08", b, err)
	b, err = json.Marshal(struct {
		Z  Zer `json:",omitzero"`
		Zp Zer `json:",omitzero"`
		K  map[TM]TM
	}{both(""), (*both)(nil), map[TM]TM{both("a"): both("b")}})
	show("json 09", b, err)
	var back struct {
		M map[string]int
		A any
		E error
	}
	err = json.Unmarshal([]byte(`{"M":{"a":1},"A":{"x":[1,"s"]},"E":null}`), &back)
	fmt.Println("json 10", back.M, back.A, back.E, err)
	var keyed map[both]int
	err = json.Unmarshal([]byte(`{"a":1}`), &keyed)
	fmt.Println("json 11", keyed, err)

	x := XD{At: xm("at"), At2: both("at2"), At3: both("at3"), El: xm("el"), El2: xm("el2"), El3: both("el3"), Ch: both("ch")}
	b, err = xml.Marshal(x)
	show("xml 01", b, err)
	b, err = xml.Marshal(&x)
	show("xml 02", b, err)
	b, err = xml.Marshal([]XM{xm("a"), xm("b")})
	show("xml 03", b, err)

	var buf bytes.Buffer
	err = gob.NewEncoder(&buf).Encode(G{7, both("g")})
	fmt.Printf("gob 01 %x %v\n", buf.Bytes(), err)
	buf.Reset()
	err = gob.NewEncoder(&buf).Encode([]gob.GobEncoder{both("a"), both("b")})
	fmt.Printf("gob 02 %x %v\n", buf.Bytes(), err)

	td := TD{E: both("e"), S: both("s"), X: both("x"), Y: both("y"), A: both("a"), Xs: []JM{both("1"), both("2")},
		M: map[string]TM{"k": both("v")}}
	lines := []string{
		`t01 {{.E}} {{.S}} {{.X}} {{.Y}} {{.A}} {{.N}}`,
		`t02 {{.Take .S}} {{.TakeErr .E}} {{.TakeAny .X}} {{.TakeTag .Y}}`,
		`t03 {{.Take .X}}`,
		`t04 {{.TakeTag .X}} {{.TakeTag .A}}`,
		`t05 {{.Many .S .S}} {{.Many}}`,
		`t06 {{range .Xs}}{{.}} {{.Tag}} {{end}}{{range $k, $v := .M}}{{$k}}={{$v}} {{$v.Tag}}{{end}}`,
		`t07 {{.X.Tag}} {{.S.String}} {{.E.Error}} {{printf "%v %s" .S .E}}`,
		`t08 {{if .N}}set{{else}}unset{{end}} {{if .S}}set{{else}}unset{{end}} {{eq .S .S}} {{len .Xs}}`,
		`t09 {{.TakeErr .S}}`,
		`t10 {{.Take .N}}`,
		`t11 {{.Fail}}`,
		`t12 {{with .X}}{{.Tag}}{{end}} {{index .M "k"}} {{(index .Xs 1).Tag}}`,
	}
	for _, line := range lines {
		t, err := template.New("t").Parse(line)
		if err != nil {
			fmt.Println("parse error:", err)
			continue
		}
		var sb strings.Builder
		if err := t.Execute(&sb, td); err != nil {
			fmt.Println(sb.String(), "| error:", err)
			continue
		}
		fmt.Println(sb.String())
		sb.Reset()
		if err := t.Execute(&sb, &td); err != nil || sb.String() != "" {
			fmt.Println(sb.String(), "| by pointer:", err)
		}
	}
	fmt.Fprintln(os.Stdout, "done")
}
