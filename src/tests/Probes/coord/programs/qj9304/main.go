package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"time"
)

type NStr string
type NInt int
type NBool bool
type NFlt float64

func (n NInt) String() string { return fmt.Sprintf("NInt<%d>", int(n)) }

type Tx struct{ n int }

func (t Tx) MarshalText() ([]byte, error)  { return []byte(fmt.Sprintf("tx-%d", t.n)), nil }
func (t *Tx) UnmarshalText(b []byte) error { _, err := fmt.Sscanf(string(b), "tx-%d", &t.n); return err }

type Js struct{ n int }

func (j Js) MarshalJSON() ([]byte, error)  { return []byte(fmt.Sprintf(`{"js":%d}`, j.n)), nil }
func (j *Js) UnmarshalJSON(b []byte) error { _, err := fmt.Sscanf(string(b), `{"js":%d}`, &j.n); return err }

type Px struct{ N int }

func (p *Px) MarshalJSON() ([]byte, error) { return []byte(fmt.Sprintf(`"px%d"`, p.N)), nil }
func (p *Px) String() string               { return "Px*" }

type Box[T any] struct {
	V T
	N int `json:"n,omitempty"`
}

func ptr[T any](v T) *T { return &v }

var addr = regexp.MustCompile(`0x[0-9a-f]{6,}|0xc[0-9a-f]+`)

var bare = regexp.MustCompile(`\b[0-9a-f]{10,}\b`)

func clean(s string) string { return strings.ReplaceAll(addr.ReplaceAllString(s, "PTR"), "\n", "~") }

func try(n int, what string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println(n, what, "panic:", clean(fmt.Sprint(r)))
		}
	}()
	f()
}

func check[T any](n int, v T) {
	try(n, "json", func() {
		b, err := json.Marshal(v)
		fmt.Println(n, "json", string(b), err)
		if err != nil {
			return
		}
		var w T
		err = json.Unmarshal(b, &w)
		fmt.Println(n, "back", err, reflect.DeepEqual(v, w), clean(fmt.Sprintf("%+v", w)))
		c, err := json.MarshalIndent(&w, ">", " ")
		fmt.Println(n, "indent", clean(string(c)), err)
		var a any
		fmt.Println(n, "any", json.Unmarshal(b, &a), a)
		d := json.NewDecoder(bytes.NewReader(b))
		d.DisallowUnknownFields()
		d.UseNumber()
		err = d.Decode(&w)
		fmt.Println(n, "twice", err, reflect.DeepEqual(v, w))
	})
	try(n, "gob", func() {
		var buf bytes.Buffer
		err := gob.NewEncoder(&buf).Encode(v)
		var w T
		if err == nil {
			err = gob.NewDecoder(&buf).Decode(&w)
		}
		fmt.Println(n, "gob", err, reflect.DeepEqual(v, w), clean(fmt.Sprintf("%v", w)))
	})
	for _, f := range []string{"%v", "%+v", "%#v", "%T", "%d", "%s", "%q", "%x", "%8.2v", "%-6v|", "%06v", "%t", "%g", "% x"} {
		try(n, f, func() {
			s := clean(fmt.Sprintf(f, v))
			if strings.ContainsAny(f, "dxs") {
				s = bare.ReplaceAllString(s, "PTR")
			}
			fmt.Println(n, f, s)
		})
	}
	try(n, "ptr", func() { fmt.Println(n, "ptr", clean(fmt.Sprintf("%v %+v %#v %T", &v, &v, &v, &v))) })
	try(n, "refl", func() {
		t := reflect.TypeFor[T]()
		fmt.Println(n, "refl", t, t.Kind(), t.Comparable(), t.NumMethod(), reflect.ValueOf(&v).Elem().IsZero(), reflect.PointerTo(t).NumMethod())
		if t.Kind() == reflect.Struct {
			for _, f := range reflect.VisibleFields(t) {
				fmt.Println(n, "field", f.Name, f.Type, f.Tag, f.Index, f.Anonymous, f.IsExported())
			}
		}
	})
}

var _ time.Duration

type S1 struct {
	B int64 `json:"x,omitempty"`
	C *[3]string `json:",omitzero"`
	Dd NStr `xml:"z"`
	Ee string `json:",omitzero"`
}

type S2 struct {
	S1 
}

type S3 struct {
	Dd []S2 `json:"y,omitempty"`
	*S2 `json:"emb"`
	C []*int8 `json:"-"`
}

type D5 map[string]time.Duration

type D6 []*uint16

type S4 struct {
	Über *D5 `json:"x,omitempty"`
	A D6 
	Ee int `json:"q r"`
	C map[NInt][]bool `json:",omitzero"`
}

type S7 struct {
	f map[NInt]uint8 
	A S1 
}

type S8 struct {
	*S3 
}

type D10 [2]time.Time

type S9 struct {
	XMLName2 *D10 
}

type D12 [2]uint16

type S11 struct {
	S4 
	Über [3]D12 `xml:"z"`
	Ee time.Time `json:"q r"`
	Dd error `json:",omitempty"`
}

type S13 struct {
	C [2]Box[Box[NBool]] `json:"-,"`
	Dd uint8 `json:",omitzero"`
}

type D15 [][1]*int64

type D16 []map[uint8]error

type S14 struct {
	Ee Box[*[]error] `xml:"z"`
	G [3]*map[NInt]string `json:"-"`
	Über D15 `json:"über"`
	XMLName2 []D16 `json:"-,"`
}

type S17 struct {
	G ***Js `json:"-"`
	C [][3]*string `json:"c"`
	Id uint16 `xml:"z"`
}

type S18 struct {
	f uint16 `json:",string"`
	G NFlt `json:"x,omitempty"`
	XMLName2 string `json:"xmlname2"`
}

type S19 struct {
	Über time.Duration 
	A NBool `json:"-,"`
	B **float32 `json:",omitempty"`
	Id *error `json:",omitzero"`
}

type D21 map[string]NStr

type S20 struct {
	Ee [0]map[NStr]D21 `json:"q r"`
	XMLName2 time.Duration `json:"q r"`
}

type S22 struct {
	Id *rune `json:"y,omitempty"`
}

type S23 struct {
	XMLName2 rune `json:",omitempty"`
}

type D27 map[string]uint16

type D26 []D27

type S25 struct {
	S11 
	Ee D26 `json:",omitempty"`
	C Box[[]byte] `json:"-"`
	A rune `json:"q r"`
	f time.Time `json:"y,omitempty"`
}

type S24 struct {
	Id S18 `json:"-,"`
	B time.Time `json:"a,omitempty"`
	f map[string]int64 `json:",string"`
	G S25 `json:"-"`
}

type S29 struct {
	Ee int `json:"q r"`
	f int64 `json:",omitzero"`
}

type S28 struct {
	Über []S29 `json:"y,omitempty"`
	Ee json.Number `json:"q r"`
	S8 
}

type S30 struct {
	Ee Box[map[string]uint8] `json:"-"`
	Über *map[uint8]rune `json:",omitzero"`
	f time.Duration `json:",omitempty"`
}

type S31 struct {
	f Box[Box[json.RawMessage]] `json:",omitzero"`
	S30 `json:"emb"`
}

type S32 struct {
	Dd []S2 
	G Box[Box[NInt]] `json:"a,omitempty"`
}

type S33 struct {
	XMLName2 Box[map[Tx]*NBool] `json:",string"`
	*S7 
	f Js 
}

type S34 struct {
	*S4 `json:"emb"`
	G NBool 
}

type S35 struct {
	f *uint8 `json:",omitzero"`
	C [][]rune 
	A Box[any] `json:",omitempty"`
	G NInt `json:"-"`
	Dd uint8 `json:"-"`
}

type S37 struct {
	f []Px `json:"x,omitempty"`
	XMLName2 []byte `json:"a,omitempty"`
	C json.RawMessage `json:"q r"`
}

type D39 []float32

type S38 struct {
	*S28 `json:"emb"`
	Id D39 `json:",omitzero"`
	f []NInt `json:",string"`
	XMLName2 json.Number `json:"xmlname2"`
}

type S36 struct {
	G *S7 `json:",omitzero"`
	XMLName2 S37 `json:"xmlname2"`
	Dd S38 `json:"-"`
}

type S40 struct {
	f [2]float32 
	B json.RawMessage `xml:"z"`
	A []byte `json:"a"`
}

type S42 struct {
	S13 
	Ee struct{} `json:",omitzero"`
}

type S41 struct {
	G S28 `json:",omitzero"`
	Id NBool `json:",string"`
	Dd [1][]byte `json:"dd"`
	XMLName2 S42 `json:"xmlname2"`
}

type S43 struct {
	Ee int8 `json:",omitzero"`
}

type S44 struct {
	S18 
	A []NStr `xml:"z"`
}

type S45 struct {
	f *NFlt `json:",omitempty"`
	*S37 
	*S25 
	Id NFlt `json:",omitzero"`
}

type S46 struct {
	Dd []map[string]Box[int8] `json:"q r"`
	B int8 `json:"-,"`
	f map[string]S11 `json:",omitempty"`
	XMLName2 uint8 `json:",omitempty"`
}

type S47 struct {
	*S44 
	f NStr `json:"f"`
}

type S48 struct {
	Über time.Time `json:"-,"`
	S23 `json:"emb"`
	XMLName2 map[int][]error `xml:"z"`
}

type S49 struct {
	XMLName2 *[][1]uint8 `json:",omitzero"`
	Ee [2]string `json:",omitzero"`
}

type S50 struct {
	Id NStr 
	*S33 
	Über []*uint16 `json:",omitempty"`
	Ee *int8 `json:",omitzero"`
}

type S53 struct {
	f *Px `json:"-"`
	*S22 
}

type S52 struct {
	Über S53 `json:"über"`
	*S44 `json:"emb"`
}

type S51 struct {
	A S52 `json:"q r"`
}

type S54 struct {
	C NFlt `json:"c"`
	f Box[S38] `json:",string"`
}

type S55 struct {
	Über []byte `xml:"z"`
	S25 `json:"emb"`
}

type D57 []int

type S56 struct {
	Dd map[string]*D57 `json:",string"`
	Über json.RawMessage `json:",omitempty"`
}

type D58 map[string][]byte

type S59 struct {
	S47 `json:"emb"`
	C json.Number `json:"-,"`
}

type S60 struct {
	XMLName2 Box[int8] `json:"q r"`
}

type S61 struct {
	S17 
	Über int64 `json:"y,omitempty"`
	XMLName2 Box[int64] `json:",string"`
}

type S62 struct {
	f map[uint8]float64 `json:"a,omitempty"`
	Dd float32 `json:"x,omitempty"`
	A []S23 `json:"-,"`
}

type S63 struct {
	Id *S37 
	XMLName2 int `xml:"z"`
}

type S64 struct {
	C map[uint8]Px 
}

type S65 struct {
	Ee Box[float32] `json:"ee"`
	Dd int 
}

type D67 [][3]NStr

type S66 struct {
	XMLName2 D67 `json:",omitempty"`
}

type S68 struct {
	B *[]string 
	G Px `json:",omitempty"`
	*S20 
}

type S69 struct {
	f []*bool `json:"y,omitempty"`
	B map[NInt]int `json:",string"`
	Ee any 
	C []time.Duration `xml:"z"`
	Dd map[string]Px 
}

type D71 [2]Px

type S70 struct {
	XMLName2 NInt `json:"-"`
	G map[Tx]D71 `json:",omitzero"`
}

type S73 struct {
	Ee Js `json:",omitzero"`
	G Tx `json:"a,omitempty"`
	*S8 
	A int8 `json:"-,"`
}

type S72 struct {
	Dd Box[any] `json:"-"`
	Id *[]uint16 `json:",omitempty"`
	A [3]map[NInt]S73 `json:"-,"`
}

type S74 struct {
	XMLName2 int `json:",omitzero"`
}

type S75 struct {
	f Box[map[string]uint16] 
}

type S76 struct {
	A struct{} 
}

type D78 [2]Box[any]

type S77 struct {
	Dd D78 
	B json.Number `json:"-,"`
}

type S79 struct {
	Id Box[*any] `xml:"z"`
	f json.RawMessage `json:",omitempty"`
	B S56 
	Dd map[string]map[Tx]NFlt 
}

type S80 struct {
	f Tx `json:"-,"`
	G []error `json:",omitempty"`
	B *[]byte `json:",omitzero"`
}

type S83 struct {
	Ee error `xml:"z"`
	*S77 
	G rune `json:",omitzero"`
}

type S82 struct {
	C S83 `json:"c"`
	Über map[uint8]int8 `json:"über"`
	G Px `json:"-,"`
	B *bool 
}

type S81 struct {
	C S82 `json:"q r"`
	f []Box[NStr] `json:",string"`
}

type S85 struct {
	XMLName2 float64 `json:",omitzero"`
	C uint8 
}

type D86 [][]Px

type D87 [2]time.Time

type S84 struct {
	C *S85 `json:"q r"`
	XMLName2 D86 `json:",string"`
	Über *[]any `json:"q r"`
	B *D87 
	G map[Tx][]float32 
}

type D90 [2]uint8

type S89 struct {
	f map[Tx]D90 `json:"-"`
	A [][]uint16 `xml:"z"`
}

type S88 struct {
	Dd float64 `json:"dd"`
	C S89 `xml:"z"`
	*S38 `json:"emb"`
}

type D92 []int

type D93 map[string]NFlt

type S91 struct {
	A *D92 `json:",omitzero"`
	B D93 `json:",string"`
}

type S94 struct {
	Id time.Time `json:"q r"`
}

type S95 struct {
	Über *[0]map[string]int `json:",string"`
}

type S96 struct {
	Über time.Time `json:",omitzero"`
	f float64 `json:"q r"`
	C struct{} `json:"q r"`
	XMLName2 time.Duration `json:"xmlname2"`
	Ee []byte `json:"-"`
}

type S97 struct {
	XMLName2 int8 
	Dd Px `xml:"z"`
	Über string `json:"-,"`
	B time.Duration `json:"x,omitempty"`
}

type S98 struct {
	Id float64 `json:"id"`
}

type D100 [2]time.Time

type S99 struct {
	f D100 
	A NFlt `json:"a"`
}

type S101 struct {
	Dd *any `json:"q r"`
}

type S104 struct {
	Ee json.RawMessage `json:"q r"`
	Id json.RawMessage `json:"q r"`
}

type D103 []S104

type S102 struct {
	G [1]Js `xml:"z"`
	XMLName2 struct{} `json:"-"`
	Ee D103 `json:"-"`
}

type S105 struct {
	G NInt `xml:"z"`
	f map[string]NInt `json:",omitempty"`
	B S59 `json:"q r"`
	C []time.Time `json:"y,omitempty"`
	Ee [2]map[int]uint16 `json:"q r"`
}

type S107 struct {
	S38 `json:"emb"`
	A []struct{} `json:",omitzero"`
	*S51 `json:"emb"`
	B [2]json.Number `json:"b"`
}

type S106 struct {
	B S63 `json:"-"`
	*S75 
	f uint8 `json:"-,"`
	G Box[S107] 
}

type D108 []S73

type S109 struct {
	Id map[string][3]bool 
	S35 
	C uint16 `xml:"z"`
	B map[string]float32 `json:",omitzero"`
}

type S110 struct {
	G [2]map[uint8]any `json:"-,"`
	C S51 `json:",omitempty"`
	B json.RawMessage `json:"x,omitempty"`
}

type S112 struct {
	Über S14 `json:",string"`
	C [2]int64 `json:"c"`
	*S75 `json:"emb"`
}

type D113 []*[]json.Number

type S111 struct {
	B map[string]error `json:"-"`
	S43 
	Über S112 `json:",string"`
	A D113 `json:",omitempty"`
}

type S114 struct {
	Über Js 
	Dd struct{} `xml:"z"`
	A struct{} `json:",omitempty"`
}

type D116 [2]any

type S115 struct {
	Ee D116 `json:"-,"`
	A []json.RawMessage `json:"-,"`
	XMLName2 NInt 
	f []rune `json:"-"`
}

type S118 struct {
	XMLName2 Box[NBool] `json:"xmlname2"`
	Id []time.Time `json:"q r"`
	f float32 `json:",omitempty"`
	B []int8 `xml:"z"`
}

type S117 struct {
	Über NBool `json:",omitzero"`
	A S118 `json:",string"`
	G map[string]map[int]error `json:"-,"`
	Id [][]time.Time `json:"y,omitempty"`
	f Px `json:",omitempty"`
}

type S119 struct {
	f [1]uint8 `xml:"z"`
}

type D121 []Tx

type S120 struct {
	C [0]NFlt 
	A *map[uint8]D121 
	Id Tx `xml:"z"`
}

type S123 struct {
	XMLName2 map[string]int8 
	A Box[Px] `json:",string"`
}

type S122 struct {
	S28 `json:"emb"`
	B S123 `json:"b"`
	G *[0]uint8 `json:"a,omitempty"`
	A *json.RawMessage `json:",omitempty"`
}

type S125 struct {
	f *map[Tx]error `json:"f"`
	Ee *rune `json:"x,omitempty"`
}

type S124 struct {
	Dd S125 `json:"-"`
	C map[Tx][][]int8 `json:"y,omitempty"`
	XMLName2 error `xml:"z"`
}

type S126 struct {
	Id map[string][3]any `json:",omitempty"`
}

type S127 struct {
	*S46 
	Ee *[]map[string]uint16 
	Über float64 `xml:"z"`
}

type S128 struct {
	C uint16 `json:"c"`
	S105 
	*S102 
}

type S130 struct {
	f int 
	Ee int64 `json:"-"`
}

type S129 struct {
	Ee *S130 `json:"-,"`
}

type S131 struct {
	A NBool 
	Id any `json:"q r"`
	Über int `json:",omitempty"`
}

type S133 struct {
	B NInt `json:"-,"`
}

type S132 struct {
	A S133 `xml:"z"`
}

type S134 struct {
	S50 `json:"emb"`
}

type S135 struct {
	Dd map[NStr]S52 `xml:"z"`
	A map[string]json.Number `json:"q r"`
}

type D137 [2]NFlt

type D138 map[string][]byte

type S136 struct {
	Dd D137 `json:"dd"`
	G []D138 `xml:"z"`
}

type S139 struct {
	Id float64 `json:"x,omitempty"`
	Über string 
	Ee []NInt `xml:"z"`
}

type S140 struct {
	Id S127 
}

type D141 [2]int8

type S142 struct {
	A map[string]Box[time.Duration] `json:"q r"`
}

type S143 struct {
	f []S76 
	C [0]int64 `json:"-"`
	B any `json:"q r"`
}

type S144 struct {
	XMLName2 time.Duration `json:"-,"`
}

type S145 struct {
	C struct{} 
	XMLName2 [][]uint8 `json:"a,omitempty"`
	Über Box[string] `json:",omitzero"`
}

type S146 struct {
	Über Box[map[uint8]NBool] 
}

type S147 struct {
	G [2]Box[float32] `json:"-"`
	Id S140 
}

type D150 map[string]uint16

type S149 struct {
	G D150 `json:",omitempty"`
	Id map[string]struct{} `json:"x,omitempty"`
	Über S61 
}

type S148 struct {
	f json.Number `json:"q r"`
	Id S149 `json:",omitzero"`
	Ee []byte `xml:"z"`
}

type D153 []error

type D152 [2][0]D153

type S151 struct {
	Dd D152 `json:"q r"`
	Ee any `json:"a,omitempty"`
}

type S154 struct {
	B any `json:"q r"`
}

type S155 struct {
	B map[NInt][]byte `xml:"z"`
}

type S156 struct {
	B Box[int8] `json:"-"`
	Ee Px `json:"-,"`
	S1 
}

type S158 struct {
	Id json.Number `json:"-,"`
}

type D157 []S158

type S159 struct {
	Über float64 `json:",omitzero"`
}

type S160 struct {
	B Box[Box[*int8]] `json:"-"`
	G *map[uint8]*uint8 `json:",omitempty"`
}

type S162 struct {
	f [0]int64 `xml:"z"`
	Ee []time.Time 
	*S155 
}

type S163 struct {
	Ee map[NInt]Tx 
}

type S161 struct {
	f [1]bool `json:"-"`
	G *Box[time.Time] `json:"-"`
	C json.RawMessage 
	Dd S162 
	B S163 `json:"a,omitempty"`
}

type S164 struct {
	XMLName2 map[string]NStr `json:"q r"`
}

type S166 struct {
	Dd []byte `json:"-"`
	S62 
}

type S165 struct {
	Dd **int64 `json:"dd"`
	XMLName2 *S166 `xml:"z"`
	*S37 
}

type D168 []map[Tx]error

type S169 struct {
	f int8 `json:",omitzero"`
}

type S167 struct {
	A **Tx `json:"-"`
	B D168 `json:",string"`
	Id Box[S169] `json:",omitzero"`
}

type S170 struct {
	S114 `json:"emb"`
	C **NFlt `json:",omitzero"`
}

type S171 struct {
	Id time.Time `json:",omitempty"`
}

type S172 struct {
	C map[NInt]S107 `xml:"z"`
}

type S173 struct {
	Id struct{} `json:"y,omitempty"`
	XMLName2 NBool `json:"-"`
	Ee json.RawMessage `json:"-"`
}

type S175 struct {
	B int8 
	Id rune `json:",omitzero"`
}

type D176 [][]byte

type S174 struct {
	*S81 
	Über Box[S175] `json:",string"`
	A D176 `json:",string"`
	C Tx `json:"x,omitempty"`
}

type S177 struct {
	Id map[int]S174 `json:",omitempty"`
	Dd any `json:"dd"`
	S123 `json:"emb"`
}

type S179 struct {
	Dd struct{} `json:",string"`
}

type S178 struct {
	XMLName2 int8 `json:"-"`
	G NInt 
	Ee S179 `json:",string"`
	Dd float32 `json:"-"`
}

type S180 struct {
	G float32 `json:"g"`
	B [2]json.Number `json:"b"`
	C S123 `json:"q r"`
}

type S181 struct {
	Id map[string]bool `json:",string"`
}

type S182 struct {
	A NBool `json:",omitzero"`
	S109 `json:"emb"`
}

type S183 struct {
	f [][]bool `json:",omitempty"`
}

type S185 struct {
	B bool `json:"b"`
	A *string `json:"a"`
	G []NBool `json:"g"`
	f int8 `json:"x,omitempty"`
	*S96 `json:"emb"`
}

type D186 []Tx

type S184 struct {
	f S185 `json:",omitzero"`
	A json.RawMessage `json:"q r"`
	XMLName2 []D186 `xml:"z"`
	G []*float64 
}

type S189 struct {
	Über S18 `json:",omitempty"`
	B []json.RawMessage `json:"b"`
}

type S188 struct {
	Ee *error `json:",omitempty"`
	f S189 
}

type S187 struct {
	B S188 `json:"q r"`
}

type S190 struct {
	Id map[int]int8 `json:"-"`
	XMLName2 int64 `json:",omitzero"`
}

type S191 struct {
	G int64 `xml:"z"`
	XMLName2 *[3]string `xml:"z"`
}

type S192 struct {
	C time.Duration `json:"q r"`
	*S14 
	Dd Js `json:"-"`
	f time.Time 
}

type S193 struct {
	G []*[]uint16 `json:",string"`
	Über int64 `xml:"z"`
}

type S195 struct {
	A uint8 `json:"y,omitempty"`
	G uint8 `json:"-"`
	f []time.Time 
}

type D196 [2]uint8

type S194 struct {
	C []S195 `json:",omitzero"`
	f [0]D196 
	*S181 `json:"emb"`
	A float64 `json:"x,omitempty"`
}

type S197 struct {
	Über S14 `json:",omitzero"`
	Dd S154 `json:"dd"`
}

type S198 struct {
	B float32 `json:"a,omitempty"`
	G int8 `json:",string"`
}

type S199 struct {
	A [3]*any `xml:"z"`
	f map[int]uint16 `xml:"z"`
	*S136 `json:"emb"`
	Dd map[uint8]map[NStr]string `json:",omitzero"`
}

type S201 struct {
	B Px `json:",string"`
	Id bool `json:",omitzero"`
}

type S200 struct {
	Id S201 `json:"x,omitempty"`
	Dd *rune `json:"-,"`
}

type S202 struct {
	S55 `json:"emb"`
	S84 
}

type D204 map[string]NFlt

type S203 struct {
	Über []map[string]*uint16 `xml:"z"`
	S41 `json:"emb"`
	Dd D204 `json:"x,omitempty"`
}

type S206 struct {
	B time.Time `json:"b"`
	A time.Time `xml:"z"`
	Id *int64 `json:"q r"`
	*S155 
}

type S205 struct {
	G bool `json:"-,"`
	Über S206 `json:",string"`
}

type S207 struct {
	C bool `json:",string"`
	S22 
}

type S208 struct {
	G Box[string] `json:"q r"`
	B NInt `json:",string"`
}

type S209 struct {
	Dd float32 `json:",string"`
	f []map[string]map[string]any `json:",string"`
	Über map[int]S80 `json:"q r"`
}

type S210 struct {
	A any `json:"-"`
}

type S211 struct {
	Über int `json:",string"`
	S160 
	S167 
	XMLName2 [3][2]json.RawMessage `json:"-"`
}

type S212 struct {
	Dd Box[S171] 
}

type S213 struct {
	C S128 `json:"c"`
	*S2 `json:"emb"`
	S151 `json:"emb"`
}

type D214 []S148

type S215 struct {
	Id bool `json:"id"`
}

type S216 struct {
	A S23 
	Dd string `json:"-,"`
	XMLName2 map[int]Tx `json:",omitzero"`
	C map[Tx]*float64 `json:",omitzero"`
}

type S217 struct {
	Dd float32 `json:",string"`
	B Tx `json:"-,"`
	f S123 `json:"-"`
}

type D219 map[string]Box[Js]

type D220 [2]NInt

type S218 struct {
	C Tx 
	Ee D219 `xml:"z"`
	A D220 
}

type S222 struct {
	Dd any 
}

type S221 struct {
	C S222 `json:"x,omitempty"`
}

type S223 struct {
	Über [0]*json.Number `json:"-"`
	S112 
}

type S224 struct {
	G [][][]NFlt `json:",string"`
	Ee int `json:"-,"`
	Id time.Time `json:",omitempty"`
}

type S226 struct {
	XMLName2 S75 `json:"a,omitempty"`
}

type S225 struct {
	XMLName2 S226 `json:",string"`
}

type S227 struct {
	Id Box[NStr] `json:"-"`
}

type S228 struct {
	Ee map[string]Px `json:",omitzero"`
	G any 
	C struct{} `json:",string"`
	f NStr `json:"-"`
}

type S229 struct {
	A Box[S169] `json:"a"`
}

type S230 struct {
	Über time.Duration 
	C string `json:"c"`
	XMLName2 *[2]time.Duration `json:"q r"`
}

type D232 map[string]any

type S231 struct {
	S207 
	Id D232 
}

type S233 struct {
	G error `json:"-,"`
}

type S235 struct {
	f [3]float32 `json:",omitzero"`
	Dd time.Time 
	A error `json:",omitzero"`
}

type S234 struct {
	*S97 
	C Box[*map[uint8]rune] `json:",omitzero"`
	Dd map[NStr]S135 `json:",omitzero"`
	A [2]S235 
	f string `json:",omitzero"`
}

type S238 struct {
	Über NFlt `json:",omitzero"`
}

type D237 map[string]S238

type S236 struct {
	A []D237 `json:",string"`
}

type D240 map[string][][]byte

type S239 struct {
	B [2]D240 `json:",omitzero"`
}

type S241 struct {
	Über uint8 
	S212 
	C struct{} `json:"-,"`
}

type S242 struct {
	G *[]int 
	XMLName2 Box[map[int]NFlt] `xml:"z"`
}

type S243 struct {
	G Px `json:",omitempty"`
	A json.Number `json:",string"`
	S97 
}

type D245 map[string]json.Number

type S246 struct {
	G Box[uint8] `json:"x,omitempty"`
	*S193 
	S122 
}

type S244 struct {
	B map[uint8][]D245 `json:",omitzero"`
	Dd Box[S246] `json:"y,omitempty"`
	*S55 `json:"emb"`
}

type S247 struct {
	C NFlt `json:",omitempty"`
	G [2][]float32 `json:"g"`
}

type S248 struct {
	Id S109 `xml:"z"`
	f map[Tx][]int8 `json:",omitempty"`
	*S109 
}

type S249 struct {
	G int `xml:"z"`
}

type S251 struct {
	G int64 
	C map[NInt]uint8 `json:",omitzero"`
}

type S250 struct {
	*S239 
	C S251 `json:"q r"`
	f map[string]map[string]error `json:",omitzero"`
}

type S253 struct {
	Über []NFlt `json:",omitempty"`
	A []bool `json:"a"`
	G NStr `json:",omitempty"`
	f Js `json:"q r"`
}

type S255 struct {
	A NStr `json:",string"`
	G rune `json:",omitempty"`
}

type S254 struct {
	XMLName2 S255 `json:"q r"`
	S170 `json:"emb"`
	S195 
}

type D256 map[string][]NFlt

type S252 struct {
	A S253 `xml:"z"`
	B S254 `json:",omitzero"`
	Id D256 `json:",string"`
	*S184 
}

type S257 struct {
	f rune `json:"q r"`
}

type S258 struct {
	Ee uint8 `json:",omitempty"`
}

type S261 struct {
	B string `json:"b"`
	C bool `json:"a,omitempty"`
	G int64 `json:"-,"`
}

type S260 struct {
	A map[NStr]S261 
	f rune `json:"-"`
	G Box[map[NStr]time.Time] `json:"-"`
}

type D262 [2]NBool

type S259 struct {
	Über S260 `json:",omitempty"`
	Dd []D262 `json:"-"`
}

type S264 struct {
	G map[Tx]time.Duration 
	*S171 
}

type S263 struct {
	G S264 
	Id Px `xml:"z"`
}

type S265 struct {
	XMLName2 []byte `json:",omitempty"`
	A time.Duration `json:"a,omitempty"`
	S125 `json:"emb"`
	Ee time.Time `json:",string"`
}

type S266 struct {
	Ee uint8 `json:"ee"`
	G []byte 
	C NStr 
	Dd map[NInt]any `xml:"z"`
}

type S267 struct {
	S44 
	Dd int64 `json:",omitempty"`
}

type D269 [2]*map[NStr]any

type S270 struct {
	Id uint16 
	f *map[string]Js `json:"y,omitempty"`
	*S134 `json:"emb"`
}

type S268 struct {
	C D269 `json:",omitzero"`
	Id uint8 `json:"id"`
	*S249 
	f S270 `json:"f"`
}

type S271 struct {
	XMLName2 time.Duration `json:",omitzero"`
	f S164 `json:"-,"`
	S80 
}

type S272 struct {
	Id [][3]int8 `json:"-,"`
	*S251 
	A S165 `json:"a"`
}

type D274 [2]int64

type S273 struct {
	A [3]D274 `json:"a"`
}

type S275 struct {
	B string `json:"b"`
	XMLName2 [1]int 
}

type S276 struct {
	Ee *int64 
	Über []json.RawMessage `json:"x,omitempty"`
	C int8 
}

type S277 struct {
	Über Box[*[]time.Time] `xml:"z"`
	B S161 `json:"-"`
	Id error `json:"id"`
}

type S278 struct {
	Id string `xml:"z"`
}

type S279 struct {
	S208 `json:"emb"`
	f S66 `json:"-"`
	XMLName2 json.RawMessage `json:"xmlname2"`
}

type D281 map[string]string

type S280 struct {
	A Js `json:"a"`
	Dd []D281 `json:"-,"`
	Über map[int]NInt `json:"-,"`
}

type S282 struct {
	Dd map[Tx]S50 `xml:"z"`
	S158 
}

func c0() {
	var v S1 = S1{B: 0, C: ptr[[3]string]([3]string{}), Dd: "", Ee: "a"}
	check(0, v)
}

func c1() {
	var v S2 = S2{S1: S1{B: 1<<53, Dd: "ns"}}
	check(1, v)
}

func c2() {
	var v S3 = S3{Dd: nil, S2: ptr[S2](S2{S1: S1{B: 0, C: ptr[[3]string]([3]string{}), Dd: "", Ee: "\xff"}}), C: []*int8{ptr[int8](0), ptr[int8](-8)}}
	check(2, v)
}

func c3() {
	var v S4 = S4{Über: ptr[D5](D5{"a": 0}), A: D6{ptr[uint16](0)}, Ee: -3, C: map[NInt][]bool{}}
	check(3, v)
}

func c4() {
	var v S7 = S7{f: map[NInt]uint8{12: 7}, A: S1{B: 0, C: ptr[[3]string]([3]string{"<é&\n>", "<é&\n>"}), Dd: "", Ee: "<é&\n>"}}
	check(4, v)
}

func c5() {
	var v S8 = S8{}
	check(5, v)
}

func c6() {
	var v string = ""
	check(6, v)
}

func c7() {
	var v S9 = S9{XMLName2: nil}
	check(7, v)
}

func c8() {
	var v NInt = 0
	check(8, v)
}

func c9() {
	var v S11 = S11{S4: S4{Über: ptr[D5](D5{"a": 1500, "é": 0, "b": 0}), A: D6{ptr[uint16](0)}, C: map[NInt][]bool{12: []bool{false, true}}}, Ee: time.Time{}, Dd: nil}
	check(9, v)
}

func c10() {
	var v S13 = S13{Dd: 7}
	check(10, v)
}

func c11() {
	var v S14 = S14{G: [3]*map[NInt]string{ptr[map[NInt]string](map[NInt]string{3: ""}), ptr[map[NInt]string](map[NInt]string{3: "\xff"}), ptr[map[NInt]string](nil)}, Über: D15{[1]*int64{ptr[int64](1<<53)}}, XMLName2: []D16{D16{map[uint8]error{1: nil}, map[uint8]error{1: nil, 200: nil}}, D16{map[uint8]error{200: nil, 1: nil}, map[uint8]error{1: nil, 200: nil}}}}
	check(11, v)
}

func c12() {
	var v S17 = S17{G: nil, C: [][3]*string{[3]*string{}}, Id: 0}
	check(12, v)
}

func c13() {
	var v S18 = S18{f: 65535, G: 0, XMLName2: ""}
	check(13, v)
}

func c14() {
	var v S19 = S19{Über: 0, A: false, B: nil, Id: nil}
	check(14, v)
}

func c15() {
	var v time.Time = time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)
	check(15, v)
}

func c16() {
	var v S20 = S20{XMLName2: 1500}
	check(16, v)
}

func c17() {
	var v S22 = S22{Id: ptr[rune](0)}
	check(17, v)
}

func c18() {
	var v S23 = S23{XMLName2: 0}
	check(18, v)
}

func c19() {
	var v S24 = S24{Id: S18{f: 65535, XMLName2: ""}, B: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}
	check(19, v)
}

func c20() {
	var v *[]NBool = nil
	check(20, v)
}

func c21() {
	var v S28 = S28{Über: []S29{S29{}, S29{f: 0}, S29{Ee: 0, f: 0}}, Ee: "12.50", S8: S8{S3: nil}}
	check(21, v)
}

func c22() {
	var v map[string]S30 = map[string]S30{"é": S30{Ee: Box[map[string]uint8]{V: map[string]uint8{"b": 0, "é": 7}, N: 2}}, "b": S30{Ee: Box[map[string]uint8]{V: nil, N: 0}, Über: nil}, "a": S30{Über: ptr[map[uint8]rune](map[uint8]rune{1: 'x'})}}
	check(22, v)
}

func c23() {
	var v time.Duration = 0
	check(23, v)
}

func c24() {
	var v S31 = S31{f: Box[Box[json.RawMessage]]{V: Box[json.RawMessage]{V: json.RawMessage(`{"r":[1,2]}`), N: 2}, N: 1}}
	check(24, v)
}

func c25() {
	var v S32 = S32{Dd: []S2{S2{S1: S1{C: ptr[[3]string]([3]string{}), Ee: "\xff"}}, S2{S1: S1{B: 1<<53, C: ptr[[3]string]([3]string{}), Dd: ""}}, S2{S1: S1{B: 0, C: ptr[[3]string]([3]string{"", "", "\xff"}), Dd: "ns", Ee: "<é&\n>"}}}}
	check(25, v)
}

func c26() {
	var v map[int]float64 = map[int]float64{9: 0, -1: -2e30}
	check(26, v)
}

func c27() {
	var v S33 = S33{S7: ptr[S7](S7{f: map[NInt]uint8{3: 0, 12: 7}, A: S1{C: ptr[[3]string]([3]string{}), Dd: "", Ee: "<é&\n>"}}), f: Js{9}}
	check(27, v)
}

func c28() {
	var v S34 = S34{G: true}
	check(28, v)
}

func c29() {
	var v S35 = S35{A: Box[any]{V: []any{1, "x", nil}, N: 2}, G: 4, Dd: 7}
	check(29, v)
}

func c30() {
	var v []S36 = []S36{S36{XMLName2: S37{XMLName2: nil}}, S36{G: ptr[S7](S7{A: S1{B: 1<<53, C: nil, Dd: "", Ee: ""}}), XMLName2: S37{C: nil}, Dd: S38{S28: ptr[S28](S28{Über: nil, S8: S8{S3: nil}}), Id: D39{0, 0, 0.1}, f: []NInt{}, XMLName2: "12.50"}}, S36{G: nil, XMLName2: S37{f: []Px{Px{}, Px{}, Px{}}, C: json.RawMessage(`{"r":[1,2]}`)}, Dd: S38{S28: nil, Id: D39{0}, f: []NInt{0}, XMLName2: "12.50"}}}
	check(30, v)
}

func c31() {
	var v *[]S14 = ptr[[]S14]([]S14{S14{Ee: Box[*[]error]{V: ptr[[]error](nil), N: 1}, G: [3]*map[NInt]string{}, Über: D15{[1]*int64{nil}, [1]*int64{nil}, [1]*int64{nil}}, XMLName2: []D16{D16{}, D16{map[uint8]error{}}}}})
	check(31, v)
}

func c32() {
	var v S40 = S40{B: nil}
	check(32, v)
}

func c33() {
	var v S41 = S41{G: S28{Über: nil}, XMLName2: S42{Ee: struct{}{}}}
	check(33, v)
}

func c34() {
	var v S43 = S43{Ee: 0}
	check(34, v)
}

func c35() {
	var v S44 = S44{S18: S18{G: 0}}
	check(35, v)
}

func c36() {
	var v S45 = S45{f: ptr[NFlt](2.5), S37: nil, S25: ptr[S25](S25{Ee: D26{D27{}}, A: 0, f: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}), Id: 2.5}
	check(36, v)
}

func c37() {
	var v struct{} = struct{}{}
	check(37, v)
}

func c38() {
	var v **json.Number = nil
	check(38, v)
}

func c39() {
	var v Tx = Tx{}
	check(39, v)
}

func c40() {
	var v S46 = S46{B: 0, f: map[string]S11{"é": S11{S4: S4{Über: ptr[D5](D5{}), A: D6{nil}, Ee: 5}, Ee: time.Time{}, Dd: nil}}, XMLName2: 0}
	check(40, v)
}

func c41() {
	var v S44 = S44{S18: S18{f: 0, G: 0, XMLName2: ""}, A: []NStr{"", "ns", ""}}
	check(41, v)
}

func c42() {
	var v S47 = S47{f: ""}
	check(42, v)
}

func c43() {
	var v S48 = S48{Über: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), S23: S23{}, XMLName2: map[int][]error{-1: []error{nil, nil, nil}, 10: []error{}}}
	check(43, v)
}

func c44() {
	var v S49 = S49{Ee: [2]string{""}}
	check(44, v)
}

func c45() {
	var v S50 = S50{Id: "", S33: nil, Über: []*uint16{nil}}
	check(45, v)
}

func c46() {
	var v S51 = S51{}
	check(46, v)
}

func c47() {
	var v S54 = S54{f: Box[S38]{V: S38{S28: ptr[S28](S28{Über: []S29{}, S8: S8{S3: nil}}), Id: nil, XMLName2: "12.50"}, N: 1}}
	check(47, v)
}

func c48() {
	var v Js = Js{9}
	check(48, v)
}

func c49() {
	var v map[NStr]Box[Tx] = map[NStr]Box[Tx]{"n": Box[Tx]{V: Tx{}, N: 2}}
	check(49, v)
}

func c50() {
	var v S55 = S55{Über: []byte("hi"), S25: S25{S11: S11{Dd: nil}, Ee: nil, C: Box[[]byte]{V: nil, N: 3}, A: 'x', f: time.Time{}}}
	check(50, v)
}

func c51() {
	var v S56 = S56{Über: json.RawMessage(`{"r":[1,2]}`)}
	check(51, v)
}

func c52() {
	var v any = true
	check(52, v)
}

func c53() {
	var v Box[[][]D58] = Box[[][]D58]{V: [][]D58{[]D58{D58{"a": []byte{}}, D58{"a": []byte{}, "b": []byte("hi"), "é": []byte("hi")}, D58{"a": []byte("hi")}}, []D58{}}, N: 2}
	check(53, v)
}

func c54() {
	var v []uint16 = []uint16{0, 0, 65535}
	check(54, v)
}

func c55() {
	var v json.RawMessage = nil
	check(55, v)
}

func c56() {
	var v S59 = S59{S47: S47{f: "ns"}, C: "0"}
	check(56, v)
}

func c57() {
	var v S60 = S60{XMLName2: Box[int8]{V: -8, N: 1}}
	check(57, v)
}

func c58() {
	var v Box[json.Number] = Box[json.Number]{V: "12.50", N: 1}
	check(58, v)
}

func c59() {
	var v S61 = S61{S17: S17{G: nil, C: [][3]*string{[3]*string{ptr[string]("")}}, Id: 65535}, Über: 0, XMLName2: Box[int64]{V: 1<<53, N: 0}}
	check(59, v)
}

func c60() {
	var v S62 = S62{Dd: 0}
	check(60, v)
}

func c61() {
	var v Js = Js{9}
	check(61, v)
}

func c62() {
	var v S63 = S63{Id: ptr[S37](S37{C: nil}), XMLName2: -3}
	check(62, v)
}

func c63() {
	var v S64 = S64{C: map[uint8]Px{}}
	check(63, v)
}

func c64() {
	var v S65 = S65{Ee: Box[float32]{V: 0.1, N: 1}, Dd: 0}
	check(64, v)
}

func c65() {
	var v S66 = S66{XMLName2: D67{[3]NStr{"ns"}, [3]NStr{"", "", ""}}}
	check(65, v)
}

func c66() {
	var v NFlt = 0
	check(66, v)
}

func c67() {
	var v S68 = S68{B: ptr[[]string]([]string{""}), G: Px{4}, S20: nil}
	check(67, v)
}

func c68() {
	var v S69 = S69{f: []*bool{ptr[bool](true), ptr[bool](false), ptr[bool](true)}, B: map[NInt]int{3: 5}, Ee: nil, Dd: map[string]Px{}}
	check(68, v)
}

func c69() {
	var v S70 = S70{XMLName2: 0}
	check(69, v)
}

func c70() {
	var v any = Tx{1}
	check(70, v)
}

func c71() {
	var v S72 = S72{Dd: Box[any]{V: map[string]any{"k": 1.5, "a": nil}, N: 1}, Id: ptr[[]uint16]([]uint16{0, 0}), A: [3]map[NInt]S73{}}
	check(71, v)
}

func c72() {
	var v S74 = S74{XMLName2: 0}
	check(72, v)
}

func c73() {
	var v S75 = S75{f: Box[map[string]uint16]{V: map[string]uint16{"b": 65535, "é": 65535, "a": 0}, N: 2}}
	check(73, v)
}

func c74() {
	var v map[NStr]S35 = map[NStr]S35{}
	check(74, v)
}

func c75() {
	var v S76 = S76{A: struct{}{}}
	check(75, v)
}

func c76() {
	var v S77 = S77{Dd: D78{}}
	check(76, v)
}

func c77() {
	var v float64 = 0
	check(77, v)
}

func c78() {
	var v S79 = S79{Id: Box[*any]{V: ptr[any](nil), N: 1}, f: json.RawMessage(`{"r":[1,2]}`), B: S56{Dd: map[string]*D57{"a": ptr[D57](nil)}, Über: nil}}
	check(78, v)
}

func c79() {
	var v Box[[]json.RawMessage] = Box[[]json.RawMessage]{V: []json.RawMessage{json.RawMessage(`{"r":[1,2]}`), nil}, N: 2}
	check(79, v)
}

func c80() {
	var v []S38 = []S38{S38{S28: ptr[S28](S28{Ee: "0"}), Id: D39{0, 0, 0}, f: []NInt{0, 0}, XMLName2: "12.50"}}
	check(80, v)
}

func c81() {
	var v []Js = []Js{Js{9}, Js{}}
	check(81, v)
}

func c82() {
	var v S81 = S81{C: S82{C: S83{Ee: nil, G: 'x'}, Über: map[uint8]int8{1: -8, 200: 0}, G: Px{}, B: nil}, f: []Box[NStr]{Box[NStr]{V: "", N: 2}}}
	check(82, v)
}

func c83() {
	var v []map[string][]map[string]int64 = []map[string][]map[string]int64{map[string][]map[string]int64{"b": []map[string]int64{map[string]int64{}, map[string]int64{"a": 0, "b": 0}}, "a": []map[string]int64{map[string]int64{"b": 1<<53, "é": 0}, nil}}, map[string][]map[string]int64{"a": nil, "b": []map[string]int64{map[string]int64{}}}}
	check(83, v)
}

func c84() {
	var v bool = true
	check(84, v)
}

func c85() {
	var v S84 = S84{C: ptr[S85](S85{XMLName2: 1e-7, C: 0}), XMLName2: D86{}, Über: nil}
	check(85, v)
}

func c86() {
	var v S88 = S88{Dd: 1.5, C: S89{}, S38: ptr[S38](S38{S28: ptr[S28](S28{Über: nil, Ee: "12.50", S8: S8{S3: nil}}), Id: D39{}, f: []NInt{0, 0}})}
	check(86, v)
}

func c87() {
	var v S91 = S91{A: ptr[D92](D92{0, 0}), B: D93{"b": 0}}
	check(87, v)
}

func c88() {
	var v uint16 = 65535
	check(88, v)
}

func c89() {
	var v []S94 = []S94{S94{}}
	check(89, v)
}

func c90() {
	var v S95 = S95{Über: ptr[[0]map[string]int]([0]map[string]int{})}
	check(90, v)
}

func c91() {
	var v string = "<é&\n>"
	check(91, v)
}

func c92() {
	var v [][]map[string]S96 = [][]map[string]S96{}
	check(92, v)
}

func c93() {
	var v S97 = S97{XMLName2: -8, Dd: Px{}, B: 0}
	check(93, v)
}

func c94() {
	var v S98 = S98{}
	check(94, v)
}

func c95() {
	var v S99 = S99{f: D100{time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}, A: 2.5}
	check(95, v)
}

func c96() {
	var v S101 = S101{Dd: ptr[any]([]any{1, "x", nil})}
	check(96, v)
}

func c97() {
	var v S102 = S102{G: [1]Js{}, Ee: D103{S104{Ee: json.RawMessage(`{"r":[1,2]}`)}}}
	check(97, v)
}

func c98() {
	var v S105 = S105{G: 0, f: map[string]NInt{"b": 4, "a": 4}, B: S59{S47: S47{S44: ptr[S44](S44{S18: S18{f: 0, XMLName2: "a"}}), f: ""}, C: "0"}, Ee: [2]map[int]uint16{map[int]uint16{}, map[int]uint16{-1: 65535, 10: 0}}}
	check(98, v)
}

func c99() {
	var v NInt = 4
	check(99, v)
}

func c100() {
	var v *map[string]rune = ptr[map[string]rune](map[string]rune{})
	check(100, v)
}

func c101() {
	var v S106 = S106{B: S63{Id: ptr[S37](S37{f: []Px{Px{4}}, XMLName2: []byte{}, C: nil})}, S75: nil, f: 7, G: Box[S107]{V: S107{S38: S38{S28: nil, Id: D39{0, 0.1}}, A: []struct{}{struct{}{}, struct{}{}, struct{}{}}, B: [2]json.Number{"0"}}, N: 1}}
	check(101, v)
}

func c102() {
	var v D108 = D108{S73{G: Tx{}, A: 0}}
	check(102, v)
}

func c103() {
	var v S109 = S109{C: 0, B: map[string]float32{"é": 0}}
	check(103, v)
}

func c104() {
	var v S110 = S110{G: [2]map[uint8]any{map[uint8]any{1: map[string]any{"k": 1.5, "a": nil}, 200: []any{1, "x", nil}}, map[uint8]any{}}, C: S51{}, B: json.RawMessage(`{"r":[1,2]}`)}
	check(104, v)
}

func c105() {
	var v Js = Js{}
	check(105, v)
}

func c106() {
	var v S111 = S111{B: nil, S43: S43{Ee: -8}, Über: S112{Über: S14{Ee: Box[*[]error]{V: nil, N: 2}, G: [3]*map[NInt]string{}, Über: D15{[1]*int64{}, [1]*int64{nil}, [1]*int64{}}}, C: [2]int64{0}}}
	check(106, v)
}

func c107() {
	var v S114 = S114{Über: Js{9}, Dd: struct{}{}, A: struct{}{}}
	check(107, v)
}

func c108() {
	var v S115 = S115{A: []json.RawMessage{nil, json.RawMessage(`{"r":[1,2]}`)}, f: nil}
	check(108, v)
}

func c109() {
	var v int8 = -8
	check(109, v)
}

func c110() {
	var v Js = Js{}
	check(110, v)
}

func c111() {
	var v **[]bool = ptr[*[]bool](ptr[[]bool]([]bool{false}))
	check(111, v)
}

func c112() {
	var v S117 = S117{Über: true, A: S118{XMLName2: Box[NBool]{V: true, N: 3}, Id: []time.Time{time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), time.Time{}}, f: 0.1}, G: map[string]map[int]error{"a": nil}, Id: nil, f: Px{4}}
	check(112, v)
}

func c113() {
	var v S119 = S119{}
	check(113, v)
}

func c114() {
	var v S120 = S120{C: [0]NFlt{}, A: nil, Id: Tx{}}
	check(114, v)
}

func c115() {
	var v S122 = S122{B: S123{XMLName2: map[string]int8{"a": -8, "é": -8, "b": 0}, A: Box[Px]{V: Px{4}, N: 0}}, G: ptr[[0]uint8]([0]uint8{}), A: ptr[json.RawMessage](json.RawMessage(`{"r":[1,2]}`))}
	check(115, v)
}

func c116() {
	var v S124 = S124{Dd: S125{f: ptr[map[Tx]error](map[Tx]error{Tx{1}: nil, Tx{2}: nil}), Ee: nil}, XMLName2: nil}
	check(116, v)
}

func c117() {
	var v S126 = S126{Id: map[string][3]any{"a": [3]any{[]any{1, "x", nil}, []any{1, "x", nil}, nil}}}
	check(117, v)
}

func c118() {
	var v S127 = S127{S46: ptr[S46](S46{Dd: []map[string]Box[int8]{}, f: map[string]S11{"b": S11{S4: S4{Über: nil, A: D6{}, Ee: -3, C: nil}, Ee: time.Time{}}, "é": S11{Ee: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), Dd: nil}}, XMLName2: 0}), Ee: ptr[[]map[string]uint16]([]map[string]uint16{map[string]uint16{"é": 0}})}
	check(118, v)
}

func c119() {
	var v S128 = S128{C: 65535, S102: ptr[S102](S102{XMLName2: struct{}{}, Ee: D103{S104{Ee: json.RawMessage(`{"r":[1,2]}`), Id: nil}}})}
	check(119, v)
}

func c120() {
	var v int8 = -8
	check(120, v)
}

func c121() {
	var v S129 = S129{Ee: ptr[S130](S130{f: 0, Ee: 0})}
	check(121, v)
}

func c122() {
	var v []json.Number = []json.Number{"12.50"}
	check(122, v)
}

func c123() {
	var v S131 = S131{A: false, Id: true, Über: -3}
	check(123, v)
}

func c124() {
	var v S132 = S132{}
	check(124, v)
}

func c125() {
	var v S134 = S134{}
	check(125, v)
}

func c126() {
	var v S135 = S135{A: map[string]json.Number{"é": "0", "a": "0"}}
	check(126, v)
}

func c127() {
	var v S136 = S136{Dd: D137{}, G: []D138{D138{}, D138{"a": nil, "é": nil}}}
	check(127, v)
}

func c128() {
	var v S139 = S139{Ee: []NInt{}}
	check(128, v)
}

func c129() {
	var v S140 = S140{Id: S127{S46: ptr[S46](S46{B: 0}), Ee: ptr[[]map[string]uint16]([]map[string]uint16{map[string]uint16{"a": 0, "é": 0}, map[string]uint16{"b": 0, "é": 0, "a": 65535}})}}
	check(129, v)
}

func c130() {
	var v D141 = D141{}
	check(130, v)
}

func c131() {
	var v S142 = S142{A: nil}
	check(131, v)
}

func c132() {
	var v S143 = S143{f: []S76{S76{A: struct{}{}}, S76{A: struct{}{}}}, C: [0]int64{}}
	check(132, v)
}

func c133() {
	var v S144 = S144{XMLName2: 1500}
	check(133, v)
}

func c134() {
	var v S145 = S145{C: struct{}{}, XMLName2: [][]uint8{[]uint8{}, []uint8{0, 0}}, Über: Box[string]{V: "\xff", N: 1}}
	check(134, v)
}

func c135() {
	var v S146 = S146{Über: Box[map[uint8]NBool]{V: map[uint8]NBool{1: false, 200: true}, N: 1}}
	check(135, v)
}

func c136() {
	var v S147 = S147{G: [2]Box[float32]{Box[float32]{V: 0, N: 2}}}
	check(136, v)
}

func c137() {
	var v S148 = S148{f: "12.50", Ee: nil}
	check(137, v)
}

func c138() {
	var v S151 = S151{Dd: D152{[0]D153{}}, Ee: nil}
	check(138, v)
}

func c139() {
	var v S154 = S154{B: nil}
	check(139, v)
}

func c140() {
	var v S155 = S155{B: map[NInt][]byte{3: nil}}
	check(140, v)
}

func c141() {
	var v S156 = S156{B: Box[int8]{V: -8, N: 0}, Ee: Px{}, S1: S1{B: 0, C: ptr[[3]string]([3]string{"", "", "a"}), Dd: "", Ee: ""}}
	check(141, v)
}

func c142() {
	var v D157 = D157{S158{}, S158{Id: "12.50"}, S158{Id: "12.50"}}
	check(142, v)
}

func c143() {
	var v S159 = S159{}
	check(143, v)
}

func c144() {
	var v S160 = S160{B: Box[Box[*int8]]{V: Box[*int8]{V: ptr[int8](-8), N: 0}, N: 0}, G: ptr[map[uint8]*uint8](map[uint8]*uint8{200: ptr[uint8](7), 1: ptr[uint8](0)})}
	check(144, v)
}

func c145() {
	var v S161 = S161{f: [1]bool{}, G: ptr[Box[time.Time]](Box[time.Time]{V: time.Time{}, N: 2}), C: nil}
	check(145, v)
}

func c146() {
	var v S164 = S164{XMLName2: map[string]NStr{"b": "", "a": "", "é": ""}}
	check(146, v)
}

func c147() {
	var v int64 = 0
	check(147, v)
}

func c148() {
	var v S147 = S147{G: [2]Box[float32]{}}
	check(148, v)
}

func c149() {
	var v S165 = S165{Dd: ptr[*int64](nil), XMLName2: ptr[S166](S166{Dd: nil, S62: S62{Dd: 0, A: []S23{S23{XMLName2: 0}}}}), S37: nil}
	check(149, v)
}

func c150() {
	var v S167 = S167{A: ptr[*Tx](ptr[Tx](Tx{})), B: D168{map[Tx]error{Tx{1}: nil}, map[Tx]error{Tx{1}: nil, Tx{2}: nil}, nil}}
	check(150, v)
}

func c151() {
	var v S170 = S170{S114: S114{Über: Js{9}, Dd: struct{}{}, A: struct{}{}}, C: ptr[*NFlt](ptr[NFlt](0))}
	check(151, v)
}

func c152() {
	var v S171 = S171{Id: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}
	check(152, v)
}

func c153() {
	var v S172 = S172{}
	check(153, v)
}

func c154() {
	var v S173 = S173{XMLName2: true, Ee: json.RawMessage(`{"r":[1,2]}`)}
	check(154, v)
}

func c155() {
	var v S174 = S174{Über: Box[S175]{V: S175{B: 0, Id: 'x'}, N: 1}}
	check(155, v)
}

func c156() {
	var v S177 = S177{Id: nil, Dd: []any{1, "x", nil}, S123: S123{XMLName2: map[string]int8{"b": -8, "a": -8, "é": 0}, A: Box[Px]{V: Px{}, N: 3}}}
	check(156, v)
}

func c157() {
	var v S178 = S178{XMLName2: -8, G: 0, Ee: S179{Dd: struct{}{}}, Dd: 0.1}
	check(157, v)
}

func c158() {
	var v S180 = S180{B: [2]json.Number{"12.50"}}
	check(158, v)
}

func c159() {
	var v Js = Js{9}
	check(159, v)
}

func c160() {
	var v S181 = S181{Id: map[string]bool{"é": false}}
	check(160, v)
}

func c161() {
	var v S182 = S182{A: false, S109: S109{Id: map[string][3]bool{"b": [3]bool{}}, S35: S35{f: nil, C: [][]rune{[]rune{0, 'x', 'x'}, []rune{'x', 'x'}}, A: Box[any]{V: true, N: 2}, G: 0, Dd: 0}, C: 65535, B: map[string]float32{"é": 0.1, "a": 0}}}
	check(161, v)
}

func c162() {
	var v S183 = S183{f: [][]bool{[]bool{true}, nil}}
	check(162, v)
}

func c163() {
	var v S184 = S184{f: S185{B: false, G: []NBool{false}, f: -8, S96: nil}, A: nil, G: []*float64{ptr[float64](-2e30), ptr[float64](1e-7)}}
	check(163, v)
}

func c164() {
	var v S187 = S187{B: S188{Ee: ptr[error](nil), f: S189{Über: S18{f: 65535, G: 0}, B: []json.RawMessage{nil, json.RawMessage(`{"r":[1,2]}`), nil}}}}
	check(164, v)
}

func c165() {
	var v map[string]map[Tx]json.Number = nil
	check(165, v)
}

func c166() {
	var v S190 = S190{Id: map[int]int8{10: 0, -1: -8, 9: 0}, XMLName2: 1<<53}
	check(166, v)
}

func c167() {
	var v S191 = S191{G: 1<<53, XMLName2: ptr[[3]string]([3]string{"a"})}
	check(167, v)
}

func c168() {
	var v time.Time = time.Time{}
	check(168, v)
}

func c169() {
	var v []Js = []Js{Js{}}
	check(169, v)
}

func c170() {
	var v S192 = S192{C: 0, S14: ptr[S14](S14{Ee: Box[*[]error]{V: ptr[[]error]([]error{}), N: 0}, XMLName2: nil}), Dd: Js{}, f: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}
	check(170, v)
}

func c171() {
	var v float32 = 0.1
	check(171, v)
}

func c172() {
	var v S109 = S109{S35: S35{f: nil, C: [][]rune{}, G: 0, Dd: 0}, C: 0}
	check(172, v)
}

func c173() {
	var v S193 = S193{G: []*[]uint16{ptr[[]uint16]([]uint16{0}), ptr[[]uint16]([]uint16{0}), ptr[[]uint16]([]uint16{0, 65535})}, Über: 1<<53}
	check(173, v)
}

func c174() {
	var v S194 = S194{C: []S195{}, f: [0]D196{}, S181: nil, A: 1.5}
	check(174, v)
}

func c175() {
	var v int64 = 0
	check(175, v)
}

func c176() {
	var v []json.Number = []json.Number{"0", "0", "0"}
	check(176, v)
}

func c177() {
	var v S197 = S197{Über: S14{Ee: Box[*[]error]{V: ptr[[]error]([]error{nil, nil, nil}), N: 1}, Über: D15{[1]*int64{ptr[int64](0)}, [1]*int64{}, [1]*int64{ptr[int64](0)}}}}
	check(177, v)
}

func c178() {
	var v S198 = S198{B: 0.1, G: 0}
	check(178, v)
}

func c179() {
	var v S199 = S199{A: [3]*any{nil, ptr[any](true)}, f: map[int]uint16{10: 0, -1: 0, 9: 65535}, S136: ptr[S136](S136{Dd: D137{0, 0}, G: []D138{D138{"é": []byte("hi"), "a": nil, "b": nil}}})}
	check(179, v)
}

func c180() {
	var v S200 = S200{Id: S201{B: Px{4}, Id: true}, Dd: ptr[rune](0)}
	check(180, v)
}

func c181() {
	var v S202 = S202{S55: S55{Über: []byte("hi")}, S84: S84{XMLName2: nil, Über: nil, B: ptr[D87](D87{time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}), G: nil}}
	check(181, v)
}

func c182() {
	var v S203 = S203{Über: []map[string]*uint16{}, S41: S41{G: S28{Über: []S29{S29{Ee: 0, f: 1<<53}}, Ee: "0"}, Dd: [1][]byte{}, XMLName2: S42{S13: S13{Dd: 7}, Ee: struct{}{}}}, Dd: D204{"a": 0, "é": 2.5}}
	check(182, v)
}

func c183() {
	var v S205 = S205{G: false, Über: S206{B: time.Time{}, A: time.Time{}, Id: ptr[int64](0)}}
	check(183, v)
}

func c184() {
	var v S207 = S207{C: true}
	check(184, v)
}

func c185() {
	var v map[NInt]Tx = map[NInt]Tx{12: Tx{3}}
	check(185, v)
}

func c186() {
	var v S208 = S208{G: Box[string]{V: "", N: 2}, B: 4}
	check(186, v)
}

func c187() {
	var v S209 = S209{}
	check(187, v)
}

func c188() {
	var v S210 = S210{A: map[string]any{"k": 1.5, "a": nil}}
	check(188, v)
}

func c189() {
	var v Px = Px{}
	check(189, v)
}

func c190() {
	var v S211 = S211{S160: S160{B: Box[Box[*int8]]{V: Box[*int8]{V: ptr[int8](0), N: 1}, N: 3}, G: ptr[map[uint8]*uint8](map[uint8]*uint8{1: ptr[uint8](0), 200: nil})}, S167: S167{A: ptr[*Tx](ptr[Tx](Tx{})), B: nil, Id: Box[S169]{V: S169{f: 0}, N: 3}}, XMLName2: [3][2]json.RawMessage{}}
	check(190, v)
}

func c191() {
	var v S212 = S212{}
	check(191, v)
}

func c192() {
	var v S213 = S213{C: S128{C: 65535, S105: S105{G: 0, f: map[string]NInt{"b": 0}, B: S59{S47: S47{S44: nil}, C: "12.50"}, C: []time.Time{time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), time.Time{}}}}, S2: ptr[S2](S2{S1: S1{C: ptr[[3]string]([3]string{}), Dd: "ns", Ee: ""}}), S151: S151{Dd: D152{}, Ee: Tx{1}}}
	check(192, v)
}

func c193() {
	var v []bool = []bool{}
	check(193, v)
}

func c194() {
	var v D214 = D214{S148{f: "0", Id: S149{G: D150{"a": 65535, "b": 0}, Id: map[string]struct{}{"b": struct{}{}, "a": struct{}{}}}}}
	check(194, v)
}

func c195() {
	var v S215 = S215{Id: false}
	check(195, v)
}

func c196() {
	var v S216 = S216{A: S23{XMLName2: 'x'}, Dd: "<é&\n>", XMLName2: map[int]Tx{9: Tx{}, -1: Tx{3}}, C: map[Tx]*float64{Tx{1}: ptr[float64](1.5)}}
	check(196, v)
}

func c197() {
	var v S217 = S217{Dd: 0, B: Tx{}, f: S123{XMLName2: map[string]int8{"a": -8, "é": -8}}}
	check(197, v)
}

func c198() {
	var v S218 = S218{A: D220{4}}
	check(198, v)
}

func c199() {
	var v S221 = S221{C: S222{Dd: nil}}
	check(199, v)
}

func c200() {
	var v S223 = S223{Über: [0]*json.Number{}, S112: S112{Über: S14{Ee: Box[*[]error]{V: nil, N: 0}, G: [3]*map[NInt]string{ptr[map[NInt]string](nil)}, Über: D15{[1]*int64{}}, XMLName2: []D16{D16{map[uint8]error{}}}}, C: [2]int64{0, 1<<53}}}
	check(200, v)
}

func c201() {
	var v S224 = S224{G: [][][]NFlt{[][]NFlt{[]NFlt{2.5, 2.5}, []NFlt{2.5}}, [][]NFlt{[]NFlt{2.5}, []NFlt{2.5, 2.5, 0}}}, Ee: 0, Id: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}
	check(201, v)
}

func c202() {
	var v S225 = S225{XMLName2: S226{XMLName2: S75{f: Box[map[string]uint16]{V: map[string]uint16{"b": 0, "a": 0}, N: 1}}}}
	check(202, v)
}

func c203() {
	var v S227 = S227{Id: Box[NStr]{V: "", N: 3}}
	check(203, v)
}

func c204() {
	var v NInt = 0
	check(204, v)
}

func c205() {
	var v S228 = S228{Ee: map[string]Px{"a": Px{}}, C: struct{}{}, f: ""}
	check(205, v)
}

func c206() {
	var v S229 = S229{}
	check(206, v)
}

func c207() {
	var v time.Time = time.Time{}
	check(207, v)
}

func c208() {
	var v map[uint8]bool = map[uint8]bool{200: false, 1: false}
	check(208, v)
}

func c209() {
	var v S230 = S230{Über: 1500, XMLName2: ptr[[2]time.Duration]([2]time.Duration{})}
	check(209, v)
}

func c210() {
	var v S231 = S231{S207: S207{}}
	check(210, v)
}

func c211() {
	var v S233 = S233{G: nil}
	check(211, v)
}

func c212() {
	var v float64 = 1.5
	check(212, v)
}

func c213() {
	var v S109 = S109{Id: map[string][3]bool{"b": [3]bool{true}, "a": [3]bool{true}}, C: 0, B: map[string]float32{"é": 0, "a": 0, "b": 0}}
	check(213, v)
}

func c214() {
	var v S234 = S234{C: Box[*map[uint8]rune]{V: ptr[map[uint8]rune](map[uint8]rune{1: 'x', 200: 'x'}), N: 2}, Dd: map[NStr]S135{"n": S135{Dd: nil}, "m": S135{}}}
	check(214, v)
}

func c215() {
	var v S236 = S236{A: []D237{D237{"b": S238{Über: 0}}, D237{"é": S238{}, "b": S238{Über: 2.5}}}}
	check(215, v)
}

func c216() {
	var v S239 = S239{B: [2]D240{D240{"é": [][]byte{[]byte{}, nil}, "b": nil, "a": [][]byte{nil}}, D240{"é": [][]byte{nil, nil}}}}
	check(216, v)
}

func c217() {
	var v S241 = S241{Über: 0, S212: S212{}, C: struct{}{}}
	check(217, v)
}

func c218() {
	var v *map[NInt]int8 = ptr[map[NInt]int8](map[NInt]int8{3: 0})
	check(218, v)
}

func c219() {
	var v S242 = S242{G: nil, XMLName2: Box[map[int]NFlt]{V: map[int]NFlt{-1: 0}, N: 0}}
	check(219, v)
}

func c220() {
	var v S243 = S243{G: Px{4}, A: "0"}
	check(220, v)
}

func c221() {
	var v S244 = S244{B: map[uint8][]D245{200: []D245{D245{"a": "0"}, D245{"b": "12.50"}, D245{"a": "12.50", "é": "12.50", "b": "12.50"}}, 1: []D245{nil, D245{"é": "12.50", "a": "0"}}}, Dd: Box[S246]{V: S246{G: Box[uint8]{V: 7, N: 0}, S193: ptr[S193](S193{Über: 0}), S122: S122{S28: S28{Über: nil, Ee: "12.50", S8: S8{S3: nil}}, B: S123{XMLName2: map[string]int8{}}, G: ptr[[0]uint8]([0]uint8{}), A: nil}}, N: 1}, S55: ptr[S55](S55{S25: S25{S11: S11{S4: S4{Über: nil, A: nil, Ee: 0, C: nil}, Über: [3]D12{D12{0, 0}, D12{0, 0}}, Ee: time.Time{}, Dd: nil}, Ee: D26{nil}, A: 'x', f: time.Time{}}})}
	check(221, v)
}

func c222() {
	var v S247 = S247{C: 0, G: [2][]float32{[]float32{0.1, 0.1}, []float32{0}}}
	check(222, v)
}

func c223() {
	var v S248 = S248{Id: S109{Id: map[string][3]bool{"b": [3]bool{true, false}, "a": [3]bool{true, false, false}}, S35: S35{C: [][]rune{[]rune{0}}, A: Box[any]{V: Tx{1}, N: 0}, G: 0}, C: 0, B: map[string]float32{"é": 0.1, "a": 0.1, "b": 0}}, f: map[Tx][]int8{Tx{2}: []int8{0}, Tx{1}: []int8{-8, 0, -8}}, S109: ptr[S109](S109{S35: S35{C: [][]rune{[]rune{}, nil, []rune{}}, A: Box[any]{V: nil, N: 1}, G: 0, Dd: 0}, C: 65535, B: map[string]float32{"a": 0.1, "é": 0.1, "b": 0}})}
	check(223, v)
}

func c224() {
	var v S249 = S249{G: -3}
	check(224, v)
}

func c225() {
	var v *int = ptr[int](5)
	check(225, v)
}

func c226() {
	var v S250 = S250{S239: nil, C: S251{G: 0, C: map[NInt]uint8{12: 0}}}
	check(226, v)
}

func c227() {
	var v map[int]int = map[int]int{10: 0}
	check(227, v)
}

func c228() {
	var v S252 = S252{B: S254{XMLName2: S255{A: "", G: 'x'}, S170: S170{S114: S114{Dd: struct{}{}}, C: nil}}, Id: D256{"a": nil, "b": []NFlt{}}, S184: ptr[S184](S184{f: S185{B: false, A: ptr[string]("a"), G: []NBool{}, f: 0, S96: ptr[S96](S96{f: 0, C: struct{}{}, XMLName2: 1500, Ee: nil})}, A: nil, XMLName2: []D186{}})}
	check(228, v)
}

func c229() {
	var v S257 = S257{f: 'x'}
	check(229, v)
}

func c230() {
	var v S258 = S258{Ee: 0}
	check(230, v)
}

func c231() {
	var v S259 = S259{Über: S260{A: map[NStr]S261{"m": S261{C: false, G: 0}, "n": S261{B: "a", C: true}}, f: 'x'}}
	check(231, v)
}

func c232() {
	var v S263 = S263{G: S264{G: map[Tx]time.Duration{Tx{1}: 1500}, S171: ptr[S171](S171{Id: time.Time{}})}}
	check(232, v)
}

func c233() {
	var v S265 = S265{XMLName2: []byte{}, A: 1500, S125: S125{}}
	check(233, v)
}

func c234() {
	var v S266 = S266{Ee: 0, G: []byte{}, C: "ns", Dd: map[NInt]any{3: nil}}
	check(234, v)
}

func c235() {
	var v []string = nil
	check(235, v)
}

func c236() {
	var v S267 = S267{Dd: 0}
	check(236, v)
}

func c237() {
	var v json.Number = "0"
	check(237, v)
}

func c238() {
	var v S268 = S268{C: D269{nil}, Id: 0, S249: ptr[S249](S249{}), f: S270{Id: 65535, f: nil, S134: nil}}
	check(238, v)
}

func c239() {
	var v S271 = S271{XMLName2: 0, f: S164{XMLName2: map[string]NStr{"a": "ns", "b": "ns", "é": "ns"}}}
	check(239, v)
}

func c240() {
	var v float32 = 0.1
	check(240, v)
}

func c241() {
	var v S272 = S272{Id: [][3]int8{[3]int8{}, [3]int8{0}, [3]int8{0, -8}}, S251: ptr[S251](S251{G: 1<<53, C: map[NInt]uint8{}}), A: S165{Dd: ptr[*int64](ptr[int64](0)), S37: ptr[S37](S37{f: nil, XMLName2: []byte("hi")})}}
	check(241, v)
}

func c242() {
	var v S273 = S273{A: [3]D274{D274{1<<53, 0}, D274{1<<53, 0}}}
	check(242, v)
}

func c243() {
	var v [][]S275 = nil
	check(243, v)
}

func c244() {
	var v []map[string]S276 = nil
	check(244, v)
}

func c245() {
	var v S277 = S277{B: S161{f: [1]bool{}, G: ptr[Box[time.Time]](Box[time.Time]{V: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), N: 3}), C: nil}}
	check(245, v)
}

func c246() {
	var v S278 = S278{}
	check(246, v)
}

func c247() {
	var v S279 = S279{f: S66{XMLName2: D67{[3]NStr{}, [3]NStr{"ns"}, [3]NStr{"", "", ""}}}, XMLName2: nil}
	check(247, v)
}

func c248() {
	var v S280 = S280{A: Js{9}, Dd: []D281{D281{}, D281{"é": ""}}, Über: map[int]NInt{9: 4}}
	check(248, v)
}

func c249() {
	var v S282 = S282{Dd: map[Tx]S50{Tx{2}: S50{Id: "ns", S33: ptr[S33](S33{XMLName2: Box[map[Tx]*NBool]{V: nil, N: 3}, S7: nil, f: Js{9}}), Ee: nil}}, S158: S158{Id: "0"}}
	check(249, v)
}

func main() {
	c0()
	c1()
	c2()
	c3()
	c4()
	c5()
	c6()
	c7()
	c8()
	c9()
	c10()
	c11()
	c12()
	c13()
	c14()
	c15()
	c16()
	c17()
	c18()
	c19()
	c20()
	c21()
	c22()
	c23()
	c24()
	c25()
	c26()
	c27()
	c28()
	c29()
	c30()
	c31()
	c32()
	c33()
	c34()
	c35()
	c36()
	c37()
	c38()
	c39()
	c40()
	c41()
	c42()
	c43()
	c44()
	c45()
	c46()
	c47()
	c48()
	c49()
	c50()
	c51()
	c52()
	c53()
	c54()
	c55()
	c56()
	c57()
	c58()
	c59()
	c60()
	c61()
	c62()
	c63()
	c64()
	c65()
	c66()
	c67()
	c68()
	c69()
	c70()
	c71()
	c72()
	c73()
	c74()
	c75()
	c76()
	c77()
	c78()
	c79()
	c80()
	c81()
	c82()
	c83()
	c84()
	c85()
	c86()
	c87()
	c88()
	c89()
	c90()
	c91()
	c92()
	c93()
	c94()
	c95()
	c96()
	c97()
	c98()
	c99()
	c100()
	c101()
	c102()
	c103()
	c104()
	c105()
	c106()
	c107()
	c108()
	c109()
	c110()
	c111()
	c112()
	c113()
	c114()
	c115()
	c116()
	c117()
	c118()
	c119()
	c120()
	c121()
	c122()
	c123()
	c124()
	c125()
	c126()
	c127()
	c128()
	c129()
	c130()
	c131()
	c132()
	c133()
	c134()
	c135()
	c136()
	c137()
	c138()
	c139()
	c140()
	c141()
	c142()
	c143()
	c144()
	c145()
	c146()
	c147()
	c148()
	c149()
	c150()
	c151()
	c152()
	c153()
	c154()
	c155()
	c156()
	c157()
	c158()
	c159()
	c160()
	c161()
	c162()
	c163()
	c164()
	c165()
	c166()
	c167()
	c168()
	c169()
	c170()
	c171()
	c172()
	c173()
	c174()
	c175()
	c176()
	c177()
	c178()
	c179()
	c180()
	c181()
	c182()
	c183()
	c184()
	c185()
	c186()
	c187()
	c188()
	c189()
	c190()
	c191()
	c192()
	c193()
	c194()
	c195()
	c196()
	c197()
	c198()
	c199()
	c200()
	c201()
	c202()
	c203()
	c204()
	c205()
	c206()
	c207()
	c208()
	c209()
	c210()
	c211()
	c212()
	c213()
	c214()
	c215()
	c216()
	c217()
	c218()
	c219()
	c220()
	c221()
	c222()
	c223()
	c224()
	c225()
	c226()
	c227()
	c228()
	c229()
	c230()
	c231()
	c232()
	c233()
	c234()
	c235()
	c236()
	c237()
	c238()
	c239()
	c240()
	c241()
	c242()
	c243()
	c244()
	c245()
	c246()
	c247()
	c248()
	c249()
}
