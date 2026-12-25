package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"time"
)

type P struct{ X, Y int }
type Color int

func (c Color) MarshalText() ([]byte, error) { return []byte(fmt.Sprint("color", int(c))), nil }
func (c *Color) UnmarshalText(b []byte) error {
	_, err := fmt.Sscanf(string(b), "color%d", (*int)(c))
	return err
}

type Cust struct{ v string }

func (c Cust) MarshalJSON() ([]byte, error) { return json.Marshal("<" + c.v + ">") }
func (c *Cust) UnmarshalJSON(b []byte) error {
	c.v = "un:" + string(b)
	return nil
}

type PtrM struct{ v int }

func (c *PtrM) MarshalJSON() ([]byte, error) { return []byte(fmt.Sprint(c.v * 100)), nil }

type Base struct {
	ID   int `json:"id"`
	Name string
}
type Inner struct{ Name string }
type T struct {
	Base
	*Inner
	A   int               `json:"a"`
	B   string            `json:"b,omitempty"`
	C   *int              `json:"c"`
	D   *int              `json:"d,omitempty"`
	E   []int             `json:"e"`
	F   []int             `json:"f,omitempty"`
	G   map[string]int    `json:"g"`
	H   any               `json:"h"`
	I   int64             `json:"i,string"`
	J   bool              `json:"-"`
	K   int               `json:"-,"`
	L   []byte            `json:"l"`
	M   [2]float32        `json:"m"`
	N   time.Time         `json:"n,omitzero"`
	O   P                 `json:"o,omitempty"`
	Q   P                 `json:"q,omitzero"`
	R   Color             `json:"r"`
	S   map[Color]Cust    `json:"s"`
	T   Cust              `json:"t"`
	U   PtrM              `json:"u"`
	V   *PtrM             `json:"v"`
	W   json.RawMessage   `json:"w"`
	X   json.Number       `json:"x"`
	Y   time.Duration     `json:"y"`
	Z   float64
	un  int
	AA  string            `json:"<bad>"`
	BB  map[int]string    `json:"bb,omitempty"`
	CC  interface{ Foo() } `json:"cc"`
	DD  uint8 `json:",omitempty"`
	EE  *P
}
type Rec struct {
	V int
	N *Rec `json:",omitempty"`
}
type Conf struct {
	A1
	A2
}
type A1 struct{ Z int }
type A2 struct{ Z int }
type Gen[T any] struct {
	V T `json:"v"`
}
type unexp struct{ In int }
type Eu struct{ unexp }

func try(name string, f func() any) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v [%T]\n", name, r, r)
		}
	}()
	fmt.Printf("%s: %v\n", name, f())
}
func m(name string, v any) {
	b, err := json.Marshal(v)
	fmt.Printf("%s: %s", name, b)
	if err != nil {
		fmt.Printf(" ERR %v [%T]", err, err)
	}
	fmt.Println()
}
func u[T any](name, s string) {
	var v T
	err := json.Unmarshal([]byte(s), &v)
	fmt.Printf("%s: %+v", name, v)
	if err != nil {
		fmt.Printf(" ERR %v [%T]", err, err)
	}
	fmt.Println()
}

func main() {
	x := 5
	t := T{Base: Base{1, "bn"}, A: 1, D: &x, G: map[string]int{"b": 1, "a": 2}, H: P{1, 2}, I: 99, J: true, K: 3, L: []byte("hi\xff"), M: [2]float32{0.1, 1e10}, R: 3, S: map[Color]Cust{2: {"z"}, 1: {"y"}}, T: Cust{"q"}, U: PtrM{2}, V: &PtrM{3}, W: json.RawMessage(`{"a": 1}`), X: "1.50", Y: 5, Z: 1e21, AA: "<a>&\u2028", BB: map[int]string{2: "b", 10: "c"}, EE: &P{}}
	m("T", t)
	m("&T", &t)
	b, _ := json.MarshalIndent(t, ">", "  ")
	fmt.Println(string(b))
	m("zero", T{I: 0, X: ""})
	m("floats", []float64{0, math.Copysign(0, -1), 1, 1.5, 1e20, 1e21, 1e-6, 1e-7, 123456789, 0.1, math.MaxFloat64, 5e-324})
	m("f32", []float32{0.1, 1e20, 1e21, 3.4e38, 16777216})
	m("nan", math.NaN())
	m("inf in struct", struct{ A any }{math.Inf(1)})
	m("chan", make(chan int))
	m("func in struct", struct{ F func() }{})
	m("cplx", 1i)
	m("map any key", map[bool]int{true: 1})
	m("nil", nil)
	m("nilslice", []int(nil))
	m("empty", []int{})
	m("nilmap", map[string]int(nil))
	m("nil err", error(nil))
	m("err", errors.New("x"))
	m("str", "a\"\\/\b\f\n\r\t\x01\x7f<>&é\u2028\xff😀")
	m("bytes", []byte{1, 2, 3})
	m("arr bytes", [3]byte{1, 2, 3})
	m("runes", []rune("ab"))
	m("rec", Rec{1, &Rec{2, nil}})
	m("conf", Conf{A1{1}, A2{2}})
	m("gen", Gen[[]P]{[]P{{1, 2}}})
	m("eu", Eu{unexp{4}})
	m("ptrM slice", []PtrM{{1}})
	m("ptrM any", any(PtrM{1}))
	m("ptrM map", map[string]PtrM{"a": {1}})
	m("anon", struct {
		A int `json:"x"`
		b int
	}{1, 2})
	m("dur", time.Second)
	m("time", time.Date(2024, 2, 29, 1, 2, 3, 4500000, time.UTC))
	m("int keys", map[int]string{10: "a", 9: "b", -1: "c"})
	m("nested any", map[string]any{"z": []any{1, "a", nil, 1.5, map[string]any{}}, "a": map[string]int{"q": 1}})
	m("big ints", []any{int64(math.MinInt64), uint64(math.MaxUint64)})

	u[any]("any", `{"b":[1,2.5,"x",null,true,{"c":{}}],"a":1e3}`)
	u[map[string]any]("mapany", `{"a":12345678901234567890,"b":"\u00e9\ud83d\ude00\ud800"}`)
	u[P]("caseins", `{"x":1,"Y":2,"zz":3}`)
	u[P]("dup", `{"X":1,"X":2}`)
	u[P]("type err", `{"X":"s","Y":2}`)
	u[P]("float->int", `{"X":1.5}`)
	u[P]("syntax", `{"X":1,}`)
	u[P]("trail", `{"X":1} x`)
	u[P]("empty", ``)
	u[P]("trunc", `{"X":`)
	u[P]("null", `null`)
	u[P]("array", `[1]`)
	u[[]int]("slice", `[1,2,3]`)
	u[[]int]("slice null", `null`)
	u[[]int]("empty slice", `[]`)
	u[[2]int]("arr short", `[1]`)
	u[[2]int]("arr long", `[1,2,3]`)
	u[int8]("overflow", `300`)
	u[uint]("neg", `-1`)
	u[int]("exp", `1e2`)
	u[float32]("f32 over", `1e40`)
	u[string]("num to str", `5`)
	u[bool]("bool", `true`)
	u[[]byte]("b64", `"aGk="`)
	u[[]byte]("b64 bad", `"a"`)
	u[map[int]string]("intkey", `{"1":"a","-2":"b"}`)
	u[map[int]string]("intkey bad", `{"x":"a"}`)
	u[map[Color]Cust]("textkey", `{"color7":{"a": 1}}`)
	u[Cust]("cust null", `null`)
	u[*Cust]("custp null", `null`)
	u[json.Number]("number", `1.50`)
	u[json.RawMessage]("raw", ` {"a" : 1} `)
	u[Gen[Gen[string]]]("gen", `{"v":{"v":"x"}}`)
	u[Eu]("eu", `{"In":4}`)
	u[Conf]("conf", `{"Z":4}`)
	u[struct {
		A int64 `json:",string"`
		B bool  `json:"b,string"`
	}]("string opt", `{"A":"12","b":"true"}`)
	u[struct {
		A int `json:",string"`
	}]("string opt bad", `{"A":12}`)
	u[time.Time]("time", `"2024-02-29T01:02:03.0045+02:00"`)
	u[time.Time]("time bad", `"x"`)
	u[interface{ Foo() }]("iface", `{}`)
	u[chan int]("chan", `1`)
	u[string]("ctl", "\"a\nb\"")
	u[string]("esc", `"\x"`)
	u[any]("deep num", `-0`)
	u[any]("lead0", `01`)
	var tt T
	err := json.Unmarshal([]byte(`{"id":7,"Name":"N","c":5,"i":"42","-":9,"l":"aGk=","m":[1,2,3],"o":{"X":1},"r":"color5","w":[1, 2],"x":"12","EE":{"Y":3},"h":{"q":[1]}}`), &tt)
	fmt.Println(err, tt.ID, tt.Base.Name, tt.Inner == nil, *tt.C, tt.I, tt.K, string(tt.L), tt.M, tt.O, tt.R, string(tt.W), tt.X, *tt.EE, tt.H)
	pre := P{9, 9}
	json.Unmarshal([]byte(`{"X":1}`), &pre)
	sl := []P{{1, 1}, {2, 2}}
	json.Unmarshal([]byte(`[{"X":5}]`), &sl)
	mp := map[string]P{"a": {1, 1}, "b": {2, 2}}
	json.Unmarshal([]byte(`{"a":{"X":5}}`), &mp)
	var ia any = &P{3, 3}
	json.Unmarshal([]byte(`{"X":5}`), &ia)
	fmt.Println(pre, sl, cap(sl), sl[:2], mp, ia)
	fmt.Println(json.Unmarshal([]byte(`{}`), nil), json.Unmarshal([]byte(`{}`), pre))
	d := json.NewDecoder(strings.NewReader(`{"X":1} {"X":2,"q":1} [1]`))
	d.DisallowUnknownFields()
	for {
		var p P
		err := d.Decode(&p)
		fmt.Println(p, err)
		if err != nil {
			break
		}
	}
	d = json.NewDecoder(strings.NewReader(`{"a":[1,"x",null]}`))
	d.UseNumber()
	for {
		tk, err := d.Token()
		if err == io.EOF {
			break
		}
		fmt.Printf("%T:%v:%v ", tk, tk, d.More())
	}
	fmt.Println()
	var bb bytes.Buffer
	e := json.NewEncoder(&bb)
	e.SetEscapeHTML(false)
	e.SetIndent("", " ")
	e.Encode(map[string]any{"a": "<b>", "e": []int{}, "m": map[string]int{}})
	fmt.Print(bb.String())
	bb.Reset()
	json.Compact(&bb, []byte(` { "a" : [ 1 , 2 ] } `))
	fmt.Println(bb.String(), json.Valid([]byte(`{"a":1`)), json.Valid([]byte(`"x"`)))
	bb.Reset()
	json.HTMLEscape(&bb, []byte(`"<a>"`))
	fmt.Println(bb.String())
	var se *json.SyntaxError
	err = json.Unmarshal([]byte(`{"a" 1}`), &ia)
	fmt.Println(errors.As(err, &se), se.Offset, err)
	var ute *json.UnmarshalTypeError
	err = json.Unmarshal([]byte(`{"o":{"X":"s"}}`), &tt)
	fmt.Println(errors.As(err, &ute), ute.Field, ute.Offset, ute.Struct, ute.Value, ute.Type)
	r := &Rec{V: 1}
	r.N = r
	_, err = json.Marshal(r)
	fmt.Println(err != nil, strings.Contains(err.Error(), "cycle"))
	try("rawbad", func() any { _, err := json.Marshal(json.RawMessage(`{x`)); return err })
	try("numbad", func() any { _, err := json.Marshal(json.Number(`x`)); return err })
}
