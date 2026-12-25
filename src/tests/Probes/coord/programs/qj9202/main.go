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

type D4 []bool

type S3 struct {
	Über [3]string 
	XMLName2 int `json:"a,omitempty"`
	Dd D4 `json:",string"`
}

type S2 struct {
	A bool `json:",omitempty"`
	Ee S3 `json:"x,omitempty"`
}

type S1 struct {
	A S2 `json:",omitzero"`
	Id Js 
	XMLName2 Box[map[uint8]S3] `json:",omitempty"`
	Ee Box[map[NInt]*bool] `xml:"z"`
}

type S5 struct {
	XMLName2 S3 
	f [][]float32 `json:"f"`
}

type D6 map[string]error

type S7 struct {
	Über json.Number `json:"q r"`
}

type D8 map[string][]byte

type D10 [2][]*time.Time

type S9 struct {
	A D10 `json:",string"`
	XMLName2 uint8 `json:",omitempty"`
}

type S11 struct {
	C Box[[]json.RawMessage] 
	XMLName2 int `json:"y,omitempty"`
	Ee uint8 
}

type D13 map[string]map[string]NInt

type S12 struct {
	Dd S9 
	*S7 `json:"emb"`
	Id time.Time `json:"-,"`
	B [0]D13 `json:"-"`
	XMLName2 string `json:",omitzero"`
}

type D14 []error

type S16 struct {
	*S11 
	f float32 
}

type S15 struct {
	Id map[string]NFlt `json:"q r"`
	G map[NStr]map[NStr]NFlt 
	A S16 `json:"-"`
	*S2 
}

type S17 struct {
	f []byte `json:",omitzero"`
	*S15 
	*S16 `json:"emb"`
}

type S18 struct {
	G struct{} `json:"x,omitempty"`
	C int8 `json:"-,"`
}

type S19 struct {
	S5 `json:"emb"`
	C [3]S16 `json:",omitzero"`
}

type D22 map[string]NInt

type D21 []D22

type S20 struct {
	Ee map[string]any `json:"ee"`
	S1 
	G [0]NFlt `json:"g"`
	Dd D21 `json:"-,"`
}

type S24 struct {
	Über uint8 `json:"über"`
	Ee []byte `json:"-"`
	Dd bool 
}

type S23 struct {
	Über Box[S24] `json:"-"`
}

type S26 struct {
	A map[int]Px 
	G *[0]time.Duration `xml:"z"`
	Über uint8 `json:",omitempty"`
	C *[]int64 `json:",string"`
}

type S25 struct {
	XMLName2 NBool `json:"q r"`
	Id S26 `json:",omitempty"`
	S26 `json:"emb"`
	Über [][]NInt 
	B Js 
}

type D27 map[string]S23

type S28 struct {
	Dd NInt `xml:"z"`
	S20 
}

type D31 [2]NBool

type S30 struct {
	C D31 `xml:"z"`
	Über any `json:",string"`
	B uint16 
	Dd *float32 `json:"x,omitempty"`
}

type S29 struct {
	C [3][][]byte `json:",omitzero"`
	G struct{} `xml:"z"`
	Id S18 `json:"x,omitempty"`
	f map[int]S30 `json:"-,"`
}

type S32 struct {
	Ee []NStr `json:"ee"`
}

type S34 struct {
	f json.RawMessage `xml:"z"`
	Id NFlt `json:"id"`
}

type S33 struct {
	G S34 `json:",omitzero"`
}

type D36 map[string]uint16

type S35 struct {
	A D36 `json:"-,"`
	S12 
}

type S38 struct {
	Über *[]byte `json:"q r"`
	Ee map[int]struct{} `json:",omitempty"`
	B []S12 `xml:"z"`
	G NStr `json:",string"`
}

type S37 struct {
	XMLName2 S38 
	*S7 
	A Px `json:",string"`
}

type S39 struct {
	f float64 `xml:"z"`
}

type S40 struct {
	XMLName2 *[3]int64 `json:"q r"`
	S11 
	C map[Tx][1]any `json:"-,"`
}

type D42 map[string]NBool

type D43 []json.RawMessage

type S41 struct {
	Id [3]D42 `json:"y,omitempty"`
	A struct{} `json:"a"`
	Ee D43 
	G map[uint8]Js `json:"-,"`
}

type S45 struct {
	*S34 
	Über []*time.Time `xml:"z"`
	Id [3][2][]byte `json:"-,"`
	f error `json:",omitempty"`
	A Px `json:",string"`
}

type S44 struct {
	A S45 
	C int `xml:"z"`
	Über int8 `json:"-,"`
}

type S46 struct {
	f S19 `json:"-"`
	G Box[float32] `json:",string"`
	Ee any `json:"ee"`
	A []error `json:"a"`
	C int8 `json:",omitempty"`
}

type S47 struct {
	G NStr `json:"g"`
	f S16 `json:"q r"`
	B int64 `json:"q r"`
}

type S48 struct {
	Dd uint8 `json:",omitempty"`
}

type S49 struct {
	f NBool `json:"-"`
	Ee NFlt `json:"-"`
}

type S52 struct {
	f NBool `json:"a,omitempty"`
	B NBool `json:",omitempty"`
	C int64 `json:"c"`
	Über string `json:"-"`
}

type D51 [2]map[string]S52

type S50 struct {
	G NBool 
	Über D51 
}

type S54 struct {
	Dd S32 
	Über Px `json:",omitempty"`
	Ee *error `json:",string"`
	S49 
}

type D56 [2]int

type S55 struct {
	Dd Px `json:"-,"`
	G []D56 `json:"g"`
}

type S53 struct {
	Id *S54 `json:"-,"`
	Über []map[NStr]NFlt `json:"-"`
	B uint16 `json:"q r"`
	*S11 `json:"emb"`
	Dd S55 `json:"x,omitempty"`
}

type S57 struct {
	B S7 `json:",omitzero"`
	Id *map[Tx]json.RawMessage `json:"-"`
	Dd Box[*[]byte] 
}

type S58 struct {
	Dd float32 `json:",omitempty"`
}

type S59 struct {
	C map[NInt][]uint16 `json:"a,omitempty"`
}

type D61 map[string][3]Js

type S60 struct {
	A NStr `json:"-"`
	f map[int]D61 `xml:"z"`
	B int `json:",omitzero"`
}

type S63 struct {
	G Js `xml:"z"`
	Über []NInt `json:"-"`
	Dd Box[struct{}] `json:",omitempty"`
	Ee Box[error] `json:"-"`
}

type S62 struct {
	S53 
	B []map[int]float32 `json:",omitzero"`
	A uint8 
	C S63 
}

type S64 struct {
	G S18 `json:"-"`
}

type S65 struct {
	Dd *Box[float32] 
	Id S45 `json:"q r"`
	Ee *Box[[]byte] `json:",omitempty"`
}

type S66 struct {
	Dd *uint16 
	A Box[bool] `xml:"z"`
	C struct{} `json:"-,"`
}

type S67 struct {
	*S63 
	Dd struct{} `json:",string"`
	C []*json.RawMessage `json:"-,"`
	f S65 `json:"-,"`
}

type D69 [2]rune

type S68 struct {
	Über [1]D69 `json:"über"`
	*S40 
	Ee time.Duration 
}

type S71 struct {
	XMLName2 []NInt `json:",omitempty"`
	*S67 `json:"emb"`
	A time.Time `xml:"z"`
	C []json.RawMessage `json:"-,"`
}

type S72 struct {
	B Tx `json:"y,omitempty"`
}

type S73 struct {
	*S58 
}

type S70 struct {
	G S71 `json:"-,"`
	Dd rune `json:"-"`
	Id Box[S72] `json:",omitempty"`
	Ee S73 `json:"-"`
}

type S74 struct {
	f rune `xml:"z"`
}

type S76 struct {
	B time.Time 
	Ee float32 `xml:"z"`
	XMLName2 [0]any `json:",omitempty"`
	A rune `xml:"z"`
}

type S75 struct {
	B S76 `json:"q r"`
}

type S77 struct {
	B time.Duration `json:",string"`
}

type D79 []map[string]Tx

type S78 struct {
	XMLName2 D79 `json:"q r"`
	A *uint8 `json:",omitempty"`
	f error `json:"a,omitempty"`
	Dd map[Tx][3]NInt `json:",omitzero"`
}

type S80 struct {
	S76 
	f json.Number `json:"-"`
	G int64 `json:",omitempty"`
	C NBool `json:"a,omitempty"`
}

type S81 struct {
	XMLName2 int8 `json:"xmlname2"`
	*S28 
	A map[NInt][]NInt `json:"-,"`
}

type S82 struct {
	Id [1]map[string]struct{} `json:"-"`
	C *NFlt `json:",omitempty"`
	A S17 `json:",string"`
	Dd S46 `json:"-,"`
}

type S83 struct {
	Über *Box[any] `xml:"z"`
	XMLName2 struct{} `json:"x,omitempty"`
	G error `json:",omitzero"`
	B uint16 `json:",omitzero"`
}

type S85 struct {
	A float64 `json:"q r"`
}

type D86 [2]*rune

type S84 struct {
	Ee [1]Js `json:"-,"`
	Über map[string]bool `json:",omitzero"`
	G S85 `json:"x,omitempty"`
	A D86 `json:"q r"`
	XMLName2 NFlt `json:"-"`
}

type D88 map[string]NBool

type D89 []struct{}

type S87 struct {
	Id []D88 `json:"y,omitempty"`
	f map[int]D89 `json:"-"`
}

type D91 [2]any

type S90 struct {
	A []D91 `xml:"z"`
	XMLName2 Tx `json:"a,omitempty"`
}

type S92 struct {
	B []NStr `json:"-"`
	Über bool 
}

type S94 struct {
	Ee float64 `json:"-,"`
	f uint16 
}

type S93 struct {
	Dd uint16 `json:"q r"`
	B [1]*S94 
}

type S95 struct {
	f [0]rune `json:"f"`
}

type S97 struct {
	A any 
	Über Js 
}

type S96 struct {
	f NBool `xml:"z"`
	XMLName2 []S97 
	Ee Box[NStr] 
}

type S99 struct {
	C [3]bool `xml:"z"`
	Ee []rune `json:"y,omitempty"`
}

type S100 struct {
	A []byte 
	Ee map[Tx]NInt `json:",omitempty"`
}

type D101 [2]float64

type S98 struct {
	Über *int64 `json:",omitzero"`
	Ee S99 `json:"q r"`
	G S100 
	A Box[D101] `json:",omitempty"`
}

type S102 struct {
	XMLName2 Box[[]Tx] `json:"-"`
}

type S103 struct {
	f Js 
}

type S104 struct {
	Id [3]int8 `json:",omitempty"`
	f bool `xml:"z"`
}

type D106 map[string]rune

type S105 struct {
	G Px `json:",string"`
	Id D106 `json:",string"`
	A map[string]time.Time `json:",string"`
	f []time.Duration 
}

type S108 struct {
	f [2]NBool `json:",omitzero"`
	Über [0]NStr `xml:"z"`
}

type S107 struct {
	C S108 
	Dd float32 
	Über float32 
}

type D110 map[string]Box[uint8]

type S109 struct {
	G int8 `json:"x,omitempty"`
	XMLName2 D110 `json:",omitempty"`
	f [3]rune `json:"-"`
}

type S113 struct {
	XMLName2 *NBool `json:",omitzero"`
	S84 
	Id *int `xml:"z"`
	G []NInt `json:",string"`
}

type S112 struct {
	Id Box[[]Px] `json:"-"`
	A S113 
	*S80 `json:"emb"`
}

type S111 struct {
	Über S112 
	C Js 
	A *json.RawMessage `json:"q r"`
	Id Box[Js] 
}

type S114 struct {
	Id [][]int8 `json:"-"`
}

type D116 []time.Duration

type D117 [2]S82

type S115 struct {
	G S105 `json:"-,"`
	Über Box[D116] `xml:"z"`
	Ee D117 `json:",string"`
}

type D119 [][]Box[string]

type S118 struct {
	S109 
	f D119 
	G map[string][][0]json.RawMessage `json:",omitempty"`
}

type S120 struct {
	Ee []map[NInt]NInt `json:"-"`
	Dd NStr `json:"-"`
}

type D121 map[string]map[NStr][]byte

type S124 struct {
	A map[NInt]Tx `json:",omitempty"`
	B map[uint8]uint16 `json:",string"`
}

type D123 map[string]S124

type S122 struct {
	Id Box[time.Duration] `json:"x,omitempty"`
	A D123 
}

type S125 struct {
	A float32 `json:"-"`
}

type S127 struct {
	B **[]byte 
	Id rune `json:"q r"`
	A S72 
}

type S128 struct {
	A *uint16 `json:",omitempty"`
	*S87 
	C map[NStr]float32 `json:",omitzero"`
}

type S126 struct {
	B S127 `json:",omitempty"`
	G []S128 `json:"-"`
	S45 
}

type S129 struct {
	Ee bool 
	Dd time.Duration `json:",string"`
	XMLName2 map[int]map[NInt]time.Duration 
}

type S130 struct {
	XMLName2 [][]error `json:"x,omitempty"`
	G NFlt 
}

type S131 struct {
	A **[]any 
	*S92 
	C rune `json:",omitempty"`
	XMLName2 Js `json:"xmlname2"`
}

type S134 struct {
	Dd []rune `json:"y,omitempty"`
	G []struct{} `json:",string"`
	f uint8 `json:",omitzero"`
}

type D133 map[string]S134

type S132 struct {
	Über map[NStr][]time.Time 
	Dd D133 `json:"q r"`
	*S15 
	S16 
}

type S135 struct {
	G float64 `json:"q r"`
	S113 `json:"emb"`
}

type S136 struct {
	B uint16 `json:",omitempty"`
	Über int8 `json:"über"`
	*S77 
	Id map[Tx][]time.Time `json:"-,"`
}

type D139 map[string]*int64

type S138 struct {
	B D139 
	Id map[Tx][]any `json:"x,omitempty"`
}

type D140 []json.RawMessage

type S137 struct {
	Id S138 `json:"-,"`
	Dd NBool 
	B Px `json:"q r"`
	Ee map[uint8]D140 
}

type S141 struct {
	G S75 
	Ee *map[string]struct{} `json:"-"`
}

type S143 struct {
	*S45 `json:"emb"`
	C Js `json:"c"`
	Über []byte `json:",string"`
	Dd string `json:"-"`
}

type S142 struct {
	Dd [0][]uint16 `xml:"z"`
	f S143 
	A S92 
}

type S144 struct {
	Id Js `json:",omitempty"`
}

type S145 struct {
	Id []byte `json:"a,omitempty"`
	B Px `json:"-"`
	Über []float32 `json:"q r"`
	C NInt 
}

type S147 struct {
	Ee any 
	Id []map[string]float64 `xml:"z"`
}

type S146 struct {
	B S147 `json:"-,"`
}

type S148 struct {
	*S12 `json:"emb"`
	Id [][3][]NInt `json:"-"`
}

type S149 struct {
	G uint16 `json:"-,"`
	Über map[int]Js 
}

type S150 struct {
	C []*int64 `json:"c"`
	Dd int8 `json:"q r"`
	XMLName2 Box[S38] `json:"y,omitempty"`
}

type D152 map[string]NInt

type S151 struct {
	Dd json.Number `json:"a,omitempty"`
	C []*error 
	B D152 `json:"b"`
	Ee int64 `json:"-"`
}

type S153 struct {
	G []byte `json:"g"`
}

type S154 struct {
	A [][2]json.RawMessage `json:"x,omitempty"`
	Über []NFlt `json:",omitzero"`
}

type D156 map[string]map[Tx]rune

type S155 struct {
	G NStr `json:",omitzero"`
	A D156 
}

type D159 map[string]uint16

type D158 map[string][1]D159

type D160 map[string]NFlt

type S157 struct {
	C D158 `json:",omitempty"`
	A D160 `json:",string"`
}

type S161 struct {
	*S93 `json:"emb"`
	XMLName2 Box[Box[error]] `json:"-,"`
	Id []map[string]string `json:",string"`
}

type S162 struct {
	XMLName2 rune `json:",omitzero"`
	Über map[NStr]S151 `json:"-,"`
	Id []*[]any `json:"-"`
	f [1]S3 `xml:"z"`
	Dd NBool `json:",string"`
}

type S163 struct {
	*S148 
	Ee any `json:"-"`
}

type D165 []uint16

type S167 struct {
	*S66 `json:"emb"`
	Id int `json:"-,"`
}

type S166 struct {
	G S167 `json:"-,"`
}

type S164 struct {
	A *D165 
	Ee S166 
}

type D169 []map[string][]string

type S168 struct {
	G rune `json:"g"`
	Über D169 `json:",omitzero"`
	XMLName2 *Tx `json:"y,omitempty"`
}

type S170 struct {
	S55 
	Ee error `json:"q r"`
}

type D173 [2]uint16

type D172 [2]D173

type S171 struct {
	Ee S145 
	S166 
	f D172 `json:",omitempty"`
	B map[NInt][][]byte `json:",string"`
}

type S174 struct {
	Dd float64 `json:",omitempty"`
}

type S175 struct {
	XMLName2 []Box[S1] `json:",omitempty"`
	f S135 `json:"q r"`
	G Px `json:"-,"`
}

type S176 struct {
	G NStr 
}

type S178 struct {
	S170 
}

type D177 []S178

type S181 struct {
	XMLName2 NFlt `json:",omitzero"`
	C string `json:"x,omitempty"`
	Dd time.Time `json:"a,omitempty"`
}

type D180 map[string][3]S181

type S179 struct {
	Über D180 `json:"-,"`
}

type S182 struct {
	Ee time.Time `json:"q r"`
}

type S184 struct {
	S47 `json:"emb"`
	Ee map[string]Px 
	S100 
	S46 
}

type S183 struct {
	Ee []map[string]float64 `xml:"z"`
	C S184 `json:"-"`
}

type S185 struct {
	*S127 `json:"emb"`
	A *NBool 
}

type S186 struct {
	C any `json:"-,"`
}

type S187 struct {
	Dd Box[[][]byte] `json:",omitempty"`
	G int8 `xml:"z"`
	A NInt `json:"x,omitempty"`
}

type D188 [2]S112

type D190 []float32

type D189 map[string][3]D190

type S192 struct {
	B rune `json:",omitzero"`
	Ee Box[int8] `json:"q r"`
	Id NInt `json:"y,omitempty"`
	f *float64 `json:"-"`
}

type S191 struct {
	XMLName2 NInt `json:"a,omitempty"`
	Über []Px `json:"über"`
	f map[int]S192 `json:"-,"`
	C []map[NStr]struct{} `json:",omitempty"`
	A json.Number `json:"x,omitempty"`
}

type S194 struct {
	Über map[string]string `json:"q r"`
	B map[Tx]int 
}

type D195 map[string]time.Duration

type D196 []time.Time

type S193 struct {
	Id map[string]S194 `json:"a,omitempty"`
	G S178 `json:",omitempty"`
	f map[string][]D195 
	Dd D196 `json:",omitempty"`
}

type D198 map[string][3]float64

type S199 struct {
	f float32 `json:"-"`
	Über int8 `json:"a,omitempty"`
}

type S197 struct {
	Id map[uint8]float32 `json:",omitempty"`
	B map[uint8][1]json.RawMessage `json:"-,"`
	Ee map[uint8]any `json:",string"`
	C Box[D198] `json:",string"`
	A S199 `json:",omitempty"`
}

type S201 struct {
	C int8 `json:",omitempty"`
	*S166 
	*S39 
	G time.Time `json:",omitempty"`
}

type S200 struct {
	C map[string]uint16 `json:"c"`
	Dd [][]json.RawMessage `json:"x,omitempty"`
	Id map[string]S201 `json:",omitempty"`
}

type S202 struct {
	XMLName2 json.RawMessage 
}

type D205 [2]map[uint8]Tx

type D204 [2]D205

type S203 struct {
	A D204 `xml:"z"`
	S47 `json:"emb"`
}

type D208 map[string]uint16

type S207 struct {
	Über []float32 `json:"q r"`
	C D208 `json:"x,omitempty"`
}

type S206 struct {
	C *S162 `json:",string"`
	Über S207 `json:"-,"`
	Ee Box[error] `xml:"z"`
}

type D210 map[string]Box[string]

type S209 struct {
	Dd D210 `json:",omitempty"`
	S7 
}

type S211 struct {
	C Js `json:"c"`
}

type S212 struct {
	Über json.RawMessage `xml:"z"`
	A map[uint8]float64 `json:"-,"`
}

type S213 struct {
	Id []Px `xml:"z"`
	G *int64 `xml:"z"`
}

type S214 struct {
	A map[uint8][]int `json:",omitempty"`
}

type D215 [][3]string

type D217 []*struct{}

type S216 struct {
	f any `json:"q r"`
	Über Box[D217] `json:"über"`
}

type D219 [2][3]Px

type S218 struct {
	f D219 
	*S153 
}

type S221 struct {
	Über rune `json:",omitzero"`
	B time.Duration `json:"q r"`
	Ee uint8 `json:",omitempty"`
	G float32 `json:"-"`
}

type S220 struct {
	C Box[S221] `json:"c"`
	*S211 `json:"emb"`
	f Px 
}

type D223 []S194

type S224 struct {
	Id int8 
	G json.Number `json:"q r"`
	Ee string `json:",string"`
	XMLName2 uint16 
}

type S222 struct {
	Dd D223 `json:"-,"`
	f []map[string]S224 `json:"q r"`
	XMLName2 *S55 `json:"q r"`
}

type S225 struct {
	Ee Box[S104] 
}

type S226 struct {
	Ee map[string]NFlt 
}

type S227 struct {
	f rune 
	XMLName2 Tx `json:"q r"`
}

type D229 map[string]map[NInt]rune

type S228 struct {
	Über *S94 `json:"-,"`
	*S47 `json:"emb"`
	A D229 
	G [2]S220 `json:"-,"`
}

type D231 [2]*Tx

type S230 struct {
	A Box[D231] 
	B NInt `json:",string"`
}

type S232 struct {
	C [][][]int `xml:"z"`
	XMLName2 S95 `json:"a,omitempty"`
	*S162 
	Ee Box[[]error] 
}

type S233 struct {
	*S167 `json:"emb"`
}

type D235 map[string]bool

type S234 struct {
	XMLName2 D235 `json:"y,omitempty"`
	f [0][]uint16 `json:"-,"`
}

type S236 struct {
	B map[string]bool `json:"y,omitempty"`
	f S93 `json:",omitzero"`
	Dd S63 
	C error `json:",string"`
}

type D238 map[string]Box[[]NFlt]

type S237 struct {
	S145 
	B D238 `json:",string"`
}

type D239 []map[NStr]rune

type D242 []Js

type S243 struct {
	A NBool 
	Über json.Number `json:"-"`
}

type S241 struct {
	Ee D242 
	Dd S243 `json:"-,"`
}

type S240 struct {
	B S241 `json:"-"`
	*S136 
}

type S244 struct {
	A *float32 `json:"-"`
	Über S176 `xml:"z"`
	C []S120 `json:"-,"`
}

type D246 [2]Box[NInt]

type S245 struct {
	Ee map[uint8]D246 `json:",string"`
}

type S248 struct {
	f []Px `json:"q r"`
}

type S247 struct {
	Über S248 `json:"-"`
}

type S249 struct {
	Id S72 `json:",string"`
	Über string `json:"q r"`
}

type S251 struct {
	Dd [3]NBool `json:"y,omitempty"`
}

type S250 struct {
	Ee S251 `xml:"z"`
}

type S252 struct {
	Über NFlt `json:",omitempty"`
	Dd *S96 `json:",omitzero"`
}

type D254 [2]Box[Px]

type S253 struct {
	XMLName2 *int64 `json:",omitzero"`
	Ee []*struct{} 
	Dd bool `json:",omitempty"`
	C D254 `json:",string"`
	f json.RawMessage `json:",omitempty"`
}

type S255 struct {
	Über [1]Px `json:",string"`
}

type S256 struct {
	Über uint16 `json:"q r"`
	Dd bool `json:",omitzero"`
}

type D258 []time.Time

type S257 struct {
	A NFlt 
	f uint8 `json:"x,omitempty"`
	Über D258 `xml:"z"`
}

type S259 struct {
	Dd Tx 
	G *map[Tx]S126 `json:"q r"`
	Ee string `json:"ee"`
}

type S260 struct {
	S214 
	B bool `json:"-,"`
}

type S262 struct {
	G int64 `xml:"z"`
	XMLName2 Js `json:"y,omitempty"`
}

type D263 map[string]float32

type S261 struct {
	Id S262 `json:"y,omitempty"`
	Dd D263 `json:",omitzero"`
	B []float32 `json:"y,omitempty"`
}

type S264 struct {
	G map[Tx]int `json:",omitempty"`
	Ee Box[Px] `json:",omitempty"`
	*S54 
	Über [][]byte `json:"q r"`
}

type S267 struct {
	B S100 `json:",omitzero"`
	S202 `json:"emb"`
	Dd S155 `json:"-"`
}

type D266 []S267

type D265 []D266

type S269 struct {
	C [0]NInt `json:"q r"`
}

type S268 struct {
	S50 
	Über map[NInt]Box[uint8] 
	B S135 `json:",string"`
	Ee S269 `json:"-,"`
}

type D271 []rune

type S270 struct {
	Über D271 `json:"-,"`
	*S58 `json:"emb"`
}

type S273 struct {
	Id map[uint8]struct{} `json:"-"`
	Dd map[uint8]time.Duration `json:",string"`
	f float64 `json:"-"`
}

type S272 struct {
	Über S273 `json:",string"`
	*S149 
	Dd uint8 `json:"x,omitempty"`
}

type S274 struct {
	C S243 `json:"q r"`
	Ee struct{} `json:"y,omitempty"`
}

type S275 struct {
	Ee struct{} `json:"-"`
}

type S276 struct {
	B Box[Box[json.RawMessage]] `json:"a,omitempty"`
	XMLName2 uint16 
	C Box[*[]float32] `json:"-,"`
	G [2]map[uint8][0]float64 `json:"y,omitempty"`
}

type S278 struct {
	Dd Box[struct{}] `json:",string"`
	G Tx `json:"q r"`
	Id json.RawMessage `json:",string"`
}

type S279 struct {
	Id time.Time `json:"q r"`
}

type S277 struct {
	C S278 `json:"q r"`
	G bool `xml:"z"`
	B S279 `json:"q r"`
	Dd map[int]*json.Number 
}

type S280 struct {
	Ee *json.Number `json:",omitzero"`
	*S19 `json:"emb"`
	B Px 
	Über []S135 `json:"über"`
}

type S282 struct {
	C Js `json:",omitzero"`
	G Js `json:"q r"`
	Über time.Time `xml:"z"`
}

type S284 struct {
	A time.Duration `json:"a"`
	Über error `json:"q r"`
	G json.RawMessage `json:",string"`
	Ee NInt 
}

type D283 []S284

type S281 struct {
	A []S282 `json:"a,omitempty"`
	Dd D283 `json:",string"`
	*S1 
}

type S285 struct {
	XMLName2 map[NStr][]int `json:"q r"`
}

type S286 struct {
	Id []json.RawMessage `json:",omitempty"`
	Dd []*time.Time `json:"-"`
	G NFlt `json:",string"`
	B int `json:",string"`
}

type S287 struct {
	XMLName2 float64 
}

type S288 struct {
	C int `json:",string"`
	S167 
	XMLName2 time.Time `json:"y,omitempty"`
	S241 
}

type S289 struct {
	S257 
	Ee []*int8 `json:"ee"`
}

type S290 struct {
	Id json.Number `json:"x,omitempty"`
	*S55 
}

type D291 map[string]*map[int]*uint16

type S292 struct {
	Id *int `xml:"z"`
	f []byte `json:"-"`
}

type D293 [][]time.Duration

type S294 struct {
	G NFlt `json:"g"`
	f []string `json:",omitempty"`
}

type S296 struct {
	*S267 
	S127 
	Id [1]rune 
	Über [3]error `json:",omitzero"`
	S25 
}

type S295 struct {
	G map[string][1]uint16 `json:"g"`
	XMLName2 time.Duration `json:"a,omitempty"`
	f S296 
	C bool `json:",omitzero"`
}

type S297 struct {
	G []Tx `json:",omitzero"`
	B [][]Tx `xml:"z"`
	*S162 
	f []S253 `json:"q r"`
}

type D299 map[string]uint8

type S298 struct {
	Dd uint16 `json:"dd"`
	A uint16 `json:",omitzero"`
	B Box[*D299] `xml:"z"`
	*S72 `json:"emb"`
	G NBool 
}

type S300 struct {
	Id int64 `json:"id"`
}

type D302 [2]map[uint8]uint16

type S301 struct {
	A D302 `json:",omitempty"`
	f *[]byte `json:"a,omitempty"`
	B map[int]map[Tx]*json.Number 
	G Box[uint16] `json:",omitzero"`
	Über int `json:",omitempty"`
}

type S303 struct {
	G []map[string]error `json:",omitzero"`
	*S54 
	S97 
}

type S304 struct {
	Über [3]json.RawMessage `json:"q r"`
}

func c0() {
	var v S1 = S1{A: S2{A: true, Ee: S3{Über: [3]string{"", "<é&\n>", "a"}, XMLName2: 0, Dd: D4{false}}}, Id: Js{}, Ee: Box[map[NInt]*bool]{V: map[NInt]*bool{3: ptr[bool](false), 12: nil}, N: 1}}
	check(0, v)
}

func c1() {
	var v S5 = S5{XMLName2: S3{XMLName2: 0}, f: [][]float32{[]float32{}}}
	check(1, v)
}

func c2() {
	var v D6 = nil
	check(2, v)
}

func c3() {
	var v S7 = S7{Über: "0"}
	check(3, v)
}

func c4() {
	var v D8 = D8{"b": nil, "é": nil, "a": []byte("hi")}
	check(4, v)
}

func c5() {
	var v S9 = S9{A: D10{}, XMLName2: 0}
	check(5, v)
}

func c6() {
	var v S11 = S11{C: Box[[]json.RawMessage]{V: []json.RawMessage{json.RawMessage(`{"r":[1,2]}`), json.RawMessage(`{"r":[1,2]}`)}, N: 0}, XMLName2: 5, Ee: 7}
	check(6, v)
}

func c7() {
	var v string = "\xff"
	check(7, v)
}

func c8() {
	var v S12 = S12{Dd: S9{A: D10{[]*time.Time{ptr[time.Time](time.Time{}), ptr[time.Time](time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC))}}, XMLName2: 0}, Id: time.Time{}, B: [0]D13{}, XMLName2: "<é&\n>"}
	check(8, v)
}

func c9() {
	var v S12 = S12{Dd: S9{A: D10{nil}, XMLName2: 7}, S7: ptr[S7](S7{}), Id: time.Time{}, B: [0]D13{}, XMLName2: "\xff"}
	check(9, v)
}

func c10() {
	var v S15 = S15{Id: map[string]NFlt{"a": 0}, G: map[NStr]map[NStr]NFlt{"m": map[NStr]NFlt{"n": 2.5, "m": 0}, "n": map[NStr]NFlt{"m": 2.5, "n": 0}}, A: S16{S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: nil, N: 2}, XMLName2: 0}), f: 0}, S2: ptr[S2](S2{A: true, Ee: S3{Über: [3]string{"<é&\n>", "", "\xff"}, XMLName2: 0}})}
	check(10, v)
}

func c11() {
	var v S17 = S17{f: nil, S15: ptr[S15](S15{Id: map[string]NFlt{"a": 0}, G: map[NStr]map[NStr]NFlt{"m": nil, "n": map[NStr]NFlt{"m": 2.5}}, A: S16{S11: ptr[S11](S11{XMLName2: 5, Ee: 0}), f: 0.1}, S2: ptr[S2](S2{A: false, Ee: S3{Über: [3]string{"\xff"}, XMLName2: -3, Dd: D4{}}})}), S16: nil}
	check(11, v)
}

func c12() {
	var v S18 = S18{G: struct{}{}, C: 0}
	check(12, v)
}

func c13() {
	var v rune = 'x'
	check(13, v)
}

func c14() {
	var v []S9 = []S9{S9{A: D10{nil}, XMLName2: 7}, S9{A: D10{[]*time.Time{nil, ptr[time.Time](time.Time{})}}, XMLName2: 7}, S9{A: D10{}, XMLName2: 0}}
	check(14, v)
}

func c15() {
	var v map[string]any = map[string]any{}
	check(15, v)
}

func c16() {
	var v S16 = S16{S11: nil, f: 0.1}
	check(16, v)
}

func c17() {
	var v S19 = S19{S5: S5{XMLName2: S3{Über: [3]string{"\xff"}, XMLName2: 0, Dd: nil}, f: [][]float32{[]float32{0, 0}, []float32{0.1}, nil}}, C: [3]S16{S16{S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: nil, N: 3}, XMLName2: 0, Ee: 0}), f: 0.1}, S16{S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: nil, N: 2}, XMLName2: 0, Ee: 7}), f: 0}, S16{f: 0}}}
	check(17, v)
}

func c18() {
	var v S20 = S20{S1: S1{A: S2{A: true, Ee: S3{Über: [3]string{"<é&\n>", "a"}, XMLName2: -3, Dd: D4{true}}}, Id: Js{}, Ee: Box[map[NInt]*bool]{V: map[NInt]*bool{12: nil, 3: ptr[bool](true)}, N: 2}}, G: [0]NFlt{}, Dd: nil}
	check(18, v)
}

func c19() {
	var v S23 = S23{Über: Box[S24]{V: S24{Über: 7, Ee: []byte("hi"), Dd: false}, N: 1}}
	check(19, v)
}

func c20() {
	var v S25 = S25{XMLName2: true, S26: S26{A: map[int]Px{-1: Px{4}, 9: Px{4}}, G: nil, C: nil}, B: Js{}}
	check(20, v)
}

func c21() {
	var v *json.RawMessage = nil
	check(21, v)
}

func c22() {
	var v S17 = S17{S16: ptr[S16](S16{S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: []json.RawMessage{}, N: 2}, XMLName2: 0}), f: 0.1})}
	check(22, v)
}

func c23() {
	var v map[uint8]D27 = map[uint8]D27{200: D27{"b": S23{Über: Box[S24]{V: S24{Über: 0, Ee: nil}, N: 3}}, "é": S23{Über: Box[S24]{V: S24{Über: 0, Ee: nil, Dd: true}, N: 2}}, "a": S23{Über: Box[S24]{V: S24{Über: 7, Ee: nil}, N: 1}}}}
	check(23, v)
}

func c24() {
	var v S28 = S28{Dd: 4}
	check(24, v)
}

func c25() {
	var v S29 = S29{C: [3][][]byte{[][]byte{[]byte{}}, [][]byte{nil, []byte("hi"), nil}, [][]byte{[]byte("hi"), []byte("hi")}}, Id: S18{G: struct{}{}}, f: map[int]S30{-1: S30{Über: "i", B: 65535, Dd: ptr[float32](0)}, 9: S30{Über: 1, B: 65535, Dd: ptr[float32](0.1)}}}
	check(25, v)
}

func c26() {
	var v S32 = S32{Ee: []NStr{"ns"}}
	check(26, v)
}

func c27() {
	var v S33 = S33{G: S34{f: json.RawMessage(`{"r":[1,2]}`), Id: 2.5}}
	check(27, v)
}

func c28() {
	var v S35 = S35{A: D36{"b": 0, "a": 0}, S12: S12{Dd: S9{A: D10{}}, Id: time.Time{}, B: [0]D13{}}}
	check(28, v)
}

func c29() {
	var v S37 = S37{XMLName2: S38{Über: nil, Ee: nil, B: []S12{S12{Dd: S9{A: D10{[]*time.Time{}}}, S7: ptr[S7](S7{Über: "12.50"}), Id: time.Time{}, B: [0]D13{}, XMLName2: "a"}, S12{Dd: S9{A: D10{nil}, XMLName2: 0}, B: [0]D13{}, XMLName2: "<é&\n>"}}, G: ""}, S7: nil, A: Px{}}
	check(29, v)
}

func c30() {
	var v S39 = S39{f: 0}
	check(30, v)
}

func c31() {
	var v *NInt = ptr[NInt](0)
	check(31, v)
}

func c32() {
	var v S40 = S40{XMLName2: ptr[[3]int64]([3]int64{}), S11: S11{C: Box[[]json.RawMessage]{V: nil, N: 0}, XMLName2: 0, Ee: 0}, C: map[Tx][1]any{}}
	check(32, v)
}

func c33() {
	var v int64 = 1<<53
	check(33, v)
}

func c34() {
	var v S41 = S41{Id: [3]D42{D42{"a": false, "é": true}, D42{"é": true}, D42{}}, A: struct{}{}, Ee: D43{json.RawMessage(`{"r":[1,2]}`), nil}, G: map[uint8]Js{1: Js{}}}
	check(34, v)
}

func c35() {
	var v S44 = S44{C: 5}
	check(35, v)
}

func c36() {
	var v S46 = S46{f: S19{C: [3]S16{S16{S11: nil, f: 0.1}, S16{S11: nil, f: 0.1}}}, G: Box[float32]{V: 0.1, N: 3}, Ee: map[string]any{"k": 1.5, "a": nil}, A: []error{nil}}
	check(36, v)
}

func c37() {
	var v S47 = S47{G: "", f: S16{S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: nil, N: 3}, XMLName2: -3}), f: 0}, B: 1<<53}
	check(37, v)
}

func c38() {
	var v S48 = S48{}
	check(38, v)
}

func c39() {
	var v Px = Px{}
	check(39, v)
}

func c40() {
	var v S49 = S49{f: false}
	check(40, v)
}

func c41() {
	var v []map[string]Px = []map[string]Px{map[string]Px{"é": Px{}}, map[string]Px{"a": Px{}, "é": Px{}}, map[string]Px{}}
	check(41, v)
}

func c42() {
	var v *map[NStr]NBool = ptr[map[NStr]NBool](map[NStr]NBool{"n": false, "m": false})
	check(42, v)
}

func c43() {
	var v uint8 = 7
	check(43, v)
}

func c44() {
	var v S50 = S50{G: true, Über: D51{map[string]S52{"a": S52{f: false, B: false, C: 1<<53, Über: "<é&\n>"}, "b": S52{f: true, B: true, C: 1<<53, Über: "a"}, "é": S52{f: false, C: 1<<53, Über: "\xff"}}}}
	check(44, v)
}

func c45() {
	var v S53 = S53{Id: ptr[S54](S54{Ee: ptr[error](nil), S49: S49{f: false, Ee: 2.5}}), Über: []map[NStr]NFlt{map[NStr]NFlt{"n": 2.5, "m": 0}, map[NStr]NFlt{"m": 2.5}}}
	check(45, v)
}

func c46() {
	var v S57 = S57{B: S7{Über: "0"}, Id: ptr[map[Tx]json.RawMessage](map[Tx]json.RawMessage{Tx{1}: nil, Tx{2}: json.RawMessage(`{"r":[1,2]}`)}), Dd: Box[*[]byte]{V: ptr[[]byte](nil), N: 0}}
	check(46, v)
}

func c47() {
	var v NFlt = 0
	check(47, v)
}

func c48() {
	var v S58 = S58{Dd: 0}
	check(48, v)
}

func c49() {
	var v json.Number = "12.50"
	check(49, v)
}

func c50() {
	var v S59 = S59{C: map[NInt][]uint16{3: []uint16{65535, 0, 65535}}}
	check(50, v)
}

func c51() {
	var v S60 = S60{f: map[int]D61{10: D61{"é": [3]Js{Js{}, Js{9}, Js{}}, "a": [3]Js{Js{9}, Js{}, Js{}}}, -1: D61{"a": [3]Js{Js{}, Js{9}}}}, B: -3}
	check(51, v)
}

func c52() {
	var v S62 = S62{S53: S53{Id: ptr[S54](S54{Dd: S32{}, Ee: ptr[error](nil), S49: S49{f: false, Ee: 0}}), B: 0, S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: nil, N: 3}, XMLName2: 0, Ee: 7}), Dd: S55{Dd: Px{4}, G: nil}}, B: []map[int]float32{map[int]float32{-1: 0, 9: 0}, map[int]float32{9: 0.1, -1: 0, 10: 0.1}}, A: 7, C: S63{G: Js{9}, Über: []NInt{0, 4}, Ee: Box[error]{V: nil, N: 1}}}
	check(52, v)
}

func c53() {
	var v S64 = S64{G: S18{G: struct{}{}}}
	check(53, v)
}

func c54() {
	var v S65 = S65{Dd: nil, Id: S45{S34: ptr[S34](S34{f: json.RawMessage(`{"r":[1,2]}`)}), Über: []*time.Time{ptr[time.Time](time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)), ptr[time.Time](time.Time{}), nil}, Id: [3][2][]byte{}, f: nil, A: Px{}}, Ee: ptr[Box[[]byte]](Box[[]byte]{V: nil, N: 3})}
	check(54, v)
}

func c55() {
	var v Box[map[string]Px] = Box[map[string]Px]{V: map[string]Px{"é": Px{4}, "b": Px{4}, "a": Px{4}}, N: 2}
	check(55, v)
}

func c56() {
	var v S66 = S66{Dd: ptr[uint16](0), C: struct{}{}}
	check(56, v)
}

func c57() {
	var v S67 = S67{S63: ptr[S63](S63{G: Js{}, Über: []NInt{4, 0}, Ee: Box[error]{V: nil, N: 0}}), Dd: struct{}{}, C: []*json.RawMessage{nil}, f: S65{Dd: ptr[Box[float32]](Box[float32]{V: 0.1, N: 2}), Id: S45{S34: ptr[S34](S34{f: nil, Id: 2.5}), Id: [3][2][]byte{[2][]byte{[]byte{}, []byte("hi")}, [2][]byte{nil, []byte{}}, [2][]byte{nil}}, f: nil, A: Px{}}, Ee: nil}}
	check(57, v)
}

func c58() {
	var v S68 = S68{Über: [1]D69{D69{}}, Ee: 1500}
	check(58, v)
}

func c59() {
	var v S70 = S70{G: S71{S67: ptr[S67](S67{S63: ptr[S63](S63{G: Js{9}, Über: nil}), C: []*json.RawMessage{nil}}), A: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), C: []json.RawMessage{nil}}, Dd: 'x', Ee: S73{}}
	check(59, v)
}

func c60() {
	var v *uint8 = nil
	check(60, v)
}

func c61() {
	var v S19 = S19{S5: S5{XMLName2: S3{Über: [3]string{"", "a", "\xff"}, XMLName2: 5, Dd: D4{true, true, false}}}, C: [3]S16{}}
	check(61, v)
}

func c62() {
	var v S74 = S74{f: 'x'}
	check(62, v)
}

func c63() {
	var v S75 = S75{B: S76{B: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), Ee: 0, XMLName2: [0]any{}, A: 'x'}}
	check(63, v)
}

func c64() {
	var v S77 = S77{B: 0}
	check(64, v)
}

func c65() {
	var v Box[float32] = Box[float32]{V: 0.1, N: 3}
	check(65, v)
}

func c66() {
	var v []S37 = []S37{S37{A: Px{4}}, S37{XMLName2: S38{Über: nil, Ee: nil, B: []S12{}}, S7: ptr[S7](S7{Über: "0"})}}
	check(66, v)
}

func c67() {
	var v S78 = S78{XMLName2: D79{map[string]Tx{"b": Tx{}, "é": Tx{3}}, map[string]Tx{}, map[string]Tx{"b": Tx{}, "é": Tx{}, "a": Tx{}}}, f: nil, Dd: map[Tx][3]NInt{Tx{2}: [3]NInt{0, 0}}}
	check(67, v)
}

func c68() {
	var v S80 = S80{S76: S76{B: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), Ee: 0, A: 0}, G: 0}
	check(68, v)
}

func c69() {
	var v S81 = S81{XMLName2: 0, S28: nil, A: map[NInt][]NInt{3: []NInt{0, 0}}}
	check(69, v)
}

func c70() {
	var v []any = []any{true, []any{1, "x", nil}}
	check(70, v)
}

func c71() {
	var v S82 = S82{Id: [1]map[string]struct{}{}, C: ptr[NFlt](2.5), A: S17{f: []byte("hi"), S16: ptr[S16](S16{S11: ptr[S11](S11{C: Box[[]json.RawMessage]{V: []json.RawMessage{}, N: 2}, XMLName2: -3, Ee: 0})})}, Dd: S46{f: S19{C: [3]S16{S16{S11: nil, f: 0.1}, S16{S11: nil, f: 0.1}, S16{}}}, G: Box[float32]{V: 0, N: 0}, A: []error{nil, nil, nil}, C: 0}}
	check(71, v)
}

func c72() {
	var v S83 = S83{Über: ptr[Box[any]](Box[any]{V: "i", N: 1}), G: nil, B: 0}
	check(72, v)
}

func c73() {
	var v S84 = S84{Ee: [1]Js{}, Über: map[string]bool{"é": false, "a": false, "b": false}, XMLName2: 2.5}
	check(73, v)
}

func c74() {
	var v S87 = S87{Id: nil}
	check(74, v)
}

func c75() {
	var v S90 = S90{A: []D91{D91{"i", map[string]any{"k": 1.5, "a": nil}}}}
	check(75, v)
}

func c76() {
	var v S92 = S92{B: []NStr{"ns"}, Über: false}
	check(76, v)
}

func c77() {
	var v S93 = S93{Dd: 0}
	check(77, v)
}

func c78() {
	var v S95 = S95{}
	check(78, v)
}

func c79() {
	var v S96 = S96{f: true, XMLName2: []S97{}, Ee: Box[NStr]{V: "", N: 1}}
	check(79, v)
}

func c80() {
	var v S98 = S98{Über: nil, G: S100{A: []byte("hi"), Ee: map[Tx]NInt{Tx{2}: 0}}, A: Box[D101]{V: D101{}, N: 0}}
	check(80, v)
}

func c81() {
	var v S102 = S102{XMLName2: Box[[]Tx]{V: []Tx{Tx{3}}, N: 1}}
	check(81, v)
}

func c82() {
	var v S103 = S103{f: Js{9}}
	check(82, v)
}

func c83() {
	var v string = ""
	check(83, v)
}

func c84() {
	var v S104 = S104{f: false}
	check(84, v)
}

func c85() {
	var v S105 = S105{G: Px{4}, Id: D106{"b": 0}, A: map[string]time.Time{"b": time.Time{}, "é": time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}, f: []time.Duration{0, 0}}
	check(85, v)
}

func c86() {
	var v S107 = S107{C: S108{}, Dd: 0, Über: 0.1}
	check(86, v)
}

func c87() {
	var v S109 = S109{G: -8, XMLName2: D110{"é": Box[uint8]{V: 0, N: 0}}, f: [3]rune{}}
	check(87, v)
}

func c88() {
	var v S111 = S111{Über: S112{Id: Box[[]Px]{V: []Px{Px{4}, Px{}}, N: 1}, A: S113{XMLName2: ptr[NBool](true), S84: S84{Ee: [1]Js{}, Über: nil, A: D86{nil, nil}, XMLName2: 2.5}, Id: nil, G: []NInt{0, 0, 4}}, S80: ptr[S80](S80{S76: S76{B: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC), Ee: 0.1, XMLName2: [0]any{}, A: 'x'}, G: 0, C: false})}, A: nil, Id: Box[Js]{V: Js{}, N: 2}}
	check(88, v)
}

func c89() {
	var v S114 = S114{}
	check(89, v)
}

func c90() {
	var v S115 = S115{G: S105{G: Px{}, Id: D106{"a": 0, "é": 'x'}, f: []time.Duration{0, 0}}, Über: Box[D116]{V: D116{1500, 0, 1500}, N: 0}}
	check(90, v)
}

func c91() {
	var v S118 = S118{S109: S109{XMLName2: nil, f: [3]rune{0, 'x', 'x'}}, f: D119{[]Box[string]{Box[string]{V: "a", N: 2}, Box[string]{V: "a", N: 3}, Box[string]{V: "\xff", N: 3}}}}
	check(91, v)
}

func c92() {
	var v S120 = S120{Ee: []map[NInt]NInt{}}
	check(92, v)
}

func c93() {
	var v D121 = D121{"b": map[NStr][]byte{"n": []byte("hi")}, "a": map[NStr][]byte{"n": []byte{}, "m": []byte("hi")}, "é": map[NStr][]byte{}}
	check(93, v)
}

func c94() {
	var v S122 = S122{Id: Box[time.Duration]{V: 1500, N: 0}, A: nil}
	check(94, v)
}

func c95() {
	var v S125 = S125{}
	check(95, v)
}

func c96() {
	var v S126 = S126{B: S127{B: ptr[*[]byte](ptr[[]byte]([]byte("hi"))), Id: 'x', A: S72{B: Tx{}}}, G: nil}
	check(96, v)
}

func c97() {
	var v S129 = S129{Dd: 1500, XMLName2: map[int]map[NInt]time.Duration{9: map[NInt]time.Duration{12: 1500}}}
	check(97, v)
}

func c98() {
	var v S130 = S130{XMLName2: nil, G: 0}
	check(98, v)
}

func c99() {
	var v S131 = S131{A: ptr[*[]any](ptr[[]any]([]any{true})), C: 0, XMLName2: Js{}}
	check(99, v)
}

func c100() {
	var v S132 = S132{Über: map[NStr][]time.Time{"n": []time.Time{time.Time{}, time.Time{}, time.Time{}}}, S15: ptr[S15](S15{Id: nil, A: S16{S11: ptr[S11](S11{XMLName2: -3, Ee: 0}), f: 0.1}, S2: ptr[S2](S2{Ee: S3{Über: [3]string{""}, XMLName2: 0, Dd: D4{}}})}), S16: S16{S11: nil, f: 0}}
	check(100, v)
}

func c101() {
	var v S114 = S114{Id: [][]int8{nil, []int8{-8, 0}, []int8{-8}}}
	check(101, v)
}

func c102() {
	var v S135 = S135{G: 1.5, S113: S113{XMLName2: ptr[NBool](true), S84: S84{Ee: [1]Js{Js{9}}, G: S85{A: 1e-7}, A: D86{ptr[rune]('x')}, XMLName2: 2.5}, Id: ptr[int](-3), G: []NInt{0}}}
	check(102, v)
}

func c103() {
	var v **Box[NBool] = ptr[*Box[NBool]](ptr[Box[NBool]](Box[NBool]{V: false, N: 3}))
	check(103, v)
}

func c104() {
	var v S136 = S136{B: 0, S77: ptr[S77](S77{B: 1500}), Id: map[Tx][]time.Time{}}
	check(104, v)
}

func c105() {
	var v S137 = S137{Id: S138{B: D139{"b": nil, "a": ptr[int64](1<<53)}}, Ee: map[uint8]D140{1: D140{nil, json.RawMessage(`{"r":[1,2]}`), nil}}}
	check(105, v)
}

func c106() {
	var v S141 = S141{G: S75{B: S76{B: time.Time{}, Ee: 0.1, XMLName2: [0]any{}, A: 0}}}
	check(106, v)
}

func c107() {
	var v Px = Px{}
	check(107, v)
}

func c108() {
	var v S142 = S142{Dd: [0][]uint16{}, f: S143{S45: ptr[S45](S45{S34: ptr[S34](S34{f: json.RawMessage(`{"r":[1,2]}`)}), f: nil}), C: Js{}, Dd: ""}, A: S92{B: []NStr{"", "", ""}, Über: false}}
	check(108, v)
}

func c109() {
	var v S144 = S144{Id: Js{}}
	check(109, v)
}

func c110() {
	var v S145 = S145{B: Px{}, Über: []float32{0.1, 0, 0}, C: 4}
	check(110, v)
}

func c111() {
	var v S146 = S146{B: S147{Ee: map[string]any{"k": 1.5, "a": nil}}}
	check(111, v)
}

func c112() {
	var v S148 = S148{S12: ptr[S12](S12{Dd: S9{XMLName2: 0}, S7: ptr[S7](S7{Über: "0"}), Id: time.Time{}, B: [0]D13{}}), Id: [][3][]NInt{[3][]NInt{[]NInt{4}}, [3][]NInt{[]NInt{4, 4}}, [3][]NInt{[]NInt{0, 0}, []NInt{0, 0}}}}
	check(112, v)
}

func c113() {
	var v S149 = S149{G: 65535, Über: map[int]Js{10: Js{}}}
	check(113, v)
}

func c114() {
	var v S150 = S150{C: []*int64{nil, ptr[int64](0)}, XMLName2: Box[S38]{V: S38{Ee: map[int]struct{}{-1: struct{}{}, 10: struct{}{}, 9: struct{}{}}, B: nil, G: ""}, N: 0}}
	check(114, v)
}

func c115() {
	var v bool = true
	check(115, v)
}

func c116() {
	var v *int = ptr[int](0)
	check(116, v)
}

func c117() {
	var v S151 = S151{Dd: "0", C: []*error{ptr[error](nil), ptr[error](nil), ptr[error](nil)}, B: nil}
	check(117, v)
}

func c118() {
	var v S153 = S153{G: nil}
	check(118, v)
}

func c119() {
	var v S154 = S154{A: [][2]json.RawMessage{[2]json.RawMessage{}, [2]json.RawMessage{json.RawMessage(`{"r":[1,2]}`), json.RawMessage(`{"r":[1,2]}`)}}, Über: []NFlt{2.5, 2.5, 2.5}}
	check(119, v)
}

func c120() {
	var v S155 = S155{G: ""}
	check(120, v)
}

func c121() {
	var v S157 = S157{C: D158{"é": [1]D159{D159{}}}, A: D160{"b": 0, "a": 2.5}}
	check(121, v)
}

func c122() {
	var v S161 = S161{S93: nil, XMLName2: Box[Box[error]]{V: Box[error]{V: nil, N: 1}, N: 1}}
	check(122, v)
}

func c123() {
	var v NBool = false
	check(123, v)
}

func c124() {
	var v *[]rune = ptr[[]rune]([]rune{'x', 'x'})
	check(124, v)
}

func c125() {
	var v S162 = S162{Über: map[NStr]S151{"m": S151{Dd: "0", C: []*error{}, B: D152{"b": 4, "é": 0, "a": 0}, Ee: 0}}, Id: []*[]any{ptr[[]any]([]any{"i", map[string]any{"k": 1.5, "a": nil}})}, f: [1]S3{S3{Über: [3]string{"\xff", "<é&\n>"}, XMLName2: -3}}, Dd: true}
	check(125, v)
}

func c126() {
	var v S163 = S163{S148: ptr[S148](S148{}), Ee: 1}
	check(126, v)
}

func c127() {
	var v S164 = S164{A: nil, Ee: S166{G: S167{Id: 5}}}
	check(127, v)
}

func c128() {
	var v json.Number = "0"
	check(128, v)
}

func c129() {
	var v S168 = S168{G: 0, Über: D169{nil, map[string][]string{"a": []string{"<é&\n>", "<é&\n>"}, "é": []string{"", "a", "\xff"}, "b": []string{"<é&\n>", "<é&\n>"}}, map[string][]string{"b": []string{"a", "\xff"}}}, XMLName2: nil}
	check(129, v)
}

func c130() {
	var v []struct{} = []struct{}{struct{}{}}
	check(130, v)
}

func c131() {
	var v S170 = S170{S55: S55{Dd: Px{}, G: []D56{D56{-3}, D56{0, -3}, D56{5, 5}}}, Ee: nil}
	check(131, v)
}

func c132() {
	var v S171 = S171{Ee: S145{Id: []byte("hi"), B: Px{}, Über: []float32{0}, C: 0}, S166: S166{G: S167{S66: ptr[S66](S66{Dd: nil, A: Box[bool]{V: true, N: 0}, C: struct{}{}}), Id: -3}}, f: D172{D173{}}, B: map[NInt][][]byte{3: nil}}
	check(132, v)
}

func c133() {
	var v []Tx = []Tx{Tx{}}
	check(133, v)
}

func c134() {
	var v map[string]time.Time = map[string]time.Time{}
	check(134, v)
}

func c135() {
	var v S174 = S174{Dd: -2e30}
	check(135, v)
}

func c136() {
	var v S175 = S175{f: S135{G: 0, S113: S113{XMLName2: ptr[NBool](true), S84: S84{Ee: [1]Js{}, Über: map[string]bool{"b": false}, G: S85{A: 0}, A: D86{}}, Id: ptr[int](0), G: []NInt{}}}, G: Px{}}
	check(136, v)
}

func c137() {
	var v S176 = S176{G: "ns"}
	check(137, v)
}

func c138() {
	var v uint16 = 0
	check(138, v)
}

func c139() {
	var v D177 = D177{S178{S170: S170{S55: S55{Dd: Px{4}, G: []D56{D56{5}, D56{0}, D56{-3}}}, Ee: nil}}}
	check(139, v)
}

func c140() {
	var v S179 = S179{Über: D180{"é": [3]S181{S181{Dd: time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}, S181{XMLName2: 0, C: ""}}, "a": [3]S181{}, "b": [3]S181{S181{XMLName2: 0, C: "<é&\n>", Dd: time.Time{}}, S181{XMLName2: 0, C: "<é&\n>"}, S181{C: "\xff"}}}}
	check(140, v)
}

func c141() {
	var v S182 = S182{Ee: time.Time{}}
	check(141, v)
}

func c142() {
	var v S183 = S183{Ee: []map[string]float64{map[string]float64{}, map[string]float64{"b": 1.5, "é": 0}}, C: S184{S47: S47{G: "ns", f: S16{S11: ptr[S11](S11{}), f: 0}, B: 0}, Ee: map[string]Px{"a": Px{}}, S100: S100{A: []byte{}, Ee: map[Tx]NInt{Tx{2}: 0, Tx{1}: 0}}, S46: S46{f: S19{}, Ee: nil, A: []error{nil}}}}
	check(142, v)
}

func c143() {
	var v S185 = S185{S127: ptr[S127](S127{B: ptr[*[]byte](ptr[[]byte]([]byte("hi"))), A: S72{}}), A: nil}
	check(143, v)
}

func c144() {
	var v S186 = S186{C: []any{1, "x", nil}}
	check(144, v)
}

func c145() {
	var v S187 = S187{Dd: Box[[][]byte]{V: nil, N: 1}, G: 0, A: 0}
	check(145, v)
}

func c146() {
	var v D188 = D188{S112{Id: Box[[]Px]{V: []Px{Px{}}, N: 1}, A: S113{XMLName2: ptr[NBool](false), Id: ptr[int](0), G: nil}, S80: ptr[S80](S80{f: "12.50", G: 0, C: false})}}
	check(146, v)
}

func c147() {
	var v D189 = D189{"b": [3]D190{D190{0, 0.1, 0}}}
	check(147, v)
}

func c148() {
	var v S191 = S191{XMLName2: 4, Über: []Px{Px{4}, Px{4}, Px{}}, f: map[int]S192{10: S192{B: 'x', Ee: Box[int8]{V: 0, N: 1}, Id: 0, f: ptr[float64](1e-7)}}, C: []map[NStr]struct{}{map[NStr]struct{}{"m": struct{}{}, "n": struct{}{}}, map[NStr]struct{}{"m": struct{}{}}, map[NStr]struct{}{}}, A: "0"}
	check(148, v)
}

func c149() {
	var v map[Tx]any = map[Tx]any{Tx{1}: []any{1, "x", nil}}
	check(149, v)
}

func c150() {
	var v [][][]*NFlt = nil
	check(150, v)
}

func c151() {
	var v Box[map[uint8]json.Number] = Box[map[uint8]json.Number]{V: map[uint8]json.Number{}, N: 3}
	check(151, v)
}

func c152() {
	var v S193 = S193{G: S178{S170: S170{S55: S55{Dd: Px{}, G: []D56{}}, Ee: nil}}, Dd: D196{time.Time{}, time.Date(2026, 1, 2, 3, 4, 5, 6000, time.UTC)}}
	check(152, v)
}

func c153() {
	var v *NBool = nil
	check(153, v)
}

func c154() {
	var v Tx = Tx{}
	check(154, v)
}

func c155() {
	var v S197 = S197{Id: map[uint8]float32{200: 0}, B: map[uint8][1]json.RawMessage{200: [1]json.RawMessage{nil}, 1: [1]json.RawMessage{nil}}, Ee: map[uint8]any{}, C: Box[D198]{V: D198{}, N: 2}, A: S199{f: 0, Über: 0}}
	check(155, v)
}

func c156() {
	var v *NBool = ptr[NBool](true)
	check(156, v)
}

func c157() {
	var v S200 = S200{C: map[string]uint16{"a": 65535, "b": 65535, "é": 0}, Dd: [][]json.RawMessage{}}
	check(157, v)
}

func c158() {
	var v S99 = S99{C: [3]bool{false, false}, Ee: []rune{'x', 0}}
	check(158, v)
}

func c159() {
	var v [][]S40 = [][]S40{[]S40{S40{XMLName2: ptr[[3]int64]([3]int64{0, 0, 0}), S11: S11{C: Box[[]json.RawMessage]{V: nil, N: 3}, Ee: 0}, C: map[Tx][1]any{Tx{2}: [1]any{NInt(3)}, Tx{1}: [1]any{Tx{1}}}}, S40{XMLName2: ptr[[3]int64]([3]int64{0}), C: map[Tx][1]any{Tx{1}: [1]any{}}}, S40{XMLName2: ptr[[3]int64]([3]int64{0}), S11: S11{C: Box[[]json.RawMessage]{V: []json.RawMessage{}, N: 3}, XMLName2: 0, Ee: 0}, C: map[Tx][1]any{Tx{2}: [1]any{}}}}, []S40{S40{XMLName2: ptr[[3]int64]([3]int64{0, 1<<53}), S11: S11{C: Box[[]json.RawMessage]{V: nil, N: 3}, XMLName2: 5, Ee: 0}, C: map[Tx][1]any{Tx{2}: [1]any{"i"}, Tx{1}: [1]any{true}}}}}
	check(159, v)
}

func c160() {
	var v map[Tx]map[Tx]NInt = map[Tx]map[Tx]NInt{Tx{1}: map[Tx]NInt{Tx{2}: 0, Tx{1}: 0}}
	check(160, v)
}

func c161() {
	var v S202 = S202{XMLName2: nil}
	check(161, v)
}

func c162() {
	var v int64 = 0
	check(162, v)
}

func c163() {
	var v S203 = S203{A: D204{D205{}, D205{map[uint8]Tx{200: Tx{}, 1: Tx{}}}}, S47: S47{G: "", B: 0}}
	check(163, v)
}

func c164() {
	var v json.RawMessage = json.RawMessage(`{"r":[1,2]}`)
	check(164, v)
}

func c165() {
	var v S206 = S206{C: ptr[S162](S162{XMLName2: 'x', Über: nil, Id: []*[]any{nil, ptr[[]any](nil)}, f: [1]S3{}}), Über: S207{Über: []float32{0}, C: D208{"é": 0, "b": 65535}}, Ee: Box[error]{V: nil, N: 0}}
	check(165, v)
}

func c166() {
	var v S191 = S191{XMLName2: 0, Über: []Px{Px{}, Px{4}, Px{4}}, f: map[int]S192{10: S192{Ee: Box[int8]{V: 0, N: 1}, Id: 4, f: nil}}, A: "0"}
	check(166, v)
}

func c167() {
	var v S209 = S209{Dd: D210{"b": Box[string]{V: "\xff", N: 0}, "a": Box[string]{V: "<é&\n>", N: 1}}, S7: S7{Über: "0"}}
	check(167, v)
}

func c168() {
	var v S211 = S211{C: Js{9}}
	check(168, v)
}

func c169() {
	var v NFlt = 0
	check(169, v)
}

func c170() {
	var v time.Duration = 0
	check(170, v)
}

func c171() {
	var v S212 = S212{A: map[uint8]float64{200: 1.5}}
	check(171, v)
}

func c172() {
	var v map[NStr]map[int]S213 = map[NStr]map[int]S213{"n": map[int]S213{9: S213{G: ptr[int64](0)}}}
	check(172, v)
}

func c173() {
	var v S214 = S214{A: map[uint8][]int{200: []int{0, 0}}}
	check(173, v)
}

func c174() {
	var v uint8 = 0
	check(174, v)
}

func c175() {
	var v D215 = D215{[3]string{}, [3]string{""}, [3]string{}}
	check(175, v)
}

func c176() {
	var v S216 = S216{f: map[string]any{"k": 1.5, "a": nil}}
	check(176, v)
}

func c177() {
	var v S218 = S218{f: D219{[3]Px{Px{}, Px{4}}, [3]Px{}}, S153: nil}
	check(177, v)
}

func c178() {
	var v S220 = S220{C: Box[S221]{V: S221{Über: 0, B: 1500, Ee: 7, G: 0}, N: 2}, S211: ptr[S211](S211{C: Js{9}}), f: Px{}}
	check(178, v)
}

func c179() {
	var v S222 = S222{Dd: D223{S194{Über: map[string]string{"a": ""}, B: nil}, S194{Über: map[string]string{}}, S194{B: nil}}, f: []map[string]S224{map[string]S224{"b": S224{Id: 0, G: "0", XMLName2: 65535}, "é": S224{G: "12.50", Ee: "\xff", XMLName2: 65535}, "a": S224{Id: 0, G: "12.50", Ee: "", XMLName2: 0}}, map[string]S224{"a": S224{Id: -8, G: "12.50", Ee: "a", XMLName2: 0}, "b": S224{Id: 0, G: "0", Ee: "a"}}, map[string]S224{}}}
	check(179, v)
}

func c180() {
	var v S225 = S225{Ee: Box[S104]{V: S104{f: true}, N: 0}}
	check(180, v)
}

func c181() {
	var v S226 = S226{}
	check(181, v)
}

func c182() {
	var v []Box[[]S227] = []Box[[]S227]{Box[[]S227]{V: []S227{S227{f: 0, XMLName2: Tx{}}, S227{f: 0, XMLName2: Tx{}}, S227{f: 'x', XMLName2: Tx{3}}}, N: 3}}
	check(182, v)
}

func c183() {
	var v S228 = S228{Über: ptr[S94](S94{Ee: 1e-7}), S47: ptr[S47](S47{f: S16{f: 0.1}, B: 0}), G: [2]S220{}}
	check(183, v)
}

func c184() {
	var v *uint16 = ptr[uint16](65535)
	check(184, v)
}

func c185() {
	var v S230 = S230{A: Box[D231]{V: D231{ptr[Tx](Tx{3}), nil}, N: 1}, B: 4}
	check(185, v)
}

func c186() {
	var v S232 = S232{C: [][][]int{nil}, XMLName2: S95{f: [0]rune{}}, S162: ptr[S162](S162{XMLName2: 0, Über: map[NStr]S151{"m": S151{Dd: "0", C: nil, B: D152{}, Ee: 1<<53}, "n": S151{Dd: "0", Ee: 0}}, Id: []*[]any{ptr[[]any]([]any{})}, f: [1]S3{S3{Über: [3]string{"\xff"}, XMLName2: 0, Dd: D4{}}}, Dd: false}), Ee: Box[[]error]{V: []error{nil, nil}, N: 3}}
	check(186, v)
}

func c187() {
	var v S233 = S233{}
	check(187, v)
}

func c188() {
	var v S234 = S234{f: [0][]uint16{}}
	check(188, v)
}

func c189() {
	var v S236 = S236{B: map[string]bool{}, f: S93{Dd: 65535, B: [1]*S94{ptr[S94](S94{Ee: 1.5, f: 65535})}}, Dd: S63{Über: []NInt{0}, Ee: Box[error]{V: nil, N: 0}}}
	check(189, v)
}

func c190() {
	var v S237 = S237{S145: S145{B: Px{}}, B: D238{"é": Box[[]NFlt]{V: []NFlt{0, 2.5, 2.5}, N: 1}}}
	check(190, v)
}

func c191() {
	var v D239 = D239{map[NStr]rune{"n": 'x', "m": 'x'}}
	check(191, v)
}

func c192() {
	var v S240 = S240{B: S241{Ee: nil}, S136: nil}
	check(192, v)
}

func c193() {
	var v rune = 0
	check(193, v)
}

func c194() {
	var v S244 = S244{A: nil, Über: S176{G: ""}, C: []S120{}}
	check(194, v)
}

func c195() {
	var v S245 = S245{Ee: map[uint8]D246{200: D246{}}}
	check(195, v)
}

func c196() {
	var v S247 = S247{Über: S248{f: []Px{Px{4}}}}
	check(196, v)
}

func c197() {
	var v S249 = S249{Über: "a"}
	check(197, v)
}

func c198() {
	var v string = "\xff"
	check(198, v)
}

func c199() {
	var v S250 = S250{Ee: S251{Dd: [3]NBool{false, true}}}
	check(199, v)
}

func c200() {
	var v S252 = S252{Über: 2.5, Dd: nil}
	check(200, v)
}

func c201() {
	var v S78 = S78{XMLName2: D79{map[string]Tx{"a": Tx{}, "b": Tx{}}, map[string]Tx{"a": Tx{}, "b": Tx{3}}}, A: nil, Dd: map[Tx][3]NInt{Tx{1}: [3]NInt{4}}}
	check(201, v)
}

func c202() {
	var v S253 = S253{XMLName2: ptr[int64](0), Ee: []*struct{}{nil, nil}, C: D254{Box[Px]{V: Px{}, N: 1}, Box[Px]{V: Px{4}, N: 3}}, f: nil}
	check(202, v)
}

func c203() {
	var v S255 = S255{Über: [1]Px{}}
	check(203, v)
}

func c204() {
	var v S256 = S256{Über: 65535}
	check(204, v)
}

func c205() {
	var v S257 = S257{A: 2.5, Über: D258{time.Time{}}}
	check(205, v)
}

func c206() {
	var v S259 = S259{Dd: Tx{3}, G: ptr[map[Tx]S126](map[Tx]S126{Tx{1}: S126{B: S127{B: nil, Id: 0, A: S72{B: Tx{}}}, G: []S128{S128{S87: nil, C: nil}, S128{A: nil, S87: nil}}, S45: S45{Über: []*time.Time{}, Id: [3][2][]byte{[2][]byte{nil}, [2][]byte{[]byte{}}}, f: nil, A: Px{4}}}, Tx{2}: S126{G: []S128{S128{A: nil, C: nil}, S128{A: nil, S87: nil, C: nil}, S128{A: nil, S87: nil}}, S45: S45{S34: nil, Über: nil, Id: [3][2][]byte{[2][]byte{}, [2][]byte{[]byte("hi"), []byte("hi")}}, f: nil, A: Px{4}}}}), Ee: ""}
	check(206, v)
}

func c207() {
	var v S260 = S260{S214: S214{A: map[uint8][]int{}}}
	check(207, v)
}

func c208() {
	var v NStr = ""
	check(208, v)
}

func c209() {
	var v S261 = S261{Id: S262{G: 1<<53}, Dd: D263{"é": 0, "a": 0.1}}
	check(209, v)
}

func c210() {
	var v **S264 = nil
	check(210, v)
}

func c211() {
	var v D265 = D265{D266{S267{B: S100{A: []byte("hi")}, S202: S202{XMLName2: json.RawMessage(`{"r":[1,2]}`)}, Dd: S155{A: D156{"b": map[Tx]rune{}, "é": nil}}}, S267{B: S100{Ee: map[Tx]NInt{Tx{1}: 4, Tx{2}: 0}}, S202: S202{XMLName2: nil}, Dd: S155{G: "ns", A: D156{"a": nil, "b": map[Tx]rune{}, "é": map[Tx]rune{}}}}}, D266{S267{B: S100{A: nil, Ee: map[Tx]NInt{Tx{2}: 0, Tx{1}: 0}}, S202: S202{XMLName2: nil}, Dd: S155{G: "", A: D156{"b": map[Tx]rune{}, "a": map[Tx]rune{}, "é": map[Tx]rune{}}}}, S267{Dd: S155{A: D156{"b": nil, "a": nil}}}}}
	check(211, v)
}

func c212() {
	var v S202 = S202{XMLName2: nil}
	check(212, v)
}

func c213() {
	var v S268 = S268{Über: map[NInt]Box[uint8]{12: Box[uint8]{V: 0, N: 0}, 3: Box[uint8]{V: 0, N: 2}}, B: S135{G: 0, S113: S113{XMLName2: ptr[NBool](false), S84: S84{Ee: [1]Js{}, Über: map[string]bool{"b": false}, A: D86{nil, nil}, XMLName2: 2.5}, Id: ptr[int](-3), G: []NInt{0}}}, Ee: S269{C: [0]NInt{}}}
	check(213, v)
}

func c214() {
	var v S270 = S270{Über: D271{}, S58: ptr[S58](S58{Dd: 0})}
	check(214, v)
}

func c215() {
	var v S272 = S272{Über: S273{Id: map[uint8]struct{}{1: struct{}{}}, Dd: map[uint8]time.Duration{1: 1500}, f: 0}, Dd: 7}
	check(215, v)
}

func c216() {
	var v S274 = S274{C: S243{Über: "0"}, Ee: struct{}{}}
	check(216, v)
}

func c217() {
	var v float32 = 0
	check(217, v)
}

func c218() {
	var v S275 = S275{Ee: struct{}{}}
	check(218, v)
}

func c219() {
	var v Box[[]float32] = Box[[]float32]{V: []float32{0, 0}, N: 0}
	check(219, v)
}

func c220() {
	var v S276 = S276{B: Box[Box[json.RawMessage]]{V: Box[json.RawMessage]{V: nil, N: 3}, N: 2}, XMLName2: 65535}
	check(220, v)
}

func c221() {
	var v S277 = S277{C: S278{G: Tx{}, Id: nil}, G: false, B: S279{Id: time.Time{}}, Dd: map[int]*json.Number{10: nil, 9: ptr[json.Number]("12.50"), -1: nil}}
	check(221, v)
}

func c222() {
	var v S261 = S261{Id: S262{XMLName2: Js{}}, Dd: D263{"b": 0.1, "é": 0.1}, B: []float32{0}}
	check(222, v)
}

func c223() {
	var v int8 = 0
	check(223, v)
}

func c224() {
	var v S280 = S280{Ee: ptr[json.Number]("0"), S19: nil, B: Px{}, Über: []S135{S135{G: 1.5, S113: S113{XMLName2: ptr[NBool](false), S84: S84{Ee: [1]Js{}, Über: map[string]bool{}, G: S85{A: 0}, A: D86{nil}, XMLName2: 2.5}, Id: ptr[int](0), G: []NInt{0, 0}}}, S135{G: 0, S113: S113{XMLName2: ptr[NBool](true), S84: S84{Ee: [1]Js{Js{9}}, Über: map[string]bool{}, A: D86{nil}, XMLName2: 0}, Id: nil, G: nil}}, S135{S113: S113{XMLName2: ptr[NBool](false), S84: S84{Über: nil, G: S85{A: 1e-7}, A: D86{nil, nil}, XMLName2: 0}, G: []NInt{4, 0, 4}}}}}
	check(224, v)
}

func c225() {
	var v S281 = S281{A: []S282{S282{C: Js{9}, G: Js{9}, Über: time.Time{}}}, Dd: nil}
	check(225, v)
}

func c226() {
	var v json.Number = "12.50"
	check(226, v)
}

func c227() {
	var v S285 = S285{XMLName2: map[NStr][]int{"m": nil, "n": []int{-3, 0, 0}}}
	check(227, v)
}

func c228() {
	var v Tx = Tx{3}
	check(228, v)
}

func c229() {
	var v S286 = S286{Id: []json.RawMessage{nil, json.RawMessage(`{"r":[1,2]}`), nil}, Dd: []*time.Time{nil, nil}, B: 0}
	check(229, v)
}

func c230() {
	var v S287 = S287{}
	check(230, v)
}

func c231() {
	var v S288 = S288{C: 0, S167: S167{S66: nil, Id: -3}, XMLName2: time.Time{}, S241: S241{Ee: D242{Js{}}, Dd: S243{A: false}}}
	check(231, v)
}

func c232() {
	var v S289 = S289{Ee: []*int8{ptr[int8](0), ptr[int8](0)}}
	check(232, v)
}

func c233() {
	var v S290 = S290{}
	check(233, v)
}

func c234() {
	var v map[Tx][]byte = map[Tx][]byte{Tx{1}: []byte{}, Tx{2}: nil}
	check(234, v)
}

func c235() {
	var v D291 = D291{"a": ptr[map[int]*uint16](map[int]*uint16{})}
	check(235, v)
}

func c236() {
	var v S292 = S292{}
	check(236, v)
}

func c237() {
	var v D293 = D293{[]time.Duration{}}
	check(237, v)
}

func c238() {
	var v float64 = -2e30
	check(238, v)
}

func c239() {
	var v Box[[][]NStr] = Box[[][]NStr]{V: [][]NStr{nil}, N: 1}
	check(239, v)
}

func c240() {
	var v map[string]NBool = map[string]NBool{"b": true, "é": false}
	check(240, v)
}

func c241() {
	var v S294 = S294{f: []string{"<é&\n>", "", "<é&\n>"}}
	check(241, v)
}

func c242() {
	var v S236 = S236{Dd: S63{Dd: Box[struct{}]{V: struct{}{}, N: 2}, Ee: Box[error]{V: nil, N: 1}}, C: nil}
	check(242, v)
}

func c243() {
	var v S295 = S295{G: map[string][1]uint16{"b": [1]uint16{65535}, "a": [1]uint16{}}, XMLName2: 0, f: S296{S267: nil, S127: S127{B: ptr[*[]byte](nil), Id: 0, A: S72{B: Tx{3}}}, Id: [1]rune{}, Über: [3]error{}, S25: S25{Id: S26{A: map[int]Px{9: Px{}}, G: ptr[[0]time.Duration]([0]time.Duration{}), Über: 0, C: nil}, S26: S26{A: nil, G: ptr[[0]time.Duration]([0]time.Duration{}), Über: 7, C: ptr[[]int64]([]int64{})}}}, C: true}
	check(243, v)
}

func c244() {
	var v S297 = S297{G: []Tx{Tx{3}}, B: [][]Tx{[]Tx{Tx{}, Tx{}}, []Tx{Tx{}}}, S162: nil}
	check(244, v)
}

func c245() {
	var v S298 = S298{A: 0, B: Box[*D299]{V: nil, N: 1}, G: true}
	check(245, v)
}

func c246() {
	var v S300 = S300{Id: 1<<53}
	check(246, v)
}

func c247() {
	var v S301 = S301{f: nil, B: map[int]map[Tx]*json.Number{-1: map[Tx]*json.Number{}, 9: map[Tx]*json.Number{Tx{1}: ptr[json.Number]("12.50")}, 10: map[Tx]*json.Number{Tx{2}: ptr[json.Number]("0")}}, G: Box[uint16]{V: 0, N: 1}, Über: 5}
	check(247, v)
}

func c248() {
	var v S303 = S303{G: []map[string]error{}, S97: S97{A: true}}
	check(248, v)
}

func c249() {
	var v S304 = S304{Über: [3]json.RawMessage{nil, json.RawMessage(`{"r":[1,2]}`), json.RawMessage(`{"r":[1,2]}`)}}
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
