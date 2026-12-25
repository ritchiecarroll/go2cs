package main

import (
	"bytes"
	"cmp"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"math"
	"net/netip"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"time"
)

var (
	_ = cmp.Compare[int]
	_ = errors.New
	_ = math.Pi
	_ = netip.Addr{}
	_ = maps.Keys[map[int]int]
	_ = slices.Sort[[]int]
	_ = sort.Ints
	_ = xml.Header
	_ = template.HTMLEscapeString
	_ bytes.Buffer
	_ time.Duration
)

// ---- fixed leaf types ----

type Level int

func (l Level) MarshalText() ([]byte, error) { return []byte("L" + strconv.Itoa(int(l))), nil }
func (l *Level) UnmarshalText(b []byte) error {
	n, err := strconv.Atoi(strings.TrimPrefix(string(b), "L"))
	*l = Level(n)
	return err
}

type Name string
type Flag bool
type Ratio float64
type Small int8
type Big uint64
type Blob []byte
type Tags []string
type Dict map[string]int

type StrV int

func (s StrV) String() string { return "strv" + strconv.Itoa(int(s)) }

type StrP struct{ X int }

func (s *StrP) String() string {
	if s == nil {
		return "nilstrp"
	}
	return "strp" + strconv.Itoa(s.X)
}

type ErrV struct{ Code int }

func (e ErrV) Error() string { return "errv " + strconv.Itoa(e.Code) }

type ErrP struct{ Msg string }

func (e *ErrP) Error() string { return "errp " + e.Msg }

type TextV struct{ A, B int }

func (t TextV) MarshalText() ([]byte, error) { return []byte(fmt.Sprintf("%d:%d", t.A, t.B)), nil }
func (t *TextV) UnmarshalText(b []byte) error {
	_, err := fmt.Sscanf(string(b), "%d:%d", &t.A, &t.B)
	return err
}

type TextP struct{ S string }

func (t *TextP) MarshalText() ([]byte, error) {
	if t == nil {
		return []byte("tp:<nil>"), nil
	}
	return []byte("tp:" + t.S), nil
}
func (t *TextP) UnmarshalText(b []byte) error { t.S = strings.TrimPrefix(string(b), "tp:"); return nil }

type JSONV struct{ N int }

func (j JSONV) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`{"n":%d,"twice":%d}`, j.N, 2*j.N)), nil
}
func (j *JSONV) UnmarshalJSON(b []byte) error {
	var aux struct {
		N int `json:"n"`
	}
	if err := json.Unmarshal(b, &aux); err != nil {
		return err
	}
	j.N = aux.N
	return nil
}

type JSONP struct{ N int }

func (j *JSONP) MarshalJSON() ([]byte, error) {
	return []byte(`"jsonp-` + strconv.Itoa(j.N) + `"`), nil
}

type JSONErr struct{ N int }

func (j JSONErr) MarshalJSON() ([]byte, error) {
	if j.N < 0 {
		return nil, errors.New("negative")
	}
	return []byte(strconv.Itoa(j.N)), nil
}

type GobV struct{ a, b int }

func (g GobV) GobEncode() ([]byte, error) { return []byte{byte(g.a), byte(g.b)}, nil }
func (g *GobV) GobDecode(b []byte) error {
	if len(b) != 2 {
		return errors.New("gobv: bad length")
	}
	g.a, g.b = int(b[0]), int(b[1])
	return nil
}

type GobP struct{ s string }

func (g *GobP) GobEncode() ([]byte, error) {
	if g == nil {
		return []byte("gp:<nil>"), nil
	}
	return []byte("gp:" + g.s), nil
}
func (g *GobP) GobDecode(b []byte) error { g.s = strings.TrimPrefix(string(b), "gp:"); return nil }

// ---- generic structs ----

type G1[T any] struct {
	V  T            `json:"v"`
	Vs []T          `json:"vs,omitempty"`
	M  map[string]T `xml:"-"`
	P  *T
}

func (g G1[T]) Count() int { return len(g.Vs) + len(g.M) }

type G2[K comparable, V any] struct {
	Key   K
	Val   V
	ByKey map[K]V `xml:"-"`
	next  *G2[K, V]
}

func init() {
	gob.Register(StrV(0))
	gob.Register(&StrP{})
	gob.Register(ErrV{})
	gob.Register(&ErrP{})
	gob.Register(TextV{})
	gob.Register([]any(nil))
	gob.Register(map[string]any(nil))
}

func ptr[T any](v T) *T { return &v }

// dump prints a value through reflect without addresses: pointers are followed, map keys are sorted.
func dump(x any) string {
	var sb strings.Builder
	dumpValue(&sb, reflect.ValueOf(x), 0)
	return sb.String()
}

func dumpValue(sb *strings.Builder, v reflect.Value, depth int) {
	if !v.IsValid() {
		sb.WriteString("<invalid>")
		return
	}
	if depth > 9 {
		sb.WriteString("...")
		return
	}
	switch v.Kind() {
	case reflect.Bool:
		sb.WriteString(strconv.FormatBool(v.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		sb.WriteString(strconv.FormatInt(v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		sb.WriteString(strconv.FormatUint(v.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		sb.WriteString(strconv.FormatFloat(v.Float(), 'g', -1, 64))
	case reflect.Complex64, reflect.Complex128:
		sb.WriteString(strconv.FormatComplex(v.Complex(), 'g', -1, 128))
	case reflect.String:
		sb.WriteString(strconv.Quote(v.String()))
	case reflect.Pointer:
		if v.IsNil() {
			sb.WriteString("nil")
			return
		}
		sb.WriteString("&")
		dumpValue(sb, v.Elem(), depth+1)
	case reflect.Interface:
		if v.IsNil() {
			sb.WriteString("nil")
			return
		}
		sb.WriteString("(" + v.Elem().Type().String() + ")")
		dumpValue(sb, v.Elem(), depth+1)
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			sb.WriteString("nil[]")
			return
		}
		sb.WriteString("[")
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				sb.WriteString(" ")
			}
			dumpValue(sb, v.Index(i), depth+1)
		}
		sb.WriteString("]")
	case reflect.Map:
		if v.IsNil() {
			sb.WriteString("nil{}")
			return
		}
		type entry struct{ k, v string }
		var es []entry
		for it := v.MapRange(); it.Next(); {
			var kb, vb strings.Builder
			dumpValue(&kb, it.Key(), depth+1)
			dumpValue(&vb, it.Value(), depth+1)
			es = append(es, entry{kb.String(), vb.String()})
		}
		sort.Slice(es, func(i, j int) bool {
			if es[i].k != es[j].k {
				return es[i].k < es[j].k
			}
			return es[i].v < es[j].v
		})
		sb.WriteString("{")
		for i, e := range es {
			if i > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(e.k + ":" + e.v)
		}
		sb.WriteString("}")
	case reflect.Struct:
		t := v.Type()
		if t.PkgPath() != "main" && t.Name() != "" {
			if v.CanInterface() {
				fmt.Fprintf(sb, "%s(%v)", t.String(), v.Interface())
			} else {
				sb.WriteString(t.String() + "(unexported)")
			}
			return
		}
		sb.WriteString(t.Name() + "{")
		for i := 0; i < v.NumField(); i++ {
			if i > 0 {
				sb.WriteString(" ")
			}
			sb.WriteString(t.Field(i).Name + ":")
			dumpValue(sb, v.Field(i), depth+1)
		}
		sb.WriteString("}")
	default:
		sb.WriteString("?" + v.Kind().String())
	}
}

func show(id int, label string, f func() string) {
	defer func() {
		if e := recover(); e != nil {
			fmt.Printf("%05d %s | PANIC %v\n", id, label, e)
		}
	}()
	s := strings.ReplaceAll(strings.ReplaceAll(f(), "\n", "\\n"), "\r", "\\r")
	fmt.Printf("%05d %s | %s\n", id, label, s)
}

type S0 struct {
	F0 uint32 `xml:"b"`
	F1 uint16
	F2 uint16     `json:"a"`
	F3 [][3]TextV `json:"ключ" xml:"Name"`
	F4 map[int]uint
	F5 int16 `json:"Name"`
}

type S1 struct {
	F0 []Level `xml:"Name"`
	F1 JSONP   `json:"ключ"`
	*S0
}

type S2 struct {
	F0 []string `json:",omitzero" xml:"b"`
	f1 G1[S1]   `json:",string"`
	F2 [1]S1
	F3 Dict `json:",string"`
}

type S3 struct {
	F0 *float32
	F1 json.RawMessage
	F2 uint64 `json:"-,"`
}

type S4 struct {
	F0 S1
	F1 int64 `json:"-"`
	F2 any
	F3 map[Level][]Tags `json:",omitempty" xml:"b"`
	F4 fmt.Stringer     `json:"Name"`
}

func (s S4) String() string { return "<S4>" }

type S5 struct {
	*S4
	F1 S1     `json:"-"`
	F2 uint16 `json:"b"`
	f3 *S0
	f4 TextV `xml:"a,attr"`
}

type S6 struct {
	F0 int16 `json:"Name,omitempty" xml:"at,attr"`
	f1 JSONV `json:",omitzero"`
}

type S7 struct {
	F0 Blob `json:"Name,omitempty"`
	F1 any  `json:",omitempty" xml:"w>item"`
	F2 Big  `xml:"b,attr"`
	F3 JSONP
	F4 GobP `json:",omitempty" xml:",omitempty"`
	F5 *S1  `json:"-" xml:"-"`
}

func (s *S7) MarshalJSON() ([]byte, error) { return []byte(`{"S7":true}`), nil }

type S8 struct {
	F0 Blob
	f1 []any
	F2 []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}
}

type S9 struct {
	F0 S6 `json:"v,omitempty"`
	F1 S8
	F2 *time.Time `xml:"w>item"`
	F3 S6         `json:",omitzero"`
	f4 any        `json:",omitzero"`
}

type S10 struct {
	F0 uint64 `json:"f0"`
	f1 *int32
	F2 map[int]G2[string, ErrP]
	F3 S6 `json:",omitempty"`
}

type S11 struct {
	F0 netip.Addr `json:"ключ" xml:"-"`
	F1 error      `xml:"-"`
	f2 GobP       `json:"-," xml:"w>item"`
}

type S12 struct {
	F0 map[Level]string `xml:"w>item"`
	F1 complex128       `json:"-"`
	f2 S1               `xml:"a"`
	F3 StrP             `xml:"-"`
	F4 map[uint8]time.Time
}

type S13 struct {
	F0 int8 `json:"id"`
	S8
	F2 ErrP             `json:"v,omitempty" xml:"w>item"`
	F3 S1               `json:",omitempty" xml:",omitempty"`
	F4 *json.RawMessage `json:"-" xml:"-"`
}

type S14 struct {
	F0 any                 `json:"a,omitempty"`
	F1 uint8               `json:"b,omitempty" xml:"-"`
	F2 S4                  `json:"f0"`
	f3 *S1                 `json:"id"`
	F4 [][]json.RawMessage `json:"b"`
	F5 map[bool][3]string  `json:"a"`
}

type S15 struct {
	F0 []StrV          `json:"id,omitempty"`
	F1 int64           `json:",omitzero"`
	f2 G2[int, uint32] `json:"a,omitempty" xml:"b"`
	F3 []ErrV
	F4 map[StrV]uint8
}

type S16 struct {
	F0 uint32  `json:",string"`
	f1 [2]S3   `json:"x-y,omitempty"`
	F2 [][]any `json:"id,omitempty" xml:"Name"`
}

type S17 struct {
	F0 [][1]int
	F1 ErrV `json:"-"`
}

type S18 struct {
	F0 [1]S10 `json:",omitzero"`
	F1 StrP
	F2 []S5 `json:"x-y,omitempty"`
	F3 G2[string, S14]
}

func (s *S18) MarshalJSON() ([]byte, error) { return []byte(`{"S18":true}`), nil }

type S19 struct {
	F0   [1]S12 `json:"id,omitempty"`
	F1   ErrP
	F2   int
	Next *S19 `json:"next,omitempty"`
}

type S20 struct {
	F0 *Name
	F1 complex128 `json:"x-y"`
	F2 netip.Addr `json:"v"`
	F3 [1]float32 `json:"-"`
}

type S21 struct {
	F0   float64
	F1   []time.Time `xml:",omitempty"`
	F2   uint64
	F3   []ErrP `json:",omitempty" xml:"b"`
	F4   []*int `json:"ключ,omitempty"`
	F5   S11    `json:",omitempty"`
	Next *S21   `json:"next,omitempty"`
}

func v0_1() S0 {
	return S0{F0: uint32(9), F1: uint16(65535), F2: uint16(65535), F3: [][3]TextV{[3]TextV{}, [3]TextV{TextV{1, 2}}, [3]TextV{}}, F4: map[int]uint{}, F5: int16(-32768)}
}

func v0_2() S0 {
	return S0{F0: uint32(4294967295), F1: uint16(65535), F3: [][3]TextV{[3]TextV{TextV{}, TextV{-5, 0}, TextV{-5, 0}}, [3]TextV{TextV{1, 2}, TextV{-5, 0}, TextV{1, 2}}}, F4: map[int]uint{30: uint(7), 1: uint(1 << 63), -2: uint(1 << 63)}, F5: int16(-32768)}
}

func v0_3() S0 {
	return S0{F1: uint16(65535), F2: uint16(65535), F3: [][3]TextV(nil), F5: int16(-32768)}
}

func v1_1() S1 {
	return S1{F0: []Level{}, F1: JSONP{8}}
}

func v1_2() S1 {
	return S1{F0: []Level{Level(3), Level(0)}, F1: JSONP{8}, S0: ptr(S0{F0: uint32(9), F1: uint16(65535), F2: uint16(65535), F3: [][3]TextV{[3]TextV{TextV{-5, 0}}, [3]TextV{}, [3]TextV{TextV{1, 2}}}, F4: map[int]uint(nil), F5: int16(-32768)})}
}

func v1_3() S1 {
	return S1{F1: JSONP{}}
}

func v2_1() S2 {
	return S2{F0: []string{string("123")}, f1: G1[S1]{P: ptr(S1{F0: []Level{Level(0), Level(3)}, F1: JSONP{8}, S0: (*S0)(nil)})}, F2: [1]S1{}, F3: Dict{"k": 1, "j": 2}}
}

func v2_2() S2 {
	return S2{F0: []string{string("<tag>&amp")}, f1: G1[S1]{V: S1{F0: []Level{Level(0), Level(3), Level(0)}, F1: JSONP{}, S0: ptr(S0{F1: uint16(65535), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(-32768)})}, Vs: []S1{S1{F0: []Level(nil), S0: ptr(S0{F0: uint32(4294967295), F1: uint16(65535), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)})}}, M: map[string]S1{"k": S1{F0: []Level{}, F1: JSONP{}, S0: ptr(S0{F1: uint16(65535), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil)})}}}, F2: [1]S1{S1{F0: []Level{Level(3), Level(-2), Level(-2)}, S0: ptr(S0{F0: uint32(9), F1: uint16(1), F4: map[int]uint(nil), F5: int16(300)})}}}
}

func v2_3() S2 {
	return S2{F0: []string{string("line\nbreak")}, f1: G1[S1]{V: S1{F0: []Level{Level(3), Level(-2), Level(0)}, F1: JSONP{8}}, M: map[string]S1{"k": S1{F0: []Level{Level(3), Level(-2)}, F1: JSONP{}, S0: (*S0)(nil)}}, P: ptr(S1{F1: JSONP{8}, S0: ptr(S0{F1: uint16(1), F2: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)})})}, F2: [1]S1{S1{F1: JSONP{8}, S0: ptr(S0{F0: uint32(4294967295), F1: uint16(1), F2: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(-32768)})}}, F3: Dict{}}
}

func v3_1() S3 {
	return S3{F0: ptr(float32(0.1)), F1: json.RawMessage("17"), F2: uint64(math.MaxUint64)}
}

func v3_2() S3 {
	return S3{F0: ptr(float32(0)), F1: json.RawMessage(`{"raw":[1,2]}`), F2: uint64(math.MaxUint64)}
}

func v3_3() S3 {
	return S3{F1: json.RawMessage(`{"raw":[1,2]}`), F2: uint64(3)}
}

func v4_1() S4 {
	return S4{F0: S1{F0: []Level{Level(0)}, F1: JSONP{8}, S0: ptr(S0{F0: uint32(4294967295), F1: uint16(65535), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(-32768)})}, F1: int64(math.MinInt64), F2: StrV(3), F3: map[Level][]Tags{}}
}

func v4_2() S4 {
	return S4{F0: S1{F1: JSONP{8}, S0: (*S0)(nil)}, F1: int64(9007199254740993), F2: []any{float64(1), "x", nil}, F3: map[Level][]Tags{}}
}

func v4_3() S4 {
	return S4{F0: S1{F0: []Level{Level(-2)}, F1: JSONP{8}, S0: ptr(S0{F0: uint32(4294967295), F1: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)})}, F2: map[string]any{"k": float64(2)}, F3: map[Level][]Tags{Level(1): []Tags(nil), Level(5): []Tags{Tags{}, Tags{}, Tags{"x", "y"}}, Level(2): []Tags(nil)}, F4: &StrP{5}}
}

func v5_1() S5 {
	return S5{S4: ptr(S4{F0: S1{F0: []Level(nil), F1: JSONP{8}, S0: ptr(S0{F1: uint16(65535), F2: uint16(65535), F5: int16(-32768)})}, F1: int64(math.MinInt64), F3: map[Level][]Tags{Level(1): []Tags(nil), Level(5): []Tags(nil)}, F4: &StrP{5}}), F1: S1{F0: []Level{Level(0), Level(0), Level(-2)}, F1: JSONP{}, S0: ptr(S0{F0: uint32(9), F1: uint16(1), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(-32768)})}, F2: uint16(65535), f4: TextV{}}
}

func v5_2() S5 {
	return S5{S4: ptr(S4{F0: S1{F0: []Level(nil), F1: JSONP{}, S0: (*S0)(nil)}, F2: true, F3: map[Level][]Tags{}, F4: time.Duration(3)}), F1: S1{F0: []Level{Level(0), Level(0)}, F1: JSONP{8}, S0: ptr(S0{F0: uint32(4294967295), F2: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)})}, F2: uint16(1), f3: ptr(S0{F0: uint32(9), F1: uint16(65535), F2: uint16(65535), F3: [][3]TextV{[3]TextV{TextV{1, 2}}, [3]TextV{}}}), f4: TextV{-5, 0}}
}

func v5_3() S5 {
	return S5{S4: ptr(S4{F0: S1{F0: []Level(nil), F1: JSONP{}, S0: (*S0)(nil)}, F2: int(7), F3: map[Level][]Tags{Level(1): []Tags(nil), Level(2): []Tags(nil)}, F4: &StrP{5}}), F1: S1{F0: []Level{Level(-2)}, S0: ptr(S0{F0: uint32(4294967295), F1: uint16(65535), F2: uint16(1), F4: map[int]uint(nil), F5: int16(300)})}, F2: uint16(65535), f4: TextV{1, 2}}
}

func v6_1() S6 {
	return S6{f1: JSONV{}}
}

func v6_2() S6 {
	return S6{F0: int16(300), f1: JSONV{}}
}

func v6_3() S6 {
	return S6{F0: int16(-32768), f1: JSONV{}}
}

func v7_1() S7 {
	return S7{F0: Blob{0, 255}, F3: JSONP{}, F4: GobP{s: "g"}}
}

func v7_2() S7 {
	return S7{F0: Blob{0, 255}, F1: float64(1.5), F2: Big(math.MaxUint64), F3: JSONP{}, F4: GobP{s: "g"}, F5: ptr(S1{F0: []Level(nil), F1: JSONP{8}})}
}

func v7_3() S7 {
	return S7{F0: Blob{0, 255}, F1: "s", F2: Big(1), F3: JSONP{8}, F4: GobP{s: "g"}, F5: ptr(S1{F0: []Level{}, F1: JSONP{}, S0: ptr(S0{F0: uint32(9), F1: uint16(1), F2: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil)})})}
}

func v8_1() S8 {
	return S8{F0: Blob("bytes"), f1: []any{true, []any{float64(1), "x", nil}}}
}

func v8_2() S8 {
	return S8{F0: Blob{0, 255}, f1: []any{"s", true}}
}

func v8_3() S8 {
	return S8{F0: Blob(nil), f1: []any{int(7), int(7), ptr(StrP{9})}, F2: []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}(nil)}
}

func v9_1() S9 {
	return S9{F1: S8{F0: Blob("bytes"), f1: []any(nil)}, F2: (*time.Time)(nil), F3: S6{F0: int16(300), f1: JSONV{}}}
}

func v9_2() S9 {
	return S9{F1: S8{F0: Blob(nil), F2: []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{}}, F2: (*time.Time)(nil), F3: S6{F0: int16(-32768), f1: JSONV{7}}, f4: []any{float64(1), "x", nil}}
}

func v9_3() S9 {
	return S9{F0: S6{F0: int16(300), f1: JSONV{7}}, F1: S8{f1: []any{int(7)}, F2: []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}(nil)}, F2: ptr(time.Unix(1700000000, 0).UTC()), F3: S6{F0: int16(-32768), f1: JSONV{7}}, f4: "s"}
}

func v10_1() S10 {
	return S10{F0: uint64(math.MaxUint64), f1: ptr(int32(2147483647)), F2: map[int]G2[string, ErrP]{30: G2[string, ErrP]{Val: ErrP{"m"}}, 1: G2[string, ErrP]{Key: "b", ByKey: map[string]ErrP{"a": ErrP{"m"}}}}, F3: S6{f1: JSONV{7}}}
}

func v10_2() S10 {
	return S10{F0: uint64(3), f1: ptr(int32(2147483647)), F2: map[int]G2[string, ErrP]{}}
}

func v10_3() S10 {
	return S10{F0: uint64(3), f1: (*int32)(nil), F2: map[int]G2[string, ErrP]{}, F3: S6{F0: int16(-32768), f1: JSONV{}}}
}

func v11_1() S11 {
	return S11{F0: netip.MustParseAddr("10.0.0.1"), F1: &ErrP{"m"}, f2: GobP{s: "g"}}
}

func v11_2() S11 {
	return S11{F0: netip.MustParseAddr("::1"), f2: GobP{}}
}

func v11_3() S11 {
	return S11{F0: netip.Addr{}, F1: nil, f2: GobP{}}
}

func v12_1() S12 {
	return S12{F0: map[Level]string{Level(2): string("plain"), Level(1): string("with \"quotes\""), Level(5): string("  spaced  ")}, F1: complex128(complex(1, -2)), f2: S1{F0: []Level{Level(0), Level(0), Level(-2)}, F1: JSONP{}, S0: ptr(S0{F0: uint32(4294967295), F1: uint16(65535), F2: uint16(65535), F4: map[int]uint(nil), F5: int16(300)})}, F4: map[uint8]time.Time{}}
}

func v12_2() S12 {
	return S12{F0: map[Level]string{Level(1): string("héllo ☃")}, f2: S1{F0: []Level{Level(3), Level(0)}, S0: ptr(S0{F0: uint32(9), F1: uint16(65535), F2: uint16(1), F3: [][3]TextV(nil), F5: int16(300)})}, F3: StrP{5}, F4: map[uint8]time.Time{200: time.Date(2024, 3, 5, 10, 30, 0, 0, time.UTC), 1: time.Date(1999, 12, 31, 23, 59, 59, 123456789, time.FixedZone("X", 3600))}}
}

func v12_3() S12 {
	return S12{F0: map[Level]string{Level(5): string("  spaced  "), Level(2): string("with \"quotes\""), Level(1): string("héllo ☃")}, F1: complex128(complex(1, -2)), f2: S1{F0: []Level{Level(3), Level(0)}, F1: JSONP{}}, F3: StrP{}, F4: map[uint8]time.Time{200: time.Time{}, 1: time.Unix(1700000000, 0).UTC()}}
}

func v13_1() S13 {
	return S13{F0: int8(5), S8: S8{F0: Blob{0, 255}, f1: []any(nil), F2: []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{Xs: []int{1, 2}}, struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{}, struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{Xs: []int{1, 2}}}}, F2: ErrP{}, F3: S1{F0: []Level{Level(0)}, F1: JSONP{8}, S0: ptr(S0{F0: uint32(9), F1: uint16(65535), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)})}}
}

func v13_2() S13 {
	return S13{F0: int8(5), S8: S8{F0: Blob{0, 255}, F2: []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{On: true}, struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{}, struct {
		On bool `xml:"on,attr"`
		Xs []int
	}{On: true}}}, F3: S1{F0: []Level{Level(0), Level(3), Level(-2)}, F1: JSONP{}}, F4: ptr(json.RawMessage(nil))}
}

func v13_3() S13 {
	return S13{F0: int8(127), S8: S8{F0: Blob("bytes"), f1: []any{[]any{float64(1), "x", nil}, map[string]any{"k": float64(2)}}, F2: []struct {
		On bool `xml:"on,attr"`
		Xs []int
	}(nil)}, F2: ErrP{}, F4: ptr(json.RawMessage(nil))}
}

func v14_1() S14 {
	return S14{F0: map[string]any{"k": float64(2)}, F1: uint8(0), f3: (*S1)(nil), F4: [][]json.RawMessage{[]json.RawMessage{json.RawMessage("17"), json.RawMessage("null")}}, F5: map[bool][3]string{true: [3]string{string("\xff\xfe"), string("line\nbreak")}}}
}

func v14_2() S14 {
	return S14{F0: ptr(StrP{9}), F1: uint8(65), F2: S4{F0: S1{F0: []Level{Level(0), Level(3), Level(0)}, F1: JSONP{}}, F1: int64(0), F2: true, F3: map[Level][]Tags{Level(5): []Tags(nil), Level(1): []Tags{Tags{"x", "y"}, Tags{"x", "y"}}}, F4: &StrP{5}}, f3: ptr(S1{F0: []Level{Level(0), Level(3), Level(0)}, S0: ptr(S0{F1: uint16(1), F2: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)})}), F4: [][]json.RawMessage{}, F5: map[bool][3]string{true: [3]string{string("123")}}}
}

func v14_3() S14 {
	return S14{F0: map[string]any{"k": float64(2)}, f3: (*S1)(nil), F4: [][]json.RawMessage{[]json.RawMessage{json.RawMessage(nil)}, []json.RawMessage{json.RawMessage(`{"raw":[1,2]}`)}, []json.RawMessage(nil)}, F5: map[bool][3]string(nil)}
}

func v15_1() S15 {
	return S15{F0: []StrV(nil), F1: int64(math.MinInt64), f2: G2[int, uint32]{Key: 1, Val: uint32(4294967295)}, F3: []ErrV(nil), F4: map[StrV]uint8(nil)}
}

func v15_2() S15 {
	return S15{F0: []StrV{StrV(4)}, F1: int64(0), f2: G2[int, uint32]{Key: 1, Val: uint32(9)}, F3: []ErrV{}, F4: map[StrV]uint8{StrV(1): uint8(65), StrV(2): uint8(0)}}
}

func v15_3() S15 {
	return S15{F0: []StrV{StrV(4)}, F1: int64(math.MinInt64), f2: G2[int, uint32]{Key: 1, Val: uint32(4294967295)}, F3: []ErrV{}}
}

func v16_1() S16 {
	return S16{f1: [2]S3{}, F2: [][]any{}}
}

func v16_2() S16 {
	return S16{F0: uint32(9), f1: [2]S3{}, F2: [][]any{[]any{}}}
}

func v16_3() S16 {
	return S16{F0: uint32(4294967295), f1: [2]S3{S3{F0: (*float32)(nil), F2: uint64(3)}}, F2: [][]any{[]any{int(7), TextV{1, 2}}, []any{true}, []any{map[string]any{"k": float64(2)}, "s", float64(1.5)}}}
}

func v17_1() S17 {
	return S17{F0: [][1]int{[1]int{int(42)}}, F1: ErrV{}}
}

func v17_2() S17 {
	return S17{F0: [][1]int{[1]int{int(42)}, [1]int{int(1 << 40)}, [1]int{}}}
}

func v17_3() S17 {
	return S17{F0: [][1]int{[1]int{}}, F1: ErrV{3}}
}

func v18_1() S18 {
	return S18{F0: [1]S10{}, F3: G2[string, S14]{Val: S14{F0: float64(1.5), F1: uint8(65), F2: S4{F0: S1{F0: []Level(nil), F1: JSONP{8}, S0: (*S0)(nil)}, F3: map[Level][]Tags(nil), F4: nil}, F4: [][]json.RawMessage(nil), F5: map[bool][3]string{false: [3]string{string("plain"), string("<tag>&amp"), string("<tag>&amp")}}}, ByKey: map[string]S14{"a": S14{F0: map[string]any{"k": float64(2)}, F1: uint8(255), F2: S4{F1: int64(9007199254740993), F2: []any{float64(1), "x", nil}, F3: map[Level][]Tags(nil), F4: time.Duration(3)}, f3: (*S1)(nil), F4: [][]json.RawMessage{[]json.RawMessage(nil)}}}}}
}

func v18_2() S18 {
	return S18{F0: [1]S10{S10{F0: uint64(math.MaxUint64), F2: map[int]G2[string, ErrP]{1: G2[string, ErrP]{Key: "b", Val: ErrP{}, ByKey: map[string]ErrP{"a": ErrP{}}}, -2: G2[string, ErrP]{Key: "b", Val: ErrP{"m"}}}, F3: S6{F0: int16(-32768), f1: JSONV{7}}}}, F1: StrP{5}, F2: []S5{S5{S4: ptr(S4{F0: S1{F0: []Level(nil), F1: JSONP{}, S0: (*S0)(nil)}, F1: int64(math.MinInt64), F2: int(7), F3: map[Level][]Tags(nil), F4: StrV(4)}), F2: uint16(65535), f3: ptr(S0{F1: uint16(65535), F2: uint16(65535), F3: [][3]TextV(nil), F4: map[int]uint(nil), F5: int16(300)}), f4: TextV{-5, 0}}, S5{S4: (*S4)(nil), F1: S1{F0: []Level(nil), F1: JSONP{8}, S0: ptr(S0{F0: uint32(9), F1: uint16(1), F2: uint16(65535), F3: [][3]TextV(nil), F5: int16(300)})}, F2: uint16(65535), f3: (*S0)(nil), f4: TextV{-5, 0}}, S5{S4: ptr(S4{F0: S1{F0: []Level(nil), F1: JSONP{8}, S0: (*S0)(nil)}, F1: int64(math.MinInt64), F2: true, F3: map[Level][]Tags(nil)}), F1: S1{F0: []Level(nil), F1: JSONP{8}}, F2: uint16(1)}}, F3: G2[string, S14]{Key: "b", ByKey: map[string]S14{"a": S14{F0: []any{float64(1), "x", nil}, F1: uint8(255), F2: S4{F0: S1{F0: []Level(nil), S0: (*S0)(nil)}, F1: int64(math.MinInt64), F2: nil, F3: map[Level][]Tags(nil), F4: time.Duration(3)}, f3: ptr(S1{F0: []Level(nil), F1: JSONP{8}}), F4: [][]json.RawMessage{[]json.RawMessage(nil)}, F5: map[bool][3]string{true: [3]string{string("\xff\xfe"), string("  spaced  "), string("<tag>&amp")}}}}}}
}

func v18_3() S18 {
	return S18{F0: [1]S10{}, F2: []S5(nil), F3: G2[string, S14]{Val: S14{F2: S4{F0: S1{F0: []Level(nil), F1: JSONP{8}, S0: (*S0)(nil)}, F2: nil, F4: StrV(4)}, F5: map[bool][3]string(nil)}}}
}

func v19_1() S19 {
	return S19{F0: [1]S12{S12{F0: map[Level]string{Level(2): string("<tag>&amp"), Level(5): string("<tag>&amp"), Level(1): string("")}, F1: complex128(complex(1, -2)), F3: StrP{}, F4: map[uint8]time.Time{200: time.Date(2024, 3, 5, 10, 30, 0, 0, time.UTC), 1: time.Unix(1700000000, 0).UTC()}}}, F1: ErrP{"m"}, F2: int(0), Next: &S19{F0: [1]S12{S12{F0: map[Level]string(nil), F1: complex128(complex(1, -2)), f2: S1{F0: []Level(nil), F1: JSONP{}, S0: (*S0)(nil)}}}, F1: ErrP{}, F2: int(0)}}
}

func v19_2() S19 {
	return S19{F0: [1]S12{}, F1: ErrP{}, F2: int(1 << 40), Next: &S19{F0: [1]S12{}, F1: ErrP{"m"}, F2: int(1 << 40)}}
}

func v19_3() S19 {
	return S19{F0: [1]S12{S12{F0: map[Level]string{Level(1): string("  spaced  "), Level(5): string("<tag>&amp")}, F1: complex128(complex(1, -2)), f2: S1{F0: []Level(nil), F1: JSONP{8}, S0: ptr(S0{F1: uint16(1), F2: uint16(1), F3: [][3]TextV(nil), F4: map[int]uint(nil)})}, F3: StrP{}, F4: map[uint8]time.Time{1: time.Time{}, 200: time.Date(2024, 3, 5, 10, 30, 0, 0, time.UTC)}}}, F2: int(0)}
}

func v20_1() S20 {
	return S20{F0: (*Name)(nil), F1: complex128(complex(1, -2)), F3: [1]float32{float32(0)}}
}

func v20_2() S20 {
	return S20{F0: ptr(Name("")), F1: complex128(complex(1, -2)), F2: netip.MustParseAddr("::1")}
}

func v20_3() S20 {
	return S20{F1: complex128(complex(1, -2)), F3: [1]float32{float32(0.1)}}
}

func v21_1() S21 {
	return S21{F0: float64(3), F1: []time.Time{time.Date(1999, 12, 31, 23, 59, 59, 123456789, time.FixedZone("X", 3600))}, F2: uint64(math.MaxUint64), F3: []ErrP{ErrP{}}, F4: []*int{(*int)(nil), ptr(int(0))}, Next: &S21{F0: float64(-0.25), F1: []time.Time{time.Time{}, time.Date(1999, 12, 31, 23, 59, 59, 123456789, time.FixedZone("X", 3600)), time.Date(2024, 3, 5, 10, 30, 0, 0, time.UTC)}, F2: uint64(math.MaxUint64), F3: []ErrP{}, F4: []*int{(*int)(nil), ptr(int(-1))}, F5: S11{F0: netip.Addr{}, f2: GobP{s: "g"}}}}
}

func v21_2() S21 {
	return S21{F0: float64(2.5), F1: []time.Time{time.Unix(1700000000, 0).UTC()}, F2: uint64(3), F3: []ErrP{ErrP{}, ErrP{"m"}}, F4: []*int{ptr(int(-9007199254740993))}, F5: S11{F0: netip.MustParseAddr("::1"), f2: GobP{s: "g"}}}
}

func v21_3() S21 {
	return S21{F0: float64(1e-7), F1: []time.Time{time.Date(1999, 12, 31, 23, 59, 59, 123456789, time.FixedZone("X", 3600))}, F2: uint64(3), F3: []ErrP{ErrP{"m"}, ErrP{}, ErrP{}}, F4: []*int{ptr(int(42))}, F5: S11{F0: netip.MustParseAddr("10.0.0.1"), F1: ErrV{3}, f2: GobP{s: "g"}}}
}

func v22_1() time.Duration {
	return time.Duration(-1)
}

func v22_2() time.Duration {
	return time.Duration(1500 * time.Millisecond)
}

func v22_3() time.Duration {
	return time.Duration(-1)
}

func v23_1() Dict {
	return Dict(nil)
}

func v23_2() Dict {
	return Dict{"k": 1, "j": 2}
}

func v23_3() Dict {
	return Dict{"k": 1, "j": 2}
}

func v24_1() *int {
	return ptr(int(42))
}

func v24_2() *int {
	return ptr(int(-1))
}

func v24_3() *int {
	return ptr(int(-1))
}

func v25_1() map[int][][2]JSONP {
	return map[int][][2]JSONP{30: [][2]JSONP{[2]JSONP{JSONP{}}}, -2: [][2]JSONP{[2]JSONP{}, [2]JSONP{JSONP{8}}, [2]JSONP{JSONP{}}}, 1: [][2]JSONP{[2]JSONP{JSONP{}}, [2]JSONP{}}}
}

func v25_2() map[int][][2]JSONP {
	return map[int][][2]JSONP(nil)
}

func v25_3() map[int][][2]JSONP {
	return map[int][][2]JSONP{-2: [][2]JSONP{[2]JSONP{JSONP{8}}}}
}

func v26_1() G1[bool] {
	return G1[bool]{V: bool(true), Vs: []bool{bool(false)}, M: map[string]bool{"k": bool(false)}, P: ptr(bool(false))}
}

func v26_2() G1[bool] {
	return G1[bool]{V: bool(false), Vs: []bool{bool(false)}}
}

func v26_3() G1[bool] {
	return G1[bool]{V: bool(true), Vs: []bool{bool(false)}, M: map[string]bool{"k": bool(true)}}
}

func v27_1() []S11 {
	return []S11{S11{F0: netip.MustParseAddr("10.0.0.1"), F1: nil, f2: GobP{s: "g"}}}
}

func v27_2() []S11 {
	return []S11(nil)
}

func v27_3() []S11 {
	return []S11{S11{F0: netip.Addr{}, F1: nil, f2: GobP{s: "g"}}, S11{F0: netip.MustParseAddr("10.0.0.1"), F1: errors.New("plain"), f2: GobP{}}, S11{F0: netip.MustParseAddr("::1"), F1: &ErrP{"m"}, f2: GobP{}}}
}

func v28_1() Small {
	return Small(-7)
}

func v28_2() Small {
	return Small(-7)
}

func v28_3() Small {
	return Small(0)
}

func v29_1() map[StrV]bool {
	return map[StrV]bool{StrV(2): bool(true)}
}

func v29_2() map[StrV]bool {
	return map[StrV]bool{}
}

func v29_3() map[StrV]bool {
	return map[StrV]bool{StrV(2): bool(false)}
}

func u00001() string {
	v := v0_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00002() string {
	b, err := json.MarshalIndent(v0_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00003() string {
	v := v0_1()
	b, _ := json.Marshal(&v)
	var x S0
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00004() string {
	src := v0_1()
	b, _ := json.Marshal(&src)
	x := v0_2()
	err := json.Unmarshal(b, &x)
	y := v0_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00005() string {
	b, _ := json.Marshal(v0_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S0
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S0
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S1
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00006() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S0
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00007() string {
	v := v0_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S0
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00008() string {
	b, _ := xml.Marshal(v0_1())
	x := v0_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S0
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00009() string {
	v := v0_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S0
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00010() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v0_1())
	e2 := enc.Encode(v0_2())
	e3 := enc.Encode([]S0{v0_3()})
	dec := gob.NewDecoder(&buf)
	var a S0
	d1 := dec.Decode(&a)
	b := v0_3()
	d2 := dec.Decode(&b)
	var c []S0
	d3 := dec.Decode(&c)
	var z S0
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00011() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{.F0}}{{if .F0}}+{{end}}{{printf \"%5v\" .F0}}][F1={{.F1}}{{if .F1}}+{{end}}{{printf \"%5v\" .F1}}][F2={{.F2}}{{if .F2}}+{{end}}{{printf \"%5v\" .F2}}][F3#{{len .F3}}{{range $k, $e := .F3}}<{{$k}}={{dump $e}}>{{end}}][F4#{{len .F4}}{{range $k, $e := .F4}}<{{$k}}={{dump $e}}>{{end}}][F5={{.F5}}{{if .F5}}+{{end}}{{printf \"%5v\" .F5}}]")
	if err != nil {
		return err.Error()
	}
	v := v0_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00012() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v0_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00013() string {
	return fmt.Sprintf("%v", v0_1())
}

func u00014() string {
	return fmt.Sprintf("%+v", v0_1())
}

func u00015() string {
	return fmt.Sprintf("%#v", v0_1())
}

func u00017() string {
	v := v0_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S0{v}, map[string]S0{}, func(S0) *S0 { return nil })
}

func u00018() string {
	v := v0_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00019() string {
	v := v0_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00020() string {
	a, b := v0_1(), v0_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v0_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S0{a}, []S0{b}), reflect.DeepEqual(map[string]S0{"k": a}, map[string]S0{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00021() string {
	t := reflect.TypeFor[S0]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v0_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00022() string {
	v := v0_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00023() string {
	xs := []S0{v0_1(), v0_2(), v0_3(), v0_1()}
	key := func(v S0) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S0{v0_3(), v0_1(), v0_2(), v0_1()}
	slices.SortFunc(ys, func(a, b S0) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v0_2(), func(a, b S0) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S0) int { return cmp.Compare(key(a), key(b)) }))
}

func u00024() string {
	m := map[string]S0{"b": v0_1(), "a": v0_2(), "c": v0_3()}
	ml := map[Level]S0{2: v0_1(), 1: v0_2()}
	mp := map[int]*S0{3: ptr(v0_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S0
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00026() string {
	g := G1[S0]{V: v0_1(), Vs: []S0{v0_2(), v0_3()}, M: map[string]S0{"k": v0_2()}, P: ptr(v0_3())}
	b, err := json.Marshal(g)
	var back G1[S0]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S0]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00027() string {
	v := v1_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00028() string {
	b, err := json.MarshalIndent(v1_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00029() string {
	v := v1_1()
	b, _ := json.Marshal(&v)
	var x S1
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00030() string {
	src := v1_1()
	b, _ := json.Marshal(&src)
	x := v1_2()
	err := json.Unmarshal(b, &x)
	y := v1_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00031() string {
	b, _ := json.Marshal(v1_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S1
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S1
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S20
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00032() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S1
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00033() string {
	v := v1_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S1
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00034() string {
	b, _ := xml.Marshal(v1_1())
	x := v1_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S1
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00035() string {
	v := v1_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S1
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00036() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v1_1())
	e2 := enc.Encode(v1_2())
	e3 := enc.Encode([]S1{v1_3()})
	dec := gob.NewDecoder(&buf)
	var a S1
	d1 := dec.Decode(&a)
	b := v1_3()
	d2 := dec.Decode(&b)
	var c []S1
	d3 := dec.Decode(&c)
	var z S1
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00037() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F1={{dump .F1}}]")
	if err != nil {
		return err.Error()
	}
	v := v1_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00039() string {
	return fmt.Sprintf("%v", v1_1())
}

func u00040() string {
	return fmt.Sprintf("%+v", v1_1())
}

func u00041() string {
	return fmt.Sprintf("%#v", v1_1())
}

func u00043() string {
	v := v1_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S1{v}, map[string]S1{}, func(S1) *S1 { return nil })
}

func u00045() string {
	v := v1_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00046() string {
	a, b := v1_1(), v1_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v1_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S1{a}, []S1{b}), reflect.DeepEqual(map[string]S1{"k": a}, map[string]S1{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00047() string {
	t := reflect.TypeFor[S1]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v1_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00048() string {
	v := v1_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00049() string {
	xs := []S1{v1_1(), v1_2(), v1_3(), v1_1()}
	key := func(v S1) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S1{v1_3(), v1_1(), v1_2(), v1_1()}
	slices.SortFunc(ys, func(a, b S1) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v1_2(), func(a, b S1) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S1) int { return cmp.Compare(key(a), key(b)) }))
}

func u00050() string {
	m := map[string]S1{"b": v1_1(), "a": v1_2(), "c": v1_3()}
	ml := map[Level]S1{2: v1_1(), 1: v1_2()}
	mp := map[int]*S1{3: ptr(v1_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S1
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00052() string {
	g := G1[S1]{V: v1_1(), Vs: []S1{v1_2(), v1_3()}, M: map[string]S1{"k": v1_2()}, P: ptr(v1_3())}
	b, err := json.Marshal(g)
	var back G1[S1]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S1]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00053() string {
	v := v2_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00054() string {
	b, err := json.MarshalIndent(v2_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00055() string {
	v := v2_1()
	b, _ := json.Marshal(&v)
	var x S2
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00056() string {
	src := v2_1()
	b, _ := json.Marshal(&src)
	x := v2_2()
	err := json.Unmarshal(b, &x)
	y := v2_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00057() string {
	b, _ := json.Marshal(v2_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S2
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S2
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S14
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00058() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S2
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00059() string {
	v := v2_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S2
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00060() string {
	b, _ := xml.Marshal(v2_1())
	x := v2_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S2
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00061() string {
	v := v2_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S2
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00062() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v2_1())
	e2 := enc.Encode(v2_2())
	e3 := enc.Encode([]S2{v2_3()})
	dec := gob.NewDecoder(&buf)
	var a S2
	d1 := dec.Decode(&a)
	b := v2_3()
	d2 := dec.Decode(&b)
	var c []S2
	d3 := dec.Decode(&c)
	var z S2
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00063() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F2#{{len .F2}}{{range $k, $e := .F2}}<{{$k}}={{dump $e}}>{{end}}][F3={{dump .F3}}]")
	if err != nil {
		return err.Error()
	}
	v := v2_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00069() string {
	v := v2_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S2{v}, map[string]S2{}, func(S2) *S2 { return nil })
}

func u00072() string {
	a, b := v2_1(), v2_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v2_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S2{a}, []S2{b}), reflect.DeepEqual(map[string]S2{"k": a}, map[string]S2{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00073() string {
	t := reflect.TypeFor[S2]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v2_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00074() string {
	v := v2_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00075() string {
	xs := []S2{v2_1(), v2_2(), v2_3(), v2_1()}
	key := func(v S2) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S2{v2_3(), v2_1(), v2_2(), v2_1()}
	slices.SortFunc(ys, func(a, b S2) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v2_2(), func(a, b S2) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S2) int { return cmp.Compare(key(a), key(b)) }))
}

func u00076() string {
	m := map[string]S2{"b": v2_1(), "a": v2_2(), "c": v2_3()}
	ml := map[Level]S2{2: v2_1(), 1: v2_2()}
	mp := map[int]*S2{3: ptr(v2_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S2
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00078() string {
	g := G1[S2]{V: v2_1(), Vs: []S2{v2_2(), v2_3()}, M: map[string]S2{"k": v2_2()}, P: ptr(v2_3())}
	b, err := json.Marshal(g)
	var back G1[S2]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S2]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00079() string {
	v := v3_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00080() string {
	b, err := json.MarshalIndent(v3_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00081() string {
	v := v3_1()
	b, _ := json.Marshal(&v)
	var x S3
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00082() string {
	src := v3_1()
	b, _ := json.Marshal(&src)
	x := v3_2()
	err := json.Unmarshal(b, &x)
	y := v3_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00083() string {
	b, _ := json.Marshal(v3_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S3
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S3
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S16
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00084() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S3
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00085() string {
	v := v3_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S3
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00086() string {
	b, _ := xml.Marshal(v3_1())
	x := v3_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S3
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00087() string {
	v := v3_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S3
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00088() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v3_1())
	e2 := enc.Encode(v3_2())
	e3 := enc.Encode([]S3{v3_3()})
	dec := gob.NewDecoder(&buf)
	var a S3
	d1 := dec.Decode(&a)
	b := v3_3()
	d2 := dec.Decode(&b)
	var c []S3
	d3 := dec.Decode(&c)
	var z S3
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00089() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0{{with .F0}}={{dump .}}{{else}}nil{{end}}][F1={{dump .F1}}][F2={{.F2}}{{if .F2}}+{{end}}{{printf \"%5v\" .F2}}]")
	if err != nil {
		return err.Error()
	}
	v := v3_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00095() string {
	v := v3_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S3{v}, map[string]S3{}, func(S3) *S3 { return nil })
}

func u00098() string {
	a, b := v3_1(), v3_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v3_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S3{a}, []S3{b}), reflect.DeepEqual(map[string]S3{"k": a}, map[string]S3{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00099() string {
	t := reflect.TypeFor[S3]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v3_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00100() string {
	v := v3_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00101() string {
	xs := []S3{v3_1(), v3_2(), v3_3(), v3_1()}
	key := func(v S3) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S3{v3_3(), v3_1(), v3_2(), v3_1()}
	slices.SortFunc(ys, func(a, b S3) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v3_2(), func(a, b S3) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S3) int { return cmp.Compare(key(a), key(b)) }))
}

func u00102() string {
	m := map[string]S3{"b": v3_1(), "a": v3_2(), "c": v3_3()}
	ml := map[Level]S3{2: v3_1(), 1: v3_2()}
	mp := map[int]*S3{3: ptr(v3_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S3
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00104() string {
	g := G1[S3]{V: v3_1(), Vs: []S3{v3_2(), v3_3()}, M: map[string]S3{"k": v3_2()}, P: ptr(v3_3())}
	b, err := json.Marshal(g)
	var back G1[S3]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S3]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00105() string {
	v := v4_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00106() string {
	b, err := json.MarshalIndent(v4_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00107() string {
	v := v4_1()
	b, _ := json.Marshal(&v)
	var x S4
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00108() string {
	src := v4_1()
	b, _ := json.Marshal(&src)
	x := v4_2()
	err := json.Unmarshal(b, &x)
	y := v4_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00109() string {
	b, _ := json.Marshal(v4_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S4
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S4
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S3
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00110() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S4
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00111() string {
	v := v4_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S4
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00112() string {
	b, _ := xml.Marshal(v4_1())
	x := v4_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S4
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00113() string {
	v := v4_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S4
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00114() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v4_1())
	e2 := enc.Encode(v4_2())
	e3 := enc.Encode([]S4{v4_3()})
	dec := gob.NewDecoder(&buf)
	var a S4
	d1 := dec.Decode(&a)
	b := v4_3()
	d2 := dec.Decode(&b)
	var c []S4
	d3 := dec.Decode(&c)
	var z S4
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00115() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{dump .F0}}][F1={{.F1}}{{if .F1}}+{{end}}{{printf \"%5v\" .F1}}][F2={{dump .F2}}][F3#{{len .F3}}{{range $k, $e := .F3}}<{{$k}}={{dump $e}}>{{end}}][F4={{dump .F4}}]")
	if err != nil {
		return err.Error()
	}
	v := v4_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00116() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v4_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00117() string {
	return fmt.Sprintf("%v", v4_1())
}

func u00118() string {
	return fmt.Sprintf("%+v", v4_1())
}

func u00121() string {
	v := v4_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S4{v}, map[string]S4{}, func(S4) *S4 { return nil })
}

func u00122() string {
	v := v4_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00124() string {
	a, b := v4_1(), v4_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v4_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S4{a}, []S4{b}), reflect.DeepEqual(map[string]S4{"k": a}, map[string]S4{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00125() string {
	t := reflect.TypeFor[S4]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v4_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00126() string {
	v := v4_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00127() string {
	xs := []S4{v4_1(), v4_2(), v4_3(), v4_1()}
	key := func(v S4) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S4{v4_3(), v4_1(), v4_2(), v4_1()}
	slices.SortFunc(ys, func(a, b S4) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v4_2(), func(a, b S4) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S4) int { return cmp.Compare(key(a), key(b)) }))
}

func u00128() string {
	m := map[string]S4{"b": v4_1(), "a": v4_2(), "c": v4_3()}
	ml := map[Level]S4{2: v4_1(), 1: v4_2()}
	mp := map[int]*S4{3: ptr(v4_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S4
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00130() string {
	g := G1[S4]{V: v4_1(), Vs: []S4{v4_2(), v4_3()}, M: map[string]S4{"k": v4_2()}, P: ptr(v4_3())}
	b, err := json.Marshal(g)
	var back G1[S4]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S4]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00131() string {
	v := v5_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00132() string {
	b, err := json.MarshalIndent(v5_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00133() string {
	v := v5_1()
	b, _ := json.Marshal(&v)
	var x S5
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00134() string {
	src := v5_1()
	b, _ := json.Marshal(&src)
	x := v5_2()
	err := json.Unmarshal(b, &x)
	y := v5_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00135() string {
	b, _ := json.Marshal(v5_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S5
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S5
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S20
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00136() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"b\":{\"x\":1}}", "{\"b\":\"s\"}", "{\"b\":123456789012345678901234567890}", "{\"b\":[true]}", "{\"b\":null}", "{\"b\":-1.5}", "[{\"b\":1}]", "{\"b\":1}x"} {
		var x S5
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00137() string {
	v := v5_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S5
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00138() string {
	b, _ := xml.Marshal(v5_1())
	x := v5_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><b>zz</b></a>", "<a b=\"q\"><b>1</b><b>2</b></a>", "<a>&bogus;</a>"} {
		var y S5
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00139() string {
	v := v5_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S5
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00140() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v5_1())
	e2 := enc.Encode(v5_2())
	e3 := enc.Encode([]S5{v5_3()})
	dec := gob.NewDecoder(&buf)
	var a S5
	d1 := dec.Decode(&a)
	b := v5_3()
	d2 := dec.Decode(&b)
	var c []S5
	d3 := dec.Decode(&c)
	var z S5
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00141() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F1={{dump .F1}}][F2={{.F2}}{{if .F2}}+{{end}}{{printf \"%5v\" .F2}}]")
	if err != nil {
		return err.Error()
	}
	v := v5_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00142() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v5_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00143() string {
	return fmt.Sprintf("%v", v5_1())
}

func u00144() string {
	return fmt.Sprintf("%+v", v5_1())
}

func u00147() string {
	v := v5_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S5{v}, map[string]S5{}, func(S5) *S5 { return nil })
}

func u00150() string {
	a, b := v5_1(), v5_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v5_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S5{a}, []S5{b}), reflect.DeepEqual(map[string]S5{"k": a}, map[string]S5{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00151() string {
	t := reflect.TypeFor[S5]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v5_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00152() string {
	v := v5_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00153() string {
	xs := []S5{v5_1(), v5_2(), v5_3(), v5_1()}
	key := func(v S5) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S5{v5_3(), v5_1(), v5_2(), v5_1()}
	slices.SortFunc(ys, func(a, b S5) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v5_2(), func(a, b S5) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S5) int { return cmp.Compare(key(a), key(b)) }))
}

func u00154() string {
	m := map[string]S5{"b": v5_1(), "a": v5_2(), "c": v5_3()}
	ml := map[Level]S5{2: v5_1(), 1: v5_2()}
	mp := map[int]*S5{3: ptr(v5_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S5
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00156() string {
	g := G1[S5]{V: v5_1(), Vs: []S5{v5_2(), v5_3()}, M: map[string]S5{"k": v5_2()}, P: ptr(v5_3())}
	b, err := json.Marshal(g)
	var back G1[S5]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S5]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00157() string {
	v := v6_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00158() string {
	b, err := json.MarshalIndent(v6_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00159() string {
	v := v6_1()
	b, _ := json.Marshal(&v)
	var x S6
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00160() string {
	src := v6_1()
	b, _ := json.Marshal(&src)
	x := v6_2()
	err := json.Unmarshal(b, &x)
	y := v6_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00161() string {
	b, _ := json.Marshal(v6_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S6
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S6
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S20
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00162() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"Name\":{\"x\":1}}", "{\"Name\":\"s\"}", "{\"Name\":123456789012345678901234567890}", "{\"Name\":[true]}", "{\"Name\":null}", "{\"Name\":-1.5}", "[{\"Name\":1}]", "{\"Name\":1}x"} {
		var x S6
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00163() string {
	v := v6_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S6
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00164() string {
	b, _ := xml.Marshal(v6_1())
	x := v6_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><Name>zz</Name></a>", "<a Name=\"q\"><Name>1</Name><Name>2</Name></a>", "<a>&bogus;</a>"} {
		var y S6
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00165() string {
	v := v6_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S6
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00166() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v6_1())
	e2 := enc.Encode(v6_2())
	e3 := enc.Encode([]S6{v6_3()})
	dec := gob.NewDecoder(&buf)
	var a S6
	d1 := dec.Decode(&a)
	b := v6_3()
	d2 := dec.Decode(&b)
	var c []S6
	d3 := dec.Decode(&c)
	var z S6
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00167() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{.F0}}{{if .F0}}+{{end}}{{printf \"%5v\" .F0}}]")
	if err != nil {
		return err.Error()
	}
	v := v6_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00168() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v6_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00169() string {
	return fmt.Sprintf("%v", v6_1())
}

func u00170() string {
	return fmt.Sprintf("%+v", v6_1())
}

func u00171() string {
	return fmt.Sprintf("%#v", v6_1())
}

func u00172() string {
	return fmt.Sprintf("%#v|%#v|%#v", []S6{v6_2()}, map[string]S6{"k": v6_3()}, struct{ P *S6 }{})
}

func u00173() string {
	v := v6_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S6{v}, map[string]S6{}, func(S6) *S6 { return nil })
}

func u00174() string {
	v := v6_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00175() string {
	v := v6_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00176() string {
	a, b := v6_1(), v6_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v6_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S6{a}, []S6{b}), reflect.DeepEqual(map[string]S6{"k": a}, map[string]S6{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00177() string {
	t := reflect.TypeFor[S6]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v6_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00178() string {
	v := v6_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00179() string {
	xs := []S6{v6_1(), v6_2(), v6_3(), v6_1()}
	key := func(v S6) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S6{v6_3(), v6_1(), v6_2(), v6_1()}
	slices.SortFunc(ys, func(a, b S6) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v6_2(), func(a, b S6) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S6) int { return cmp.Compare(key(a), key(b)) }))
}

func u00180() string {
	m := map[string]S6{"b": v6_1(), "a": v6_2(), "c": v6_3()}
	ml := map[Level]S6{2: v6_1(), 1: v6_2()}
	mp := map[int]*S6{3: ptr(v6_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S6
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00181() string {
	m := map[S6]int{}
	m[v6_1()]++
	m[v6_2()] += 10
	m[v6_1()]++
	a, b := v6_1(), v6_1()
	return fmt.Sprint(len(m), m[a], a == b, a == v6_2(), any(a) == any(b), dump(m))
}

func u00182() string {
	g := G1[S6]{V: v6_1(), Vs: []S6{v6_2(), v6_3()}, M: map[string]S6{"k": v6_2()}, P: ptr(v6_3())}
	b, err := json.Marshal(g)
	var back G1[S6]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S6]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00183() string {
	v := v7_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00184() string {
	b, err := json.MarshalIndent(v7_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00185() string {
	v := v7_1()
	b, _ := json.Marshal(&v)
	var x S7
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00186() string {
	src := v7_1()
	b, _ := json.Marshal(&src)
	x := v7_2()
	err := json.Unmarshal(b, &x)
	y := v7_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00187() string {
	b, _ := json.Marshal(v7_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S7
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S7
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S18
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00188() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"Name\":{\"x\":1}}", "{\"Name\":\"s\"}", "{\"Name\":123456789012345678901234567890}", "{\"Name\":[true]}", "{\"Name\":null}", "{\"Name\":-1.5}", "[{\"Name\":1}]", "{\"Name\":1}x"} {
		var x S7
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00189() string {
	v := v7_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S7
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00190() string {
	b, _ := xml.Marshal(v7_1())
	x := v7_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><Name>zz</Name></a>", "<a Name=\"q\"><Name>1</Name><Name>2</Name></a>", "<a>&bogus;</a>"} {
		var y S7
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00191() string {
	v := v7_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S7
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00192() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v7_1())
	e2 := enc.Encode(v7_2())
	e3 := enc.Encode([]S7{v7_3()})
	dec := gob.NewDecoder(&buf)
	var a S7
	d1 := dec.Decode(&a)
	b := v7_3()
	d2 := dec.Decode(&b)
	var c []S7
	d3 := dec.Decode(&c)
	var z S7
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00193() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{dump .F0}}][F1={{dump .F1}}][F2={{dump .F2}}][F3={{dump .F3}}][F4={{dump .F4}}][F5{{with .F5}}={{dump .}}{{else}}nil{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v7_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00195() string {
	return fmt.Sprintf("%v", v7_1())
}

func u00196() string {
	return fmt.Sprintf("%+v", v7_1())
}

func u00197() string {
	return fmt.Sprintf("%#v", v7_1())
}

func u00199() string {
	v := v7_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S7{v}, map[string]S7{}, func(S7) *S7 { return nil })
}

func u00202() string {
	a, b := v7_1(), v7_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v7_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S7{a}, []S7{b}), reflect.DeepEqual(map[string]S7{"k": a}, map[string]S7{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00203() string {
	t := reflect.TypeFor[S7]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v7_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00204() string {
	v := v7_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00205() string {
	xs := []S7{v7_1(), v7_2(), v7_3(), v7_1()}
	key := func(v S7) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S7{v7_3(), v7_1(), v7_2(), v7_1()}
	slices.SortFunc(ys, func(a, b S7) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v7_2(), func(a, b S7) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S7) int { return cmp.Compare(key(a), key(b)) }))
}

func u00206() string {
	m := map[string]S7{"b": v7_1(), "a": v7_2(), "c": v7_3()}
	ml := map[Level]S7{2: v7_1(), 1: v7_2()}
	mp := map[int]*S7{3: ptr(v7_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S7
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00208() string {
	g := G1[S7]{V: v7_1(), Vs: []S7{v7_2(), v7_3()}, M: map[string]S7{"k": v7_2()}, P: ptr(v7_3())}
	b, err := json.Marshal(g)
	var back G1[S7]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S7]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00209() string {
	v := v8_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00210() string {
	b, err := json.MarshalIndent(v8_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00211() string {
	v := v8_1()
	b, _ := json.Marshal(&v)
	var x S8
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00212() string {
	src := v8_1()
	b, _ := json.Marshal(&src)
	x := v8_2()
	err := json.Unmarshal(b, &x)
	y := v8_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00213() string {
	b, _ := json.Marshal(v8_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S8
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S8
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S4
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00214() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S8
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00215() string {
	v := v8_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S8
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00216() string {
	b, _ := xml.Marshal(v8_1())
	x := v8_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S8
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00217() string {
	v := v8_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S8
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00218() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v8_1())
	e2 := enc.Encode(v8_2())
	e3 := enc.Encode([]S8{v8_3()})
	dec := gob.NewDecoder(&buf)
	var a S8
	d1 := dec.Decode(&a)
	b := v8_3()
	d2 := dec.Decode(&b)
	var c []S8
	d3 := dec.Decode(&c)
	var z S8
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00219() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{dump .F0}}][F2#{{len .F2}}{{range $k, $e := .F2}}<{{$k}}={{dump $e}}>{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v8_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00220() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v8_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00221() string {
	return fmt.Sprintf("%v", v8_1())
}

func u00222() string {
	return fmt.Sprintf("%+v", v8_1())
}

func u00223() string {
	return fmt.Sprintf("%#v", v8_1())
}

func u00225() string {
	v := v8_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S8{v}, map[string]S8{}, func(S8) *S8 { return nil })
}

func u00226() string {
	v := v8_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00228() string {
	a, b := v8_1(), v8_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v8_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S8{a}, []S8{b}), reflect.DeepEqual(map[string]S8{"k": a}, map[string]S8{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00229() string {
	t := reflect.TypeFor[S8]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v8_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00230() string {
	v := v8_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00231() string {
	xs := []S8{v8_1(), v8_2(), v8_3(), v8_1()}
	key := func(v S8) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S8{v8_3(), v8_1(), v8_2(), v8_1()}
	slices.SortFunc(ys, func(a, b S8) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v8_2(), func(a, b S8) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S8) int { return cmp.Compare(key(a), key(b)) }))
}

func u00232() string {
	m := map[string]S8{"b": v8_1(), "a": v8_2(), "c": v8_3()}
	ml := map[Level]S8{2: v8_1(), 1: v8_2()}
	mp := map[int]*S8{3: ptr(v8_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S8
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00234() string {
	g := G1[S8]{V: v8_1(), Vs: []S8{v8_2(), v8_3()}, M: map[string]S8{"k": v8_2()}, P: ptr(v8_3())}
	b, err := json.Marshal(g)
	var back G1[S8]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S8]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00235() string {
	v := v9_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00236() string {
	b, err := json.MarshalIndent(v9_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00237() string {
	v := v9_1()
	b, _ := json.Marshal(&v)
	var x S9
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00238() string {
	src := v9_1()
	b, _ := json.Marshal(&src)
	x := v9_2()
	err := json.Unmarshal(b, &x)
	y := v9_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00239() string {
	b, _ := json.Marshal(v9_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S9
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S9
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S3
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00240() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"v\":{\"x\":1}}", "{\"v\":\"s\"}", "{\"v\":123456789012345678901234567890}", "{\"v\":[true]}", "{\"v\":null}", "{\"v\":-1.5}", "[{\"v\":1}]", "{\"v\":1}x"} {
		var x S9
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00241() string {
	v := v9_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S9
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00242() string {
	b, _ := xml.Marshal(v9_1())
	x := v9_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><v>zz</v></a>", "<a v=\"q\"><v>1</v><v>2</v></a>", "<a>&bogus;</a>"} {
		var y S9
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00243() string {
	v := v9_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S9
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00244() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v9_1())
	e2 := enc.Encode(v9_2())
	e3 := enc.Encode([]S9{v9_3()})
	dec := gob.NewDecoder(&buf)
	var a S9
	d1 := dec.Decode(&a)
	b := v9_3()
	d2 := dec.Decode(&b)
	var c []S9
	d3 := dec.Decode(&c)
	var z S9
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00245() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{dump .F0}}][F1={{dump .F1}}][F2{{with .F2}}={{dump .}}{{else}}nil{{end}}][F3={{dump .F3}}]")
	if err != nil {
		return err.Error()
	}
	v := v9_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00246() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v9_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00247() string {
	return fmt.Sprintf("%v", v9_1())
}

func u00248() string {
	return fmt.Sprintf("%+v", v9_1())
}

func u00249() string {
	return fmt.Sprintf("%#v", v9_1())
}

func u00250() string {
	return fmt.Sprintf("%#v|%#v|%#v", []S9{v9_2()}, map[string]S9{"k": v9_3()}, struct{ P *S9 }{})
}

func u00251() string {
	v := v9_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S9{v}, map[string]S9{}, func(S9) *S9 { return nil })
}

func u00252() string {
	v := v9_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00254() string {
	a, b := v9_1(), v9_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v9_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S9{a}, []S9{b}), reflect.DeepEqual(map[string]S9{"k": a}, map[string]S9{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00255() string {
	t := reflect.TypeFor[S9]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v9_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00256() string {
	v := v9_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00257() string {
	xs := []S9{v9_1(), v9_2(), v9_3(), v9_1()}
	key := func(v S9) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S9{v9_3(), v9_1(), v9_2(), v9_1()}
	slices.SortFunc(ys, func(a, b S9) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v9_2(), func(a, b S9) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S9) int { return cmp.Compare(key(a), key(b)) }))
}

func u00258() string {
	m := map[string]S9{"b": v9_1(), "a": v9_2(), "c": v9_3()}
	ml := map[Level]S9{2: v9_1(), 1: v9_2()}
	mp := map[int]*S9{3: ptr(v9_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S9
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00260() string {
	g := G1[S9]{V: v9_1(), Vs: []S9{v9_2(), v9_3()}, M: map[string]S9{"k": v9_2()}, P: ptr(v9_3())}
	b, err := json.Marshal(g)
	var back G1[S9]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S9]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00261() string {
	v := v10_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00262() string {
	b, err := json.MarshalIndent(v10_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00263() string {
	v := v10_1()
	b, _ := json.Marshal(&v)
	var x S10
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00264() string {
	src := v10_1()
	b, _ := json.Marshal(&src)
	x := v10_2()
	err := json.Unmarshal(b, &x)
	y := v10_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00265() string {
	b, _ := json.Marshal(v10_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S10
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S10
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S7
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00266() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"f0\":{\"x\":1}}", "{\"f0\":\"s\"}", "{\"f0\":123456789012345678901234567890}", "{\"f0\":[true]}", "{\"f0\":null}", "{\"f0\":-1.5}", "[{\"f0\":1}]", "{\"f0\":1}x"} {
		var x S10
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00267() string {
	v := v10_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S10
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00268() string {
	b, _ := xml.Marshal(v10_1())
	x := v10_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><f0>zz</f0></a>", "<a f0=\"q\"><f0>1</f0><f0>2</f0></a>", "<a>&bogus;</a>"} {
		var y S10
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00269() string {
	v := v10_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S10
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00270() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v10_1())
	e2 := enc.Encode(v10_2())
	e3 := enc.Encode([]S10{v10_3()})
	dec := gob.NewDecoder(&buf)
	var a S10
	d1 := dec.Decode(&a)
	b := v10_3()
	d2 := dec.Decode(&b)
	var c []S10
	d3 := dec.Decode(&c)
	var z S10
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00271() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{.F0}}{{if .F0}}+{{end}}{{printf \"%5v\" .F0}}][F2#{{len .F2}}{{range $k, $e := .F2}}<{{$k}}={{dump $e}}>{{end}}][F3={{dump .F3}}]")
	if err != nil {
		return err.Error()
	}
	v := v10_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00277() string {
	v := v10_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S10{v}, map[string]S10{}, func(S10) *S10 { return nil })
}

func u00279() string {
	v := v10_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00280() string {
	a, b := v10_1(), v10_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v10_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S10{a}, []S10{b}), reflect.DeepEqual(map[string]S10{"k": a}, map[string]S10{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00281() string {
	t := reflect.TypeFor[S10]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v10_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00282() string {
	v := v10_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00283() string {
	xs := []S10{v10_1(), v10_2(), v10_3(), v10_1()}
	key := func(v S10) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S10{v10_3(), v10_1(), v10_2(), v10_1()}
	slices.SortFunc(ys, func(a, b S10) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v10_2(), func(a, b S10) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S10) int { return cmp.Compare(key(a), key(b)) }))
}

func u00284() string {
	m := map[string]S10{"b": v10_1(), "a": v10_2(), "c": v10_3()}
	ml := map[Level]S10{2: v10_1(), 1: v10_2()}
	mp := map[int]*S10{3: ptr(v10_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S10
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00286() string {
	g := G1[S10]{V: v10_1(), Vs: []S10{v10_2(), v10_3()}, M: map[string]S10{"k": v10_2()}, P: ptr(v10_3())}
	b, err := json.Marshal(g)
	var back G1[S10]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S10]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00287() string {
	v := v11_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00288() string {
	b, err := json.MarshalIndent(v11_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00289() string {
	v := v11_1()
	b, _ := json.Marshal(&v)
	var x S11
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00290() string {
	src := v11_1()
	b, _ := json.Marshal(&src)
	x := v11_2()
	err := json.Unmarshal(b, &x)
	y := v11_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00291() string {
	b, _ := json.Marshal(v11_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S11
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S11
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S4
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00292() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"ключ\":{\"x\":1}}", "{\"ключ\":\"s\"}", "{\"ключ\":123456789012345678901234567890}", "{\"ключ\":[true]}", "{\"ключ\":null}", "{\"ключ\":-1.5}", "[{\"ключ\":1}]", "{\"ключ\":1}x"} {
		var x S11
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00293() string {
	v := v11_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S11
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00294() string {
	b, _ := xml.Marshal(v11_1())
	x := v11_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><ключ>zz</ключ></a>", "<a ключ=\"q\"><ключ>1</ключ><ключ>2</ключ></a>", "<a>&bogus;</a>"} {
		var y S11
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00295() string {
	v := v11_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S11
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00296() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v11_1())
	e2 := enc.Encode(v11_2())
	e3 := enc.Encode([]S11{v11_3()})
	dec := gob.NewDecoder(&buf)
	var a S11
	d1 := dec.Decode(&a)
	b := v11_3()
	d2 := dec.Decode(&b)
	var c []S11
	d3 := dec.Decode(&c)
	var z S11
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00297() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{dump .F0}}]{{.F0.IsValid}}[F1={{dump .F1}}]")
	if err != nil {
		return err.Error()
	}
	v := v11_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00298() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v11_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00299() string {
	return fmt.Sprintf("%v", v11_1())
}

func u00300() string {
	return fmt.Sprintf("%+v", v11_1())
}

func u00303() string {
	v := v11_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S11{v}, map[string]S11{}, func(S11) *S11 { return nil })
}

func u00306() string {
	a, b := v11_1(), v11_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v11_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S11{a}, []S11{b}), reflect.DeepEqual(map[string]S11{"k": a}, map[string]S11{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00307() string {
	t := reflect.TypeFor[S11]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v11_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00308() string {
	v := v11_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00309() string {
	xs := []S11{v11_1(), v11_2(), v11_3(), v11_1()}
	key := func(v S11) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S11{v11_3(), v11_1(), v11_2(), v11_1()}
	slices.SortFunc(ys, func(a, b S11) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v11_2(), func(a, b S11) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S11) int { return cmp.Compare(key(a), key(b)) }))
}

func u00310() string {
	m := map[string]S11{"b": v11_1(), "a": v11_2(), "c": v11_3()}
	ml := map[Level]S11{2: v11_1(), 1: v11_2()}
	mp := map[int]*S11{3: ptr(v11_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S11
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00311() string {
	m := map[S11]int{}
	m[v11_1()]++
	m[v11_2()] += 10
	m[v11_1()]++
	a, b := v11_1(), v11_1()
	return fmt.Sprint(len(m), m[a], a == b, a == v11_2(), any(a) == any(b), dump(m))
}

func u00312() string {
	g := G1[S11]{V: v11_1(), Vs: []S11{v11_2(), v11_3()}, M: map[string]S11{"k": v11_2()}, P: ptr(v11_3())}
	b, err := json.Marshal(g)
	var back G1[S11]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S11]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00313() string {
	v := v12_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00314() string {
	b, err := json.MarshalIndent(v12_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00315() string {
	v := v12_1()
	b, _ := json.Marshal(&v)
	var x S12
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00316() string {
	src := v12_1()
	b, _ := json.Marshal(&src)
	x := v12_2()
	err := json.Unmarshal(b, &x)
	y := v12_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00317() string {
	b, _ := json.Marshal(v12_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S12
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S12
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S16
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00318() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S12
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00319() string {
	v := v12_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S12
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00320() string {
	b, _ := xml.Marshal(v12_1())
	x := v12_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S12
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00321() string {
	v := v12_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S12
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00322() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v12_1())
	e2 := enc.Encode(v12_2())
	e3 := enc.Encode([]S12{v12_3()})
	dec := gob.NewDecoder(&buf)
	var a S12
	d1 := dec.Decode(&a)
	b := v12_3()
	d2 := dec.Decode(&b)
	var c []S12
	d3 := dec.Decode(&c)
	var z S12
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00323() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F1={{.F1}}{{if .F1}}+{{end}}{{printf \"%5v\" .F1}}][F3={{dump .F3}}][F4#{{len .F4}}{{range $k, $e := .F4}}<{{$k}}={{dump $e}}>{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v12_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00329() string {
	v := v12_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S12{v}, map[string]S12{}, func(S12) *S12 { return nil })
}

func u00332() string {
	a, b := v12_1(), v12_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v12_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S12{a}, []S12{b}), reflect.DeepEqual(map[string]S12{"k": a}, map[string]S12{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00333() string {
	t := reflect.TypeFor[S12]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v12_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00334() string {
	v := v12_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00335() string {
	xs := []S12{v12_1(), v12_2(), v12_3(), v12_1()}
	key := func(v S12) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S12{v12_3(), v12_1(), v12_2(), v12_1()}
	slices.SortFunc(ys, func(a, b S12) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v12_2(), func(a, b S12) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S12) int { return cmp.Compare(key(a), key(b)) }))
}

func u00336() string {
	m := map[string]S12{"b": v12_1(), "a": v12_2(), "c": v12_3()}
	ml := map[Level]S12{2: v12_1(), 1: v12_2()}
	mp := map[int]*S12{3: ptr(v12_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S12
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00338() string {
	g := G1[S12]{V: v12_1(), Vs: []S12{v12_2(), v12_3()}, M: map[string]S12{"k": v12_2()}, P: ptr(v12_3())}
	b, err := json.Marshal(g)
	var back G1[S12]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S12]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00339() string {
	v := v13_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00340() string {
	b, err := json.MarshalIndent(v13_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00341() string {
	v := v13_1()
	b, _ := json.Marshal(&v)
	var x S13
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00342() string {
	src := v13_1()
	b, _ := json.Marshal(&src)
	x := v13_2()
	err := json.Unmarshal(b, &x)
	y := v13_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00343() string {
	b, _ := json.Marshal(v13_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S13
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S13
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S7
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00344() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"id\":{\"x\":1}}", "{\"id\":\"s\"}", "{\"id\":123456789012345678901234567890}", "{\"id\":[true]}", "{\"id\":null}", "{\"id\":-1.5}", "[{\"id\":1}]", "{\"id\":1}x"} {
		var x S13
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00345() string {
	v := v13_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S13
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00346() string {
	b, _ := xml.Marshal(v13_1())
	x := v13_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><id>zz</id></a>", "<a id=\"q\"><id>1</id><id>2</id></a>", "<a>&bogus;</a>"} {
		var y S13
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00347() string {
	v := v13_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S13
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00348() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v13_1())
	e2 := enc.Encode(v13_2())
	e3 := enc.Encode([]S13{v13_3()})
	dec := gob.NewDecoder(&buf)
	var a S13
	d1 := dec.Decode(&a)
	b := v13_3()
	d2 := dec.Decode(&b)
	var c []S13
	d3 := dec.Decode(&c)
	var z S13
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00349() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{.F0}}{{if .F0}}+{{end}}{{printf \"%5v\" .F0}}][F2={{dump .F2}}][F3={{dump .F3}}][F4{{with .F4}}={{dump .}}{{else}}nil{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v13_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00355() string {
	v := v13_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S13{v}, map[string]S13{}, func(S13) *S13 { return nil })
}

func u00358() string {
	a, b := v13_1(), v13_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v13_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S13{a}, []S13{b}), reflect.DeepEqual(map[string]S13{"k": a}, map[string]S13{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00359() string {
	t := reflect.TypeFor[S13]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v13_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00360() string {
	v := v13_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00361() string {
	xs := []S13{v13_1(), v13_2(), v13_3(), v13_1()}
	key := func(v S13) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S13{v13_3(), v13_1(), v13_2(), v13_1()}
	slices.SortFunc(ys, func(a, b S13) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v13_2(), func(a, b S13) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S13) int { return cmp.Compare(key(a), key(b)) }))
}

func u00362() string {
	m := map[string]S13{"b": v13_1(), "a": v13_2(), "c": v13_3()}
	ml := map[Level]S13{2: v13_1(), 1: v13_2()}
	mp := map[int]*S13{3: ptr(v13_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S13
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00364() string {
	g := G1[S13]{V: v13_1(), Vs: []S13{v13_2(), v13_3()}, M: map[string]S13{"k": v13_2()}, P: ptr(v13_3())}
	b, err := json.Marshal(g)
	var back G1[S13]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S13]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00365() string {
	v := v14_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00366() string {
	b, err := json.MarshalIndent(v14_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00367() string {
	v := v14_1()
	b, _ := json.Marshal(&v)
	var x S14
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00368() string {
	src := v14_1()
	b, _ := json.Marshal(&src)
	x := v14_2()
	err := json.Unmarshal(b, &x)
	y := v14_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00369() string {
	b, _ := json.Marshal(v14_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S14
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S14
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S13
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00370() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"a\":{\"x\":1}}", "{\"a\":\"s\"}", "{\"a\":123456789012345678901234567890}", "{\"a\":[true]}", "{\"a\":null}", "{\"a\":-1.5}", "[{\"a\":1}]", "{\"a\":1}x"} {
		var x S14
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00371() string {
	v := v14_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S14
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00372() string {
	b, _ := xml.Marshal(v14_1())
	x := v14_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><a>zz</a></a>", "<a a=\"q\"><a>1</a><a>2</a></a>", "<a>&bogus;</a>"} {
		var y S14
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00373() string {
	v := v14_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S14
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00374() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v14_1())
	e2 := enc.Encode(v14_2())
	e3 := enc.Encode([]S14{v14_3()})
	dec := gob.NewDecoder(&buf)
	var a S14
	d1 := dec.Decode(&a)
	b := v14_3()
	d2 := dec.Decode(&b)
	var c []S14
	d3 := dec.Decode(&c)
	var z S14
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00375() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{dump .F0}}][F1={{.F1}}{{if .F1}}+{{end}}{{printf \"%5v\" .F1}}][F2={{dump .F2}}][F4#{{len .F4}}{{range $k, $e := .F4}}<{{$k}}={{dump $e}}>{{end}}][F5#{{len .F5}}{{range $k, $e := .F5}}<{{$k}}={{dump $e}}>{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v14_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00377() string {
	return fmt.Sprintf("%v", v14_1())
}

func u00378() string {
	return fmt.Sprintf("%+v", v14_1())
}

func u00379() string {
	return fmt.Sprintf("%#v", v14_1())
}

func u00381() string {
	v := v14_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S14{v}, map[string]S14{}, func(S14) *S14 { return nil })
}

func u00384() string {
	a, b := v14_1(), v14_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v14_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S14{a}, []S14{b}), reflect.DeepEqual(map[string]S14{"k": a}, map[string]S14{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00385() string {
	t := reflect.TypeFor[S14]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v14_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00386() string {
	v := v14_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00387() string {
	xs := []S14{v14_1(), v14_2(), v14_3(), v14_1()}
	key := func(v S14) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S14{v14_3(), v14_1(), v14_2(), v14_1()}
	slices.SortFunc(ys, func(a, b S14) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v14_2(), func(a, b S14) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S14) int { return cmp.Compare(key(a), key(b)) }))
}

func u00388() string {
	m := map[string]S14{"b": v14_1(), "a": v14_2(), "c": v14_3()}
	ml := map[Level]S14{2: v14_1(), 1: v14_2()}
	mp := map[int]*S14{3: ptr(v14_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S14
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00390() string {
	g := G1[S14]{V: v14_1(), Vs: []S14{v14_2(), v14_3()}, M: map[string]S14{"k": v14_2()}, P: ptr(v14_3())}
	b, err := json.Marshal(g)
	var back G1[S14]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S14]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00391() string {
	v := v15_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00392() string {
	b, err := json.MarshalIndent(v15_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00393() string {
	v := v15_1()
	b, _ := json.Marshal(&v)
	var x S15
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00394() string {
	src := v15_1()
	b, _ := json.Marshal(&src)
	x := v15_2()
	err := json.Unmarshal(b, &x)
	y := v15_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00395() string {
	b, _ := json.Marshal(v15_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S15
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S15
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S19
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00396() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"id\":{\"x\":1}}", "{\"id\":\"s\"}", "{\"id\":123456789012345678901234567890}", "{\"id\":[true]}", "{\"id\":null}", "{\"id\":-1.5}", "[{\"id\":1}]", "{\"id\":1}x"} {
		var x S15
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00397() string {
	v := v15_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S15
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00398() string {
	b, _ := xml.Marshal(v15_1())
	x := v15_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><id>zz</id></a>", "<a id=\"q\"><id>1</id><id>2</id></a>", "<a>&bogus;</a>"} {
		var y S15
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00399() string {
	v := v15_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S15
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00400() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v15_1())
	e2 := enc.Encode(v15_2())
	e3 := enc.Encode([]S15{v15_3()})
	dec := gob.NewDecoder(&buf)
	var a S15
	d1 := dec.Decode(&a)
	b := v15_3()
	d2 := dec.Decode(&b)
	var c []S15
	d3 := dec.Decode(&c)
	var z S15
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00401() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F1={{.F1}}{{if .F1}}+{{end}}{{printf \"%5v\" .F1}}][F3#{{len .F3}}{{range $k, $e := .F3}}<{{$k}}={{dump $e}}>{{end}}][F4#{{len .F4}}{{range $k, $e := .F4}}<{{$k}}={{dump $e}}>{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v15_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00402() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v15_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00403() string {
	return fmt.Sprintf("%v", v15_1())
}

func u00404() string {
	return fmt.Sprintf("%+v", v15_1())
}

func u00407() string {
	v := v15_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S15{v}, map[string]S15{}, func(S15) *S15 { return nil })
}

func u00408() string {
	v := v15_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00410() string {
	a, b := v15_1(), v15_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v15_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S15{a}, []S15{b}), reflect.DeepEqual(map[string]S15{"k": a}, map[string]S15{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00411() string {
	t := reflect.TypeFor[S15]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v15_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00412() string {
	v := v15_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00413() string {
	xs := []S15{v15_1(), v15_2(), v15_3(), v15_1()}
	key := func(v S15) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S15{v15_3(), v15_1(), v15_2(), v15_1()}
	slices.SortFunc(ys, func(a, b S15) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v15_2(), func(a, b S15) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S15) int { return cmp.Compare(key(a), key(b)) }))
}

func u00414() string {
	m := map[string]S15{"b": v15_1(), "a": v15_2(), "c": v15_3()}
	ml := map[Level]S15{2: v15_1(), 1: v15_2()}
	mp := map[int]*S15{3: ptr(v15_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S15
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00416() string {
	g := G1[S15]{V: v15_1(), Vs: []S15{v15_2(), v15_3()}, M: map[string]S15{"k": v15_2()}, P: ptr(v15_3())}
	b, err := json.Marshal(g)
	var back G1[S15]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S15]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00417() string {
	v := v16_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00418() string {
	b, err := json.MarshalIndent(v16_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00419() string {
	v := v16_1()
	b, _ := json.Marshal(&v)
	var x S16
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00420() string {
	src := v16_1()
	b, _ := json.Marshal(&src)
	x := v16_2()
	err := json.Unmarshal(b, &x)
	y := v16_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00421() string {
	b, _ := json.Marshal(v16_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S16
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S16
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S18
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00422() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S16
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00423() string {
	v := v16_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S16
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00424() string {
	b, _ := xml.Marshal(v16_1())
	x := v16_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S16
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00425() string {
	v := v16_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S16
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00426() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v16_1())
	e2 := enc.Encode(v16_2())
	e3 := enc.Encode([]S16{v16_3()})
	dec := gob.NewDecoder(&buf)
	var a S16
	d1 := dec.Decode(&a)
	b := v16_3()
	d2 := dec.Decode(&b)
	var c []S16
	d3 := dec.Decode(&c)
	var z S16
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00427() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{.F0}}{{if .F0}}+{{end}}{{printf \"%5v\" .F0}}][F2#{{len .F2}}{{range $k, $e := .F2}}<{{$k}}={{dump $e}}>{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v16_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00428() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v16_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00429() string {
	return fmt.Sprintf("%v", v16_1())
}

func u00430() string {
	return fmt.Sprintf("%+v", v16_1())
}

func u00431() string {
	return fmt.Sprintf("%#v", v16_1())
}

func u00433() string {
	v := v16_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S16{v}, map[string]S16{}, func(S16) *S16 { return nil })
}

func u00434() string {
	v := v16_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00436() string {
	a, b := v16_1(), v16_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v16_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S16{a}, []S16{b}), reflect.DeepEqual(map[string]S16{"k": a}, map[string]S16{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00437() string {
	t := reflect.TypeFor[S16]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v16_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00438() string {
	v := v16_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00439() string {
	xs := []S16{v16_1(), v16_2(), v16_3(), v16_1()}
	key := func(v S16) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S16{v16_3(), v16_1(), v16_2(), v16_1()}
	slices.SortFunc(ys, func(a, b S16) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v16_2(), func(a, b S16) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S16) int { return cmp.Compare(key(a), key(b)) }))
}

func u00440() string {
	m := map[string]S16{"b": v16_1(), "a": v16_2(), "c": v16_3()}
	ml := map[Level]S16{2: v16_1(), 1: v16_2()}
	mp := map[int]*S16{3: ptr(v16_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S16
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00442() string {
	g := G1[S16]{V: v16_1(), Vs: []S16{v16_2(), v16_3()}, M: map[string]S16{"k": v16_2()}, P: ptr(v16_3())}
	b, err := json.Marshal(g)
	var back G1[S16]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S16]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00443() string {
	v := v17_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00444() string {
	b, err := json.MarshalIndent(v17_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00445() string {
	v := v17_1()
	b, _ := json.Marshal(&v)
	var x S17
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00446() string {
	src := v17_1()
	b, _ := json.Marshal(&src)
	x := v17_2()
	err := json.Unmarshal(b, &x)
	y := v17_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00447() string {
	b, _ := json.Marshal(v17_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S17
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S17
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S6
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00448() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S17
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00449() string {
	v := v17_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S17
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00450() string {
	b, _ := xml.Marshal(v17_1())
	x := v17_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S17
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00451() string {
	v := v17_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S17
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00452() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v17_1())
	e2 := enc.Encode(v17_2())
	e3 := enc.Encode([]S17{v17_3()})
	dec := gob.NewDecoder(&buf)
	var a S17
	d1 := dec.Decode(&a)
	b := v17_3()
	d2 := dec.Decode(&b)
	var c []S17
	d3 := dec.Decode(&c)
	var z S17
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00453() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F1={{dump .F1}}]{{.F1.Error}}")
	if err != nil {
		return err.Error()
	}
	v := v17_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00454() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v17_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00455() string {
	return fmt.Sprintf("%v", v17_1())
}

func u00456() string {
	return fmt.Sprintf("%+v", v17_1())
}

func u00457() string {
	return fmt.Sprintf("%#v", v17_1())
}

func u00458() string {
	return fmt.Sprintf("%#v|%#v|%#v", []S17{v17_2()}, map[string]S17{"k": v17_3()}, struct{ P *S17 }{})
}

func u00459() string {
	v := v17_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S17{v}, map[string]S17{}, func(S17) *S17 { return nil })
}

func u00460() string {
	v := v17_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00462() string {
	a, b := v17_1(), v17_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v17_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S17{a}, []S17{b}), reflect.DeepEqual(map[string]S17{"k": a}, map[string]S17{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00463() string {
	t := reflect.TypeFor[S17]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v17_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00464() string {
	v := v17_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00465() string {
	xs := []S17{v17_1(), v17_2(), v17_3(), v17_1()}
	key := func(v S17) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S17{v17_3(), v17_1(), v17_2(), v17_1()}
	slices.SortFunc(ys, func(a, b S17) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v17_2(), func(a, b S17) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S17) int { return cmp.Compare(key(a), key(b)) }))
}

func u00466() string {
	m := map[string]S17{"b": v17_1(), "a": v17_2(), "c": v17_3()}
	ml := map[Level]S17{2: v17_1(), 1: v17_2()}
	mp := map[int]*S17{3: ptr(v17_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S17
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00468() string {
	g := G1[S17]{V: v17_1(), Vs: []S17{v17_2(), v17_3()}, M: map[string]S17{"k": v17_2()}, P: ptr(v17_3())}
	b, err := json.Marshal(g)
	var back G1[S17]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S17]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00469() string {
	v := v18_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00470() string {
	b, err := json.MarshalIndent(v18_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00471() string {
	v := v18_1()
	b, _ := json.Marshal(&v)
	var x S18
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00472() string {
	src := v18_1()
	b, _ := json.Marshal(&src)
	x := v18_2()
	err := json.Unmarshal(b, &x)
	y := v18_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00473() string {
	b, _ := json.Marshal(v18_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S18
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S18
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S16
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00474() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S18
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00475() string {
	v := v18_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S18
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00476() string {
	b, _ := xml.Marshal(v18_1())
	x := v18_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S18
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00477() string {
	v := v18_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S18
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00478() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v18_1())
	e2 := enc.Encode(v18_2())
	e3 := enc.Encode([]S18{v18_3()})
	dec := gob.NewDecoder(&buf)
	var a S18
	d1 := dec.Decode(&a)
	b := v18_3()
	d2 := dec.Decode(&b)
	var c []S18
	d3 := dec.Decode(&c)
	var z S18
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00479() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F1={{dump .F1}}][F2#{{len .F2}}{{range $k, $e := .F2}}<{{$k}}={{dump $e}}>{{end}}][F3={{dump .F3}}]")
	if err != nil {
		return err.Error()
	}
	v := v18_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00481() string {
	return fmt.Sprintf("%v", v18_1())
}

func u00482() string {
	return fmt.Sprintf("%+v", v18_1())
}

func u00483() string {
	return fmt.Sprintf("%#v", v18_1())
}

func u00485() string {
	v := v18_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S18{v}, map[string]S18{}, func(S18) *S18 { return nil })
}

func u00488() string {
	a, b := v18_1(), v18_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v18_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S18{a}, []S18{b}), reflect.DeepEqual(map[string]S18{"k": a}, map[string]S18{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00489() string {
	t := reflect.TypeFor[S18]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v18_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00490() string {
	v := v18_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00491() string {
	xs := []S18{v18_1(), v18_2(), v18_3(), v18_1()}
	key := func(v S18) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S18{v18_3(), v18_1(), v18_2(), v18_1()}
	slices.SortFunc(ys, func(a, b S18) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v18_2(), func(a, b S18) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S18) int { return cmp.Compare(key(a), key(b)) }))
}

func u00492() string {
	m := map[string]S18{"b": v18_1(), "a": v18_2(), "c": v18_3()}
	ml := map[Level]S18{2: v18_1(), 1: v18_2()}
	mp := map[int]*S18{3: ptr(v18_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S18
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00494() string {
	g := G1[S18]{V: v18_1(), Vs: []S18{v18_2(), v18_3()}, M: map[string]S18{"k": v18_2()}, P: ptr(v18_3())}
	b, err := json.Marshal(g)
	var back G1[S18]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S18]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00495() string {
	v := v19_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00496() string {
	b, err := json.MarshalIndent(v19_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00497() string {
	v := v19_1()
	b, _ := json.Marshal(&v)
	var x S19
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00498() string {
	src := v19_1()
	b, _ := json.Marshal(&src)
	x := v19_2()
	err := json.Unmarshal(b, &x)
	y := v19_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00499() string {
	b, _ := json.Marshal(v19_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S19
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S19
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S11
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00500() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"id\":{\"x\":1}}", "{\"id\":\"s\"}", "{\"id\":123456789012345678901234567890}", "{\"id\":[true]}", "{\"id\":null}", "{\"id\":-1.5}", "[{\"id\":1}]", "{\"id\":1}x"} {
		var x S19
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00501() string {
	v := v19_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S19
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00502() string {
	b, _ := xml.Marshal(v19_1())
	x := v19_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><id>zz</id></a>", "<a id=\"q\"><id>1</id><id>2</id></a>", "<a>&bogus;</a>"} {
		var y S19
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00503() string {
	v := v19_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S19
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00504() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v19_1())
	e2 := enc.Encode(v19_2())
	e3 := enc.Encode([]S19{v19_3()})
	dec := gob.NewDecoder(&buf)
	var a S19
	d1 := dec.Decode(&a)
	b := v19_3()
	d2 := dec.Decode(&b)
	var c []S19
	d3 := dec.Decode(&c)
	var z S19
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00505() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0#{{len .F0}}{{range $k, $e := .F0}}<{{$k}}={{dump $e}}>{{end}}][F1={{dump .F1}}][F2={{.F2}}{{if .F2}}+{{end}}{{printf \"%5v\" .F2}}][Next{{with .Next}}={{dump .}}{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v19_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00511() string {
	v := v19_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S19{v}, map[string]S19{}, func(S19) *S19 { return nil })
}

func u00514() string {
	a, b := v19_1(), v19_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v19_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S19{a}, []S19{b}), reflect.DeepEqual(map[string]S19{"k": a}, map[string]S19{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00515() string {
	t := reflect.TypeFor[S19]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v19_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00516() string {
	v := v19_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00517() string {
	xs := []S19{v19_1(), v19_2(), v19_3(), v19_1()}
	key := func(v S19) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S19{v19_3(), v19_1(), v19_2(), v19_1()}
	slices.SortFunc(ys, func(a, b S19) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v19_2(), func(a, b S19) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S19) int { return cmp.Compare(key(a), key(b)) }))
}

func u00518() string {
	m := map[string]S19{"b": v19_1(), "a": v19_2(), "c": v19_3()}
	ml := map[Level]S19{2: v19_1(), 1: v19_2()}
	mp := map[int]*S19{3: ptr(v19_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S19
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00520() string {
	g := G1[S19]{V: v19_1(), Vs: []S19{v19_2(), v19_3()}, M: map[string]S19{"k": v19_2()}, P: ptr(v19_3())}
	b, err := json.Marshal(g)
	var back G1[S19]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S19]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00521() string {
	v := v20_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00522() string {
	b, err := json.MarshalIndent(v20_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00523() string {
	v := v20_1()
	b, _ := json.Marshal(&v)
	var x S20
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00524() string {
	src := v20_1()
	b, _ := json.Marshal(&src)
	x := v20_2()
	err := json.Unmarshal(b, &x)
	y := v20_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00525() string {
	b, _ := json.Marshal(v20_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S20
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S20
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S15
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00526() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S20
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00527() string {
	v := v20_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S20
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00528() string {
	b, _ := xml.Marshal(v20_1())
	x := v20_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S20
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00529() string {
	v := v20_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S20
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00530() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v20_1())
	e2 := enc.Encode(v20_2())
	e3 := enc.Encode([]S20{v20_3()})
	dec := gob.NewDecoder(&buf)
	var a S20
	d1 := dec.Decode(&a)
	b := v20_3()
	d2 := dec.Decode(&b)
	var c []S20
	d3 := dec.Decode(&c)
	var z S20
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00531() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0{{with .F0}}={{dump .}}{{else}}nil{{end}}][F1={{.F1}}{{if .F1}}+{{end}}{{printf \"%5v\" .F1}}][F2={{dump .F2}}]{{.F2.IsValid}}[F3#{{len .F3}}{{range $k, $e := .F3}}<{{$k}}={{dump $e}}>{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v20_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00533() string {
	return fmt.Sprintf("%v", v20_1())
}

func u00534() string {
	return fmt.Sprintf("%+v", v20_1())
}

func u00535() string {
	return fmt.Sprintf("%#v", v20_1())
}

func u00537() string {
	v := v20_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S20{v}, map[string]S20{}, func(S20) *S20 { return nil })
}

func u00540() string {
	a, b := v20_1(), v20_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v20_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S20{a}, []S20{b}), reflect.DeepEqual(map[string]S20{"k": a}, map[string]S20{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00541() string {
	t := reflect.TypeFor[S20]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v20_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00542() string {
	v := v20_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00543() string {
	xs := []S20{v20_1(), v20_2(), v20_3(), v20_1()}
	key := func(v S20) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S20{v20_3(), v20_1(), v20_2(), v20_1()}
	slices.SortFunc(ys, func(a, b S20) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v20_2(), func(a, b S20) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S20) int { return cmp.Compare(key(a), key(b)) }))
}

func u00544() string {
	m := map[string]S20{"b": v20_1(), "a": v20_2(), "c": v20_3()}
	ml := map[Level]S20{2: v20_1(), 1: v20_2()}
	mp := map[int]*S20{3: ptr(v20_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S20
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00545() string {
	m := map[S20]int{}
	m[v20_1()]++
	m[v20_2()] += 10
	m[v20_1()]++
	a, b := v20_1(), v20_1()
	return fmt.Sprint(len(m), m[a], a == b, a == v20_2(), any(a) == any(b), dump(m))
}

func u00546() string {
	g := G1[S20]{V: v20_1(), Vs: []S20{v20_2(), v20_3()}, M: map[string]S20{"k": v20_2()}, P: ptr(v20_3())}
	b, err := json.Marshal(g)
	var back G1[S20]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S20]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00547() string {
	v := v21_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00548() string {
	b, err := json.MarshalIndent(v21_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00549() string {
	v := v21_1()
	b, _ := json.Marshal(&v)
	var x S21
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00550() string {
	src := v21_1()
	b, _ := json.Marshal(&src)
	x := v21_2()
	err := json.Unmarshal(b, &x)
	y := v21_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00551() string {
	b, _ := json.Marshal(v21_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x S21
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y S21
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S11
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00552() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x S21
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00553() string {
	v := v21_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x S21
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00554() string {
	b, _ := xml.Marshal(v21_1())
	x := v21_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y S21
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00555() string {
	v := v21_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x S21
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00556() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v21_1())
	e2 := enc.Encode(v21_2())
	e3 := enc.Encode([]S21{v21_3()})
	dec := gob.NewDecoder(&buf)
	var a S21
	d1 := dec.Decode(&a)
	b := v21_3()
	d2 := dec.Decode(&b)
	var c []S21
	d3 := dec.Decode(&c)
	var z S21
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00557() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{printf \"%T\" .}}[F0={{.F0}}{{if .F0}}+{{end}}{{printf \"%5v\" .F0}}][F1#{{len .F1}}{{range $k, $e := .F1}}<{{$k}}={{dump $e}}>{{end}}][F2={{.F2}}{{if .F2}}+{{end}}{{printf \"%5v\" .F2}}][F3#{{len .F3}}{{range $k, $e := .F3}}<{{$k}}={{dump $e}}>{{end}}][F4#{{len .F4}}{{range $k, $e := .F4}}<{{$k}}={{dump $e}}>{{end}}][F5={{dump .F5}}][Next{{with .Next}}={{dump .}}{{end}}]")
	if err != nil {
		return err.Error()
	}
	v := v21_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00563() string {
	v := v21_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []S21{v}, map[string]S21{}, func(S21) *S21 { return nil })
}

func u00566() string {
	a, b := v21_1(), v21_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v21_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]S21{a}, []S21{b}), reflect.DeepEqual(map[string]S21{"k": a}, map[string]S21{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00567() string {
	t := reflect.TypeFor[S21]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v21_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00568() string {
	v := v21_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00569() string {
	xs := []S21{v21_1(), v21_2(), v21_3(), v21_1()}
	key := func(v S21) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []S21{v21_3(), v21_1(), v21_2(), v21_1()}
	slices.SortFunc(ys, func(a, b S21) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v21_2(), func(a, b S21) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b S21) int { return cmp.Compare(key(a), key(b)) }))
}

func u00570() string {
	m := map[string]S21{"b": v21_1(), "a": v21_2(), "c": v21_3()}
	ml := map[Level]S21{2: v21_1(), 1: v21_2()}
	mp := map[int]*S21{3: ptr(v21_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]S21
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00572() string {
	g := G1[S21]{V: v21_1(), Vs: []S21{v21_2(), v21_3()}, M: map[string]S21{"k": v21_2()}, P: ptr(v21_3())}
	b, err := json.Marshal(g)
	var back G1[S21]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[S21]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00573() string {
	v := v22_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00574() string {
	b, err := json.MarshalIndent(v22_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00575() string {
	v := v22_1()
	b, _ := json.Marshal(&v)
	var x time.Duration
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00576() string {
	src := v22_1()
	b, _ := json.Marshal(&src)
	x := v22_2()
	err := json.Unmarshal(b, &x)
	y := v22_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00577() string {
	b, _ := json.Marshal(v22_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x time.Duration
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y time.Duration
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S20
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00578() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x time.Duration
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00579() string {
	v := v22_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x time.Duration
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00580() string {
	b, _ := xml.Marshal(v22_1())
	x := v22_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y time.Duration
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00581() string {
	v := v22_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x time.Duration
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00582() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v22_1())
	e2 := enc.Encode(v22_2())
	e3 := enc.Encode([]time.Duration{v22_3()})
	dec := gob.NewDecoder(&buf)
	var a time.Duration
	d1 := dec.Decode(&a)
	b := v22_3()
	d2 := dec.Decode(&b)
	var c []time.Duration
	d3 := dec.Decode(&c)
	var z time.Duration
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00583() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v22_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00584() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v22_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00585() string {
	return fmt.Sprintf("%v", v22_1())
}

func u00586() string {
	return fmt.Sprintf("%+v", v22_1())
}

func u00587() string {
	return fmt.Sprintf("%#v", v22_1())
}

func u00588() string {
	return fmt.Sprintf("%#v|%#v|%#v", []time.Duration{v22_2()}, map[string]time.Duration{"k": v22_3()}, struct{ P *time.Duration }{})
}

func u00589() string {
	v := v22_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []time.Duration{v}, map[string]time.Duration{}, func(time.Duration) *time.Duration { return nil })
}

func u00590() string {
	v := v22_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00592() string {
	a, b := v22_1(), v22_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v22_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]time.Duration{a}, []time.Duration{b}), reflect.DeepEqual(map[string]time.Duration{"k": a}, map[string]time.Duration{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00593() string {
	t := reflect.TypeFor[time.Duration]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v22_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00594() string {
	v := v22_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00595() string {
	xs := []time.Duration{v22_1(), v22_2(), v22_3(), v22_1()}
	key := func(v time.Duration) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []time.Duration{v22_3(), v22_1(), v22_2(), v22_1()}
	slices.SortFunc(ys, func(a, b time.Duration) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v22_2(), func(a, b time.Duration) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b time.Duration) int { return cmp.Compare(key(a), key(b)) }))
}

func u00596() string {
	m := map[string]time.Duration{"b": v22_1(), "a": v22_2(), "c": v22_3()}
	ml := map[Level]time.Duration{2: v22_1(), 1: v22_2()}
	mp := map[int]*time.Duration{3: ptr(v22_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]time.Duration
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00597() string {
	m := map[time.Duration]int{}
	m[v22_1()]++
	m[v22_2()] += 10
	m[v22_1()]++
	a, b := v22_1(), v22_1()
	return fmt.Sprint(len(m), m[a], a == b, a == v22_2(), any(a) == any(b), dump(m))
}

func u00598() string {
	g := G1[time.Duration]{V: v22_1(), Vs: []time.Duration{v22_2(), v22_3()}, M: map[string]time.Duration{"k": v22_2()}, P: ptr(v22_3())}
	b, err := json.Marshal(g)
	var back G1[time.Duration]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[time.Duration]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00599() string {
	v := v23_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00600() string {
	b, err := json.MarshalIndent(v23_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00601() string {
	v := v23_1()
	b, _ := json.Marshal(&v)
	var x Dict
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00602() string {
	src := v23_1()
	b, _ := json.Marshal(&src)
	x := v23_2()
	err := json.Unmarshal(b, &x)
	y := v23_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00603() string {
	b, _ := json.Marshal(v23_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x Dict
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y Dict
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S2
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00604() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x Dict
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00605() string {
	v := v23_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x Dict
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00606() string {
	b, _ := xml.Marshal(v23_1())
	x := v23_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y Dict
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00607() string {
	v := v23_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x Dict
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00608() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v23_1())
	e2 := enc.Encode(v23_2())
	e3 := enc.Encode([]Dict{v23_3()})
	dec := gob.NewDecoder(&buf)
	var a Dict
	d1 := dec.Decode(&a)
	b := v23_3()
	d2 := dec.Decode(&b)
	var c []Dict
	d3 := dec.Decode(&c)
	var z Dict
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00609() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v23_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00610() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v23_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00611() string {
	return fmt.Sprintf("%v", v23_1())
}

func u00612() string {
	return fmt.Sprintf("%+v", v23_1())
}

func u00613() string {
	return fmt.Sprintf("%#v", v23_1())
}

func u00614() string {
	return fmt.Sprintf("%#v|%#v|%#v", []Dict{v23_2()}, map[string]Dict{"k": v23_3()}, struct{ P *Dict }{})
}

func u00615() string {
	v := v23_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []Dict{v}, map[string]Dict{}, func(Dict) *Dict { return nil })
}

func u00616() string {
	v := v23_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00617() string {
	v := v23_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00618() string {
	a, b := v23_1(), v23_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v23_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]Dict{a}, []Dict{b}), reflect.DeepEqual(map[string]Dict{"k": a}, map[string]Dict{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00619() string {
	t := reflect.TypeFor[Dict]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v23_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00620() string {
	v := v23_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00621() string {
	xs := []Dict{v23_1(), v23_2(), v23_3(), v23_1()}
	key := func(v Dict) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []Dict{v23_3(), v23_1(), v23_2(), v23_1()}
	slices.SortFunc(ys, func(a, b Dict) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v23_2(), func(a, b Dict) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b Dict) int { return cmp.Compare(key(a), key(b)) }))
}

func u00622() string {
	m := map[string]Dict{"b": v23_1(), "a": v23_2(), "c": v23_3()}
	ml := map[Level]Dict{2: v23_1(), 1: v23_2()}
	mp := map[int]*Dict{3: ptr(v23_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]Dict
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00624() string {
	g := G1[Dict]{V: v23_1(), Vs: []Dict{v23_2(), v23_3()}, M: map[string]Dict{"k": v23_2()}, P: ptr(v23_3())}
	b, err := json.Marshal(g)
	var back G1[Dict]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[Dict]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00625() string {
	v := v24_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00626() string {
	b, err := json.MarshalIndent(v24_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00627() string {
	v := v24_1()
	b, _ := json.Marshal(&v)
	var x *int
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00628() string {
	src := v24_1()
	b, _ := json.Marshal(&src)
	x := v24_2()
	err := json.Unmarshal(b, &x)
	y := v24_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00629() string {
	b, _ := json.Marshal(v24_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x *int
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y *int
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S20
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00630() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x *int
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00631() string {
	v := v24_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x *int
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00632() string {
	b, _ := xml.Marshal(v24_1())
	x := v24_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y *int
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00633() string {
	v := v24_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x *int
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00634() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v24_1())
	e2 := enc.Encode(v24_2())
	e3 := enc.Encode([]*int{v24_3()})
	dec := gob.NewDecoder(&buf)
	var a *int
	d1 := dec.Decode(&a)
	b := v24_3()
	d2 := dec.Decode(&b)
	var c []*int
	d3 := dec.Decode(&c)
	var z *int
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00635() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v24_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00636() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v24_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00641() string {
	v := v24_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []*int{v}, map[string]*int{}, func(*int) **int { return nil })
}

func u00644() string {
	a, b := v24_1(), v24_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v24_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]*int{a}, []*int{b}), reflect.DeepEqual(map[string]*int{"k": a}, map[string]*int{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00645() string {
	t := reflect.TypeFor[*int]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v24_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00646() string {
	v := v24_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00647() string {
	xs := []*int{v24_1(), v24_2(), v24_3(), v24_1()}
	key := func(v *int) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []*int{v24_3(), v24_1(), v24_2(), v24_1()}
	slices.SortFunc(ys, func(a, b *int) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v24_2(), func(a, b *int) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b *int) int { return cmp.Compare(key(a), key(b)) }))
}

func u00648() string {
	m := map[string]*int{"b": v24_1(), "a": v24_2(), "c": v24_3()}
	ml := map[Level]*int{2: v24_1(), 1: v24_2()}
	mp := map[int]**int{3: ptr(v24_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]*int
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00649() string {
	m := map[*int]int{}
	m[v24_1()]++
	m[v24_2()] += 10
	m[v24_1()]++
	a, b := v24_1(), v24_1()
	return fmt.Sprint(len(m), m[a], a == b, a == v24_2(), any(a) == any(b), dump(m))
}

func u00650() string {
	g := G1[*int]{V: v24_1(), Vs: []*int{v24_2(), v24_3()}, M: map[string]*int{"k": v24_2()}, P: ptr(v24_3())}
	b, err := json.Marshal(g)
	var back G1[*int]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[*int]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00651() string {
	v := v25_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00652() string {
	b, err := json.MarshalIndent(v25_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00653() string {
	v := v25_1()
	b, _ := json.Marshal(&v)
	var x map[int][][2]JSONP
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00654() string {
	src := v25_1()
	b, _ := json.Marshal(&src)
	x := v25_2()
	err := json.Unmarshal(b, &x)
	y := v25_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00655() string {
	b, _ := json.Marshal(v25_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x map[int][][2]JSONP
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y map[int][][2]JSONP
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S15
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00656() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x map[int][][2]JSONP
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00657() string {
	v := v25_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x map[int][][2]JSONP
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00658() string {
	b, _ := xml.Marshal(v25_1())
	x := v25_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y map[int][][2]JSONP
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00659() string {
	v := v25_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x map[int][][2]JSONP
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00660() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v25_1())
	e2 := enc.Encode(v25_2())
	e3 := enc.Encode([]map[int][][2]JSONP{v25_3()})
	dec := gob.NewDecoder(&buf)
	var a map[int][][2]JSONP
	d1 := dec.Decode(&a)
	b := v25_3()
	d2 := dec.Decode(&b)
	var c []map[int][][2]JSONP
	d3 := dec.Decode(&c)
	var z map[int][][2]JSONP
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00661() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v25_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00662() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v25_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00663() string {
	return fmt.Sprintf("%v", v25_1())
}

func u00664() string {
	return fmt.Sprintf("%+v", v25_1())
}

func u00665() string {
	return fmt.Sprintf("%#v", v25_1())
}

func u00666() string {
	return fmt.Sprintf("%#v|%#v|%#v", []map[int][][2]JSONP{v25_2()}, map[string]map[int][][2]JSONP{"k": v25_3()}, struct{ P *map[int][][2]JSONP }{})
}

func u00667() string {
	v := v25_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []map[int][][2]JSONP{v}, map[string]map[int][][2]JSONP{}, func(map[int][][2]JSONP) *map[int][][2]JSONP { return nil })
}

func u00668() string {
	v := v25_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00669() string {
	v := v25_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00670() string {
	a, b := v25_1(), v25_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v25_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]map[int][][2]JSONP{a}, []map[int][][2]JSONP{b}), reflect.DeepEqual(map[string]map[int][][2]JSONP{"k": a}, map[string]map[int][][2]JSONP{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00671() string {
	t := reflect.TypeFor[map[int][][2]JSONP]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v25_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00672() string {
	v := v25_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00673() string {
	xs := []map[int][][2]JSONP{v25_1(), v25_2(), v25_3(), v25_1()}
	key := func(v map[int][][2]JSONP) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []map[int][][2]JSONP{v25_3(), v25_1(), v25_2(), v25_1()}
	slices.SortFunc(ys, func(a, b map[int][][2]JSONP) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v25_2(), func(a, b map[int][][2]JSONP) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b map[int][][2]JSONP) int { return cmp.Compare(key(a), key(b)) }))
}

func u00674() string {
	m := map[string]map[int][][2]JSONP{"b": v25_1(), "a": v25_2(), "c": v25_3()}
	ml := map[Level]map[int][][2]JSONP{2: v25_1(), 1: v25_2()}
	mp := map[int]*map[int][][2]JSONP{3: ptr(v25_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]map[int][][2]JSONP
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00676() string {
	g := G1[map[int][][2]JSONP]{V: v25_1(), Vs: []map[int][][2]JSONP{v25_2(), v25_3()}, M: map[string]map[int][][2]JSONP{"k": v25_2()}, P: ptr(v25_3())}
	b, err := json.Marshal(g)
	var back G1[map[int][][2]JSONP]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[map[int][][2]JSONP]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00677() string {
	v := v26_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00678() string {
	b, err := json.MarshalIndent(v26_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00679() string {
	v := v26_1()
	b, _ := json.Marshal(&v)
	var x G1[bool]
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00680() string {
	src := v26_1()
	b, _ := json.Marshal(&src)
	x := v26_2()
	err := json.Unmarshal(b, &x)
	y := v26_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00681() string {
	b, _ := json.Marshal(v26_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x G1[bool]
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y G1[bool]
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S7
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00682() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x G1[bool]
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00683() string {
	v := v26_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x G1[bool]
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00684() string {
	b, _ := xml.Marshal(v26_1())
	x := v26_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y G1[bool]
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00685() string {
	v := v26_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x G1[bool]
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00686() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v26_1())
	e2 := enc.Encode(v26_2())
	e3 := enc.Encode([]G1[bool]{v26_3()})
	dec := gob.NewDecoder(&buf)
	var a G1[bool]
	d1 := dec.Decode(&a)
	b := v26_3()
	d2 := dec.Decode(&b)
	var c []G1[bool]
	d3 := dec.Decode(&c)
	var z G1[bool]
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00687() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v26_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00688() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v26_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00692() string {
	return fmt.Sprintf("%#v|%#v|%#v", []G1[bool]{v26_2()}, map[string]G1[bool]{"k": v26_3()}, struct{ P *G1[bool] }{})
}

func u00693() string {
	v := v26_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []G1[bool]{v}, map[string]G1[bool]{}, func(G1[bool]) *G1[bool] { return nil })
}

func u00694() string {
	v := v26_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00695() string {
	v := v26_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00696() string {
	a, b := v26_1(), v26_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v26_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]G1[bool]{a}, []G1[bool]{b}), reflect.DeepEqual(map[string]G1[bool]{"k": a}, map[string]G1[bool]{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00697() string {
	t := reflect.TypeFor[G1[bool]]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v26_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00698() string {
	v := v26_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00699() string {
	xs := []G1[bool]{v26_1(), v26_2(), v26_3(), v26_1()}
	key := func(v G1[bool]) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []G1[bool]{v26_3(), v26_1(), v26_2(), v26_1()}
	slices.SortFunc(ys, func(a, b G1[bool]) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v26_2(), func(a, b G1[bool]) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b G1[bool]) int { return cmp.Compare(key(a), key(b)) }))
}

func u00700() string {
	m := map[string]G1[bool]{"b": v26_1(), "a": v26_2(), "c": v26_3()}
	ml := map[Level]G1[bool]{2: v26_1(), 1: v26_2()}
	mp := map[int]*G1[bool]{3: ptr(v26_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]G1[bool]
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00702() string {
	g := G1[G1[bool]]{V: v26_1(), Vs: []G1[bool]{v26_2(), v26_3()}, M: map[string]G1[bool]{"k": v26_2()}, P: ptr(v26_3())}
	b, err := json.Marshal(g)
	var back G1[G1[bool]]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[G1[bool]]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00703() string {
	v := v27_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00704() string {
	b, err := json.MarshalIndent(v27_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00705() string {
	v := v27_1()
	b, _ := json.Marshal(&v)
	var x []S11
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00706() string {
	src := v27_1()
	b, _ := json.Marshal(&src)
	x := v27_2()
	err := json.Unmarshal(b, &x)
	y := v27_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00707() string {
	b, _ := json.Marshal(v27_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x []S11
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y []S11
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S18
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00708() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x []S11
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00709() string {
	v := v27_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x []S11
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00710() string {
	b, _ := xml.Marshal(v27_1())
	x := v27_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y []S11
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00711() string {
	v := v27_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x []S11
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00712() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v27_1())
	e2 := enc.Encode(v27_2())
	e3 := enc.Encode([][]S11{v27_3()})
	dec := gob.NewDecoder(&buf)
	var a []S11
	d1 := dec.Decode(&a)
	b := v27_3()
	d2 := dec.Decode(&b)
	var c [][]S11
	d3 := dec.Decode(&c)
	var z []S11
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00713() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v27_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00714() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v27_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00715() string {
	return fmt.Sprintf("%v", v27_1())
}

func u00716() string {
	return fmt.Sprintf("%+v", v27_1())
}

func u00719() string {
	v := v27_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, [][]S11{v}, map[string][]S11{}, func([]S11) *[]S11 { return nil })
}

func u00720() string {
	v := v27_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00722() string {
	a, b := v27_1(), v27_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v27_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([][]S11{a}, [][]S11{b}), reflect.DeepEqual(map[string][]S11{"k": a}, map[string][]S11{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00723() string {
	t := reflect.TypeFor[[]S11]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v27_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00724() string {
	v := v27_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00725() string {
	xs := [][]S11{v27_1(), v27_2(), v27_3(), v27_1()}
	key := func(v []S11) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := [][]S11{v27_3(), v27_1(), v27_2(), v27_1()}
	slices.SortFunc(ys, func(a, b []S11) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v27_2(), func(a, b []S11) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b []S11) int { return cmp.Compare(key(a), key(b)) }))
}

func u00726() string {
	m := map[string][]S11{"b": v27_1(), "a": v27_2(), "c": v27_3()}
	ml := map[Level][]S11{2: v27_1(), 1: v27_2()}
	mp := map[int]*[]S11{3: ptr(v27_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level][]S11
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00728() string {
	g := G1[[]S11]{V: v27_1(), Vs: [][]S11{v27_2(), v27_3()}, M: map[string][]S11{"k": v27_2()}, P: ptr(v27_3())}
	b, err := json.Marshal(g)
	var back G1[[]S11]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[[]S11]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00729() string {
	v := v28_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00730() string {
	b, err := json.MarshalIndent(v28_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00731() string {
	v := v28_1()
	b, _ := json.Marshal(&v)
	var x Small
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00732() string {
	src := v28_1()
	b, _ := json.Marshal(&src)
	x := v28_2()
	err := json.Unmarshal(b, &x)
	y := v28_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00733() string {
	b, _ := json.Marshal(v28_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x Small
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y Small
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S21
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00734() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x Small
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00735() string {
	v := v28_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x Small
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00736() string {
	b, _ := xml.Marshal(v28_1())
	x := v28_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y Small
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00737() string {
	v := v28_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x Small
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00738() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v28_1())
	e2 := enc.Encode(v28_2())
	e3 := enc.Encode([]Small{v28_3()})
	dec := gob.NewDecoder(&buf)
	var a Small
	d1 := dec.Decode(&a)
	b := v28_3()
	d2 := dec.Decode(&b)
	var c []Small
	d3 := dec.Decode(&c)
	var z Small
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00739() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v28_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00740() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v28_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00741() string {
	return fmt.Sprintf("%v", v28_1())
}

func u00742() string {
	return fmt.Sprintf("%+v", v28_1())
}

func u00743() string {
	return fmt.Sprintf("%#v", v28_1())
}

func u00744() string {
	return fmt.Sprintf("%#v|%#v|%#v", []Small{v28_2()}, map[string]Small{"k": v28_3()}, struct{ P *Small }{})
}

func u00745() string {
	v := v28_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []Small{v}, map[string]Small{}, func(Small) *Small { return nil })
}

func u00746() string {
	v := v28_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00747() string {
	v := v28_3()
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)
}

func u00748() string {
	a, b := v28_1(), v28_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v28_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]Small{a}, []Small{b}), reflect.DeepEqual(map[string]Small{"k": a}, map[string]Small{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00749() string {
	t := reflect.TypeFor[Small]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v28_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00750() string {
	v := v28_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00751() string {
	xs := []Small{v28_1(), v28_2(), v28_3(), v28_1()}
	key := func(v Small) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []Small{v28_3(), v28_1(), v28_2(), v28_1()}
	slices.SortFunc(ys, func(a, b Small) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v28_2(), func(a, b Small) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b Small) int { return cmp.Compare(key(a), key(b)) }))
}

func u00752() string {
	m := map[string]Small{"b": v28_1(), "a": v28_2(), "c": v28_3()}
	ml := map[Level]Small{2: v28_1(), 1: v28_2()}
	mp := map[int]*Small{3: ptr(v28_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]Small
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00753() string {
	m := map[Small]int{}
	m[v28_1()]++
	m[v28_2()] += 10
	m[v28_1()]++
	a, b := v28_1(), v28_1()
	return fmt.Sprint(len(m), m[a], a == b, a == v28_2(), any(a) == any(b), dump(m))
}

func u00754() string {
	g := G1[Small]{V: v28_1(), Vs: []Small{v28_2(), v28_3()}, M: map[string]Small{"k": v28_2()}, P: ptr(v28_3())}
	b, err := json.Marshal(g)
	var back G1[Small]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[Small]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func u00755() string {
	v := v29_1()
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)
}

func u00756() string {
	b, err := json.MarshalIndent(v29_2(), ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))
}

func u00757() string {
	v := v29_1()
	b, _ := json.Marshal(&v)
	var x map[StrV]bool
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))
}

func u00758() string {
	src := v29_1()
	b, _ := json.Marshal(&src)
	x := v29_2()
	err := json.Unmarshal(b, &x)
	y := v29_3()
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)
}

func u00759() string {
	b, _ := json.Marshal(v29_1())
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x map[StrV]bool
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y map[StrV]bool
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o S16
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())
}

func u00760() string {
	out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"F0\":{\"x\":1}}", "{\"F0\":\"s\"}", "{\"F0\":123456789012345678901234567890}", "{\"F0\":[true]}", "{\"F0\":null}", "{\"F0\":-1.5}", "[{\"F0\":1}]", "{\"F0\":1}x"} {
		var x map[StrV]bool
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out
}

func u00761() string {
	v := v29_1()
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x map[StrV]bool
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)
}

func u00762() string {
	b, _ := xml.Marshal(v29_1())
	x := v29_2()
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><F0>zz</F0></a>", "<a F0=\"q\"><F0>1</F0><F0>2</F0></a>", "<a>&bogus;</a>"} {
		var y map[StrV]bool
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out
}

func u00763() string {
	v := v29_1()
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x map[StrV]bool
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))
}

func u00764() string {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode(v29_1())
	e2 := enc.Encode(v29_2())
	e3 := enc.Encode([]map[StrV]bool{v29_3()})
	dec := gob.NewDecoder(&buf)
	var a map[StrV]bool
	d1 := dec.Decode(&a)
	b := v29_3()
	d2 := dec.Decode(&b)
	var c []map[StrV]bool
	d3 := dec.Decode(&c)
	var z map[StrV]bool
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))
}

func u00765() string {
	t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse("{{dump .}}|{{printf \"%T\" .}}|{{if .}}T{{else}}F{{end}}")
	if err != nil {
		return err.Error()
	}
	v := v29_1()
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)
}

func u00766() string {
	out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, v29_2())
		out += fmt.Sprintf("%v;", err)
	}
	return out
}

func u00767() string {
	return fmt.Sprintf("%v", v29_1())
}

func u00768() string {
	return fmt.Sprintf("%+v", v29_1())
}

func u00769() string {
	return fmt.Sprintf("%#v", v29_1())
}

func u00770() string {
	return fmt.Sprintf("%#v|%#v|%#v", []map[StrV]bool{v29_2()}, map[string]map[StrV]bool{"k": v29_3()}, struct{ P *map[StrV]bool }{})
}

func u00771() string {
	v := v29_1()
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []map[StrV]bool{v}, map[string]map[StrV]bool{}, func(map[StrV]bool) *map[StrV]bool { return nil })
}

func u00772() string {
	v := v29_2()
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)
}

func u00774() string {
	a, b := v29_1(), v29_1()
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, v29_2()), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]map[StrV]bool{a}, []map[StrV]bool{b}), reflect.DeepEqual(map[string]map[StrV]bool{"k": a}, map[string]map[StrV]bool{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))
}

func u00775() string {
	t := reflect.TypeFor[map[StrV]bool]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf(v29_1()) == t)
	if t.Kind() == reflect.Struct {
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			out += fmt.Sprintf(" %s:%s:%q:%v:%v:%v:%s", f.Name, f.Type, f.Tag, f.Anonymous, f.IsExported(), f.Index, f.Tag.Get("json"))
		}
		for _, f := range reflect.VisibleFields(t) {
			out += " " + f.Name + fmt.Sprint(f.Index)
		}
	}
	for i := 0; i < pt.NumMethod(); i++ {
		m := pt.Method(i)
		out += " " + m.Name + ":" + m.Type.String()
	}
	return out
}

func u00776() string {
	v := v29_1()
	rv := reflect.ValueOf(&v).Elem()
	out := fmt.Sprint(rv.Kind(), rv.IsZero(), rv.CanSet(), rv.CanAddr(), rv.Type() == reflect.TypeOf(v))
	if rv.Kind() == reflect.Struct {
		for i := 0; i < rv.NumField(); i++ {
			f := rv.Field(i)
			out += fmt.Sprintf(" %v:%v:%v:%v", f.Kind(), f.CanSet(), f.CanInterface(), f.IsZero())
			if f.CanSet() && i%2 == 0 {
				f.SetZero()
			}
		}
	}
	out += " " + dump(v)
	n := reflect.New(rv.Type()).Elem()
	n.Set(rv)
	rv.Set(reflect.Zero(rv.Type()))
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))
}

func u00777() string {
	xs := []map[StrV]bool{v29_1(), v29_2(), v29_3(), v29_1()}
	key := func(v map[StrV]bool) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []map[StrV]bool{v29_3(), v29_1(), v29_2(), v29_1()}
	slices.SortFunc(ys, func(a, b map[StrV]bool) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, v29_2(), func(a, b map[StrV]bool) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b map[StrV]bool) int { return cmp.Compare(key(a), key(b)) }))
}

func u00778() string {
	m := map[string]map[StrV]bool{"b": v29_1(), "a": v29_2(), "c": v29_3()}
	ml := map[Level]map[StrV]bool{2: v29_1(), 1: v29_2()}
	mp := map[int]*map[StrV]bool{3: ptr(v29_3()), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]map[StrV]bool
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))
}

func u00780() string {
	g := G1[map[StrV]bool]{V: v29_1(), Vs: []map[StrV]bool{v29_2(), v29_3()}, M: map[string]map[StrV]bool{"k": v29_2()}, P: ptr(v29_3())}
	b, err := json.Marshal(g)
	var back G1[map[StrV]bool]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[map[StrV]bool]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))
}

func main() {
	show(1, "json S0", u00001)
	show(2, "json indent S0", u00002)
	show(3, "json fresh S0", u00003)
	show(4, "json filled S0", u00004)
	show(5, "json decoder S0", u00005)
	show(6, "json errors S0", u00006)
	show(7, "xml S0", u00007)
	show(8, "xml filled and errors S0", u00008)
	show(9, "gob S0", u00009)
	show(10, "gob stream S0", u00010)
	show(11, "template S0", u00011)
	show(12, "template errors S0", u00012)
	show(13, "fmt v S0", u00013)
	show(14, "fmt plus v S0", u00014)
	show(15, "fmt sharp v S0", u00015)
	show(17, "fmt types S0", u00017)
	show(18, "fmt verbs S0", u00018)
	show(19, "fmt widths S0", u00019)
	show(20, "deep equal S0", u00020)
	show(21, "reflect type S0", u00021)
	show(22, "reflect value S0", u00022)
	show(23, "sort S0", u00023)
	show(24, "maps S0", u00024)
	show(26, "generic wrap S0", u00026)
	show(27, "json S1", u00027)
	show(28, "json indent S1", u00028)
	show(29, "json fresh S1", u00029)
	show(30, "json filled S1", u00030)
	show(31, "json decoder S1", u00031)
	show(32, "json errors S1", u00032)
	show(33, "xml S1", u00033)
	show(34, "xml filled and errors S1", u00034)
	show(35, "gob S1", u00035)
	show(36, "gob stream S1", u00036)
	show(37, "template S1", u00037)
	show(39, "fmt v S1", u00039)
	show(40, "fmt plus v S1", u00040)
	show(41, "fmt sharp v S1", u00041)
	show(43, "fmt types S1", u00043)
	show(45, "fmt widths S1", u00045)
	show(46, "deep equal S1", u00046)
	show(47, "reflect type S1", u00047)
	show(48, "reflect value S1", u00048)
	show(49, "sort S1", u00049)
	show(50, "maps S1", u00050)
	show(52, "generic wrap S1", u00052)
	show(53, "json S2", u00053)
	show(54, "json indent S2", u00054)
	show(55, "json fresh S2", u00055)
	show(56, "json filled S2", u00056)
	show(57, "json decoder S2", u00057)
	show(58, "json errors S2", u00058)
	show(59, "xml S2", u00059)
	show(60, "xml filled and errors S2", u00060)
	show(61, "gob S2", u00061)
	show(62, "gob stream S2", u00062)
	show(63, "template S2", u00063)
	show(69, "fmt types S2", u00069)
	show(72, "deep equal S2", u00072)
	show(73, "reflect type S2", u00073)
	show(74, "reflect value S2", u00074)
	show(75, "sort S2", u00075)
	show(76, "maps S2", u00076)
	show(78, "generic wrap S2", u00078)
	show(79, "json S3", u00079)
	show(80, "json indent S3", u00080)
	show(81, "json fresh S3", u00081)
	show(82, "json filled S3", u00082)
	show(83, "json decoder S3", u00083)
	show(84, "json errors S3", u00084)
	show(85, "xml S3", u00085)
	show(86, "xml filled and errors S3", u00086)
	show(87, "gob S3", u00087)
	show(88, "gob stream S3", u00088)
	show(89, "template S3", u00089)
	show(95, "fmt types S3", u00095)
	show(98, "deep equal S3", u00098)
	show(99, "reflect type S3", u00099)
	show(100, "reflect value S3", u00100)
	show(101, "sort S3", u00101)
	show(102, "maps S3", u00102)
	show(104, "generic wrap S3", u00104)
	show(105, "json S4", u00105)
	show(106, "json indent S4", u00106)
	show(107, "json fresh S4", u00107)
	show(108, "json filled S4", u00108)
	show(109, "json decoder S4", u00109)
	show(110, "json errors S4", u00110)
	show(111, "xml S4", u00111)
	show(112, "xml filled and errors S4", u00112)
	show(113, "gob S4", u00113)
	show(114, "gob stream S4", u00114)
	show(115, "template S4", u00115)
	show(116, "template errors S4", u00116)
	show(117, "fmt v S4", u00117)
	show(118, "fmt plus v S4", u00118)
	show(121, "fmt types S4", u00121)
	show(122, "fmt verbs S4", u00122)
	show(124, "deep equal S4", u00124)
	show(125, "reflect type S4", u00125)
	show(126, "reflect value S4", u00126)
	show(127, "sort S4", u00127)
	show(128, "maps S4", u00128)
	show(130, "generic wrap S4", u00130)
	show(131, "json S5", u00131)
	show(132, "json indent S5", u00132)
	show(133, "json fresh S5", u00133)
	show(134, "json filled S5", u00134)
	show(135, "json decoder S5", u00135)
	show(136, "json errors S5", u00136)
	show(137, "xml S5", u00137)
	show(138, "xml filled and errors S5", u00138)
	show(139, "gob S5", u00139)
	show(140, "gob stream S5", u00140)
	show(141, "template S5", u00141)
	show(142, "template errors S5", u00142)
	show(143, "fmt v S5", u00143)
	show(144, "fmt plus v S5", u00144)
	show(147, "fmt types S5", u00147)
	show(150, "deep equal S5", u00150)
	show(151, "reflect type S5", u00151)
	show(152, "reflect value S5", u00152)
	show(153, "sort S5", u00153)
	show(154, "maps S5", u00154)
	show(156, "generic wrap S5", u00156)
	show(157, "json S6", u00157)
	show(158, "json indent S6", u00158)
	show(159, "json fresh S6", u00159)
	show(160, "json filled S6", u00160)
	show(161, "json decoder S6", u00161)
	show(162, "json errors S6", u00162)
	show(163, "xml S6", u00163)
	show(164, "xml filled and errors S6", u00164)
	show(165, "gob S6", u00165)
	show(166, "gob stream S6", u00166)
	show(167, "template S6", u00167)
	show(168, "template errors S6", u00168)
	show(169, "fmt v S6", u00169)
	show(170, "fmt plus v S6", u00170)
	show(171, "fmt sharp v S6", u00171)
	show(172, "fmt sharp v others S6", u00172)
	show(173, "fmt types S6", u00173)
	show(174, "fmt verbs S6", u00174)
	show(175, "fmt widths S6", u00175)
	show(176, "deep equal S6", u00176)
	show(177, "reflect type S6", u00177)
	show(178, "reflect value S6", u00178)
	show(179, "sort S6", u00179)
	show(180, "maps S6", u00180)
	show(181, "map key S6", u00181)
	show(182, "generic wrap S6", u00182)
	show(183, "json S7", u00183)
	show(184, "json indent S7", u00184)
	show(185, "json fresh S7", u00185)
	show(186, "json filled S7", u00186)
	show(187, "json decoder S7", u00187)
	show(188, "json errors S7", u00188)
	show(189, "xml S7", u00189)
	show(190, "xml filled and errors S7", u00190)
	show(191, "gob S7", u00191)
	show(192, "gob stream S7", u00192)
	show(193, "template S7", u00193)
	show(195, "fmt v S7", u00195)
	show(196, "fmt plus v S7", u00196)
	show(197, "fmt sharp v S7", u00197)
	show(199, "fmt types S7", u00199)
	show(202, "deep equal S7", u00202)
	show(203, "reflect type S7", u00203)
	show(204, "reflect value S7", u00204)
	show(205, "sort S7", u00205)
	show(206, "maps S7", u00206)
	show(208, "generic wrap S7", u00208)
	show(209, "json S8", u00209)
	show(210, "json indent S8", u00210)
	show(211, "json fresh S8", u00211)
	show(212, "json filled S8", u00212)
	show(213, "json decoder S8", u00213)
	show(214, "json errors S8", u00214)
	show(215, "xml S8", u00215)
	show(216, "xml filled and errors S8", u00216)
	show(217, "gob S8", u00217)
	show(218, "gob stream S8", u00218)
	show(219, "template S8", u00219)
	show(220, "template errors S8", u00220)
	show(221, "fmt v S8", u00221)
	show(222, "fmt plus v S8", u00222)
	show(223, "fmt sharp v S8", u00223)
	show(225, "fmt types S8", u00225)
	show(226, "fmt verbs S8", u00226)
	show(228, "deep equal S8", u00228)
	show(229, "reflect type S8", u00229)
	show(230, "reflect value S8", u00230)
	show(231, "sort S8", u00231)
	show(232, "maps S8", u00232)
	show(234, "generic wrap S8", u00234)
	show(235, "json S9", u00235)
	show(236, "json indent S9", u00236)
	show(237, "json fresh S9", u00237)
	show(238, "json filled S9", u00238)
	show(239, "json decoder S9", u00239)
	show(240, "json errors S9", u00240)
	show(241, "xml S9", u00241)
	show(242, "xml filled and errors S9", u00242)
	show(243, "gob S9", u00243)
	show(244, "gob stream S9", u00244)
	show(245, "template S9", u00245)
	show(246, "template errors S9", u00246)
	show(247, "fmt v S9", u00247)
	show(248, "fmt plus v S9", u00248)
	show(249, "fmt sharp v S9", u00249)
	show(250, "fmt sharp v others S9", u00250)
	show(251, "fmt types S9", u00251)
	show(252, "fmt verbs S9", u00252)
	show(254, "deep equal S9", u00254)
	show(255, "reflect type S9", u00255)
	show(256, "reflect value S9", u00256)
	show(257, "sort S9", u00257)
	show(258, "maps S9", u00258)
	show(260, "generic wrap S9", u00260)
	show(261, "json S10", u00261)
	show(262, "json indent S10", u00262)
	show(263, "json fresh S10", u00263)
	show(264, "json filled S10", u00264)
	show(265, "json decoder S10", u00265)
	show(266, "json errors S10", u00266)
	show(267, "xml S10", u00267)
	show(268, "xml filled and errors S10", u00268)
	show(269, "gob S10", u00269)
	show(270, "gob stream S10", u00270)
	show(271, "template S10", u00271)
	show(277, "fmt types S10", u00277)
	show(279, "fmt widths S10", u00279)
	show(280, "deep equal S10", u00280)
	show(281, "reflect type S10", u00281)
	show(282, "reflect value S10", u00282)
	show(283, "sort S10", u00283)
	show(284, "maps S10", u00284)
	show(286, "generic wrap S10", u00286)
	show(287, "json S11", u00287)
	show(288, "json indent S11", u00288)
	show(289, "json fresh S11", u00289)
	show(290, "json filled S11", u00290)
	show(291, "json decoder S11", u00291)
	show(292, "json errors S11", u00292)
	show(293, "xml S11", u00293)
	show(294, "xml filled and errors S11", u00294)
	show(295, "gob S11", u00295)
	show(296, "gob stream S11", u00296)
	show(297, "template S11", u00297)
	show(298, "template errors S11", u00298)
	show(299, "fmt v S11", u00299)
	show(300, "fmt plus v S11", u00300)
	show(303, "fmt types S11", u00303)
	show(306, "deep equal S11", u00306)
	show(307, "reflect type S11", u00307)
	show(308, "reflect value S11", u00308)
	show(309, "sort S11", u00309)
	show(310, "maps S11", u00310)
	show(311, "map key S11", u00311)
	show(312, "generic wrap S11", u00312)
	show(313, "json S12", u00313)
	show(314, "json indent S12", u00314)
	show(315, "json fresh S12", u00315)
	show(316, "json filled S12", u00316)
	show(317, "json decoder S12", u00317)
	show(318, "json errors S12", u00318)
	show(319, "xml S12", u00319)
	show(320, "xml filled and errors S12", u00320)
	show(321, "gob S12", u00321)
	show(322, "gob stream S12", u00322)
	show(323, "template S12", u00323)
	show(329, "fmt types S12", u00329)
	show(332, "deep equal S12", u00332)
	show(333, "reflect type S12", u00333)
	show(334, "reflect value S12", u00334)
	show(335, "sort S12", u00335)
	show(336, "maps S12", u00336)
	show(338, "generic wrap S12", u00338)
	show(339, "json S13", u00339)
	show(340, "json indent S13", u00340)
	show(341, "json fresh S13", u00341)
	show(342, "json filled S13", u00342)
	show(343, "json decoder S13", u00343)
	show(344, "json errors S13", u00344)
	show(345, "xml S13", u00345)
	show(346, "xml filled and errors S13", u00346)
	show(347, "gob S13", u00347)
	show(348, "gob stream S13", u00348)
	show(349, "template S13", u00349)
	show(355, "fmt types S13", u00355)
	show(358, "deep equal S13", u00358)
	show(359, "reflect type S13", u00359)
	show(360, "reflect value S13", u00360)
	show(361, "sort S13", u00361)
	show(362, "maps S13", u00362)
	show(364, "generic wrap S13", u00364)
	show(365, "json S14", u00365)
	show(366, "json indent S14", u00366)
	show(367, "json fresh S14", u00367)
	show(368, "json filled S14", u00368)
	show(369, "json decoder S14", u00369)
	show(370, "json errors S14", u00370)
	show(371, "xml S14", u00371)
	show(372, "xml filled and errors S14", u00372)
	show(373, "gob S14", u00373)
	show(374, "gob stream S14", u00374)
	show(375, "template S14", u00375)
	show(377, "fmt v S14", u00377)
	show(378, "fmt plus v S14", u00378)
	show(379, "fmt sharp v S14", u00379)
	show(381, "fmt types S14", u00381)
	show(384, "deep equal S14", u00384)
	show(385, "reflect type S14", u00385)
	show(386, "reflect value S14", u00386)
	show(387, "sort S14", u00387)
	show(388, "maps S14", u00388)
	show(390, "generic wrap S14", u00390)
	show(391, "json S15", u00391)
	show(392, "json indent S15", u00392)
	show(393, "json fresh S15", u00393)
	show(394, "json filled S15", u00394)
	show(395, "json decoder S15", u00395)
	show(396, "json errors S15", u00396)
	show(397, "xml S15", u00397)
	show(398, "xml filled and errors S15", u00398)
	show(399, "gob S15", u00399)
	show(400, "gob stream S15", u00400)
	show(401, "template S15", u00401)
	show(402, "template errors S15", u00402)
	show(403, "fmt v S15", u00403)
	show(404, "fmt plus v S15", u00404)
	show(407, "fmt types S15", u00407)
	show(408, "fmt verbs S15", u00408)
	show(410, "deep equal S15", u00410)
	show(411, "reflect type S15", u00411)
	show(412, "reflect value S15", u00412)
	show(413, "sort S15", u00413)
	show(414, "maps S15", u00414)
	show(416, "generic wrap S15", u00416)
	show(417, "json S16", u00417)
	show(418, "json indent S16", u00418)
	show(419, "json fresh S16", u00419)
	show(420, "json filled S16", u00420)
	show(421, "json decoder S16", u00421)
	show(422, "json errors S16", u00422)
	show(423, "xml S16", u00423)
	show(424, "xml filled and errors S16", u00424)
	show(425, "gob S16", u00425)
	show(426, "gob stream S16", u00426)
	show(427, "template S16", u00427)
	show(428, "template errors S16", u00428)
	show(429, "fmt v S16", u00429)
	show(430, "fmt plus v S16", u00430)
	show(431, "fmt sharp v S16", u00431)
	show(433, "fmt types S16", u00433)
	show(434, "fmt verbs S16", u00434)
	show(436, "deep equal S16", u00436)
	show(437, "reflect type S16", u00437)
	show(438, "reflect value S16", u00438)
	show(439, "sort S16", u00439)
	show(440, "maps S16", u00440)
	show(442, "generic wrap S16", u00442)
	show(443, "json S17", u00443)
	show(444, "json indent S17", u00444)
	show(445, "json fresh S17", u00445)
	show(446, "json filled S17", u00446)
	show(447, "json decoder S17", u00447)
	show(448, "json errors S17", u00448)
	show(449, "xml S17", u00449)
	show(450, "xml filled and errors S17", u00450)
	show(451, "gob S17", u00451)
	show(452, "gob stream S17", u00452)
	show(453, "template S17", u00453)
	show(454, "template errors S17", u00454)
	show(455, "fmt v S17", u00455)
	show(456, "fmt plus v S17", u00456)
	show(457, "fmt sharp v S17", u00457)
	show(458, "fmt sharp v others S17", u00458)
	show(459, "fmt types S17", u00459)
	show(460, "fmt verbs S17", u00460)
	show(462, "deep equal S17", u00462)
	show(463, "reflect type S17", u00463)
	show(464, "reflect value S17", u00464)
	show(465, "sort S17", u00465)
	show(466, "maps S17", u00466)
	show(468, "generic wrap S17", u00468)
	show(469, "json S18", u00469)
	show(470, "json indent S18", u00470)
	show(471, "json fresh S18", u00471)
	show(472, "json filled S18", u00472)
	show(473, "json decoder S18", u00473)
	show(474, "json errors S18", u00474)
	show(475, "xml S18", u00475)
	show(476, "xml filled and errors S18", u00476)
	show(477, "gob S18", u00477)
	show(478, "gob stream S18", u00478)
	show(479, "template S18", u00479)
	show(481, "fmt v S18", u00481)
	show(482, "fmt plus v S18", u00482)
	show(483, "fmt sharp v S18", u00483)
	show(485, "fmt types S18", u00485)
	show(488, "deep equal S18", u00488)
	show(489, "reflect type S18", u00489)
	show(490, "reflect value S18", u00490)
	show(491, "sort S18", u00491)
	show(492, "maps S18", u00492)
	show(494, "generic wrap S18", u00494)
	show(495, "json S19", u00495)
	show(496, "json indent S19", u00496)
	show(497, "json fresh S19", u00497)
	show(498, "json filled S19", u00498)
	show(499, "json decoder S19", u00499)
	show(500, "json errors S19", u00500)
	show(501, "xml S19", u00501)
	show(502, "xml filled and errors S19", u00502)
	show(503, "gob S19", u00503)
	show(504, "gob stream S19", u00504)
	show(505, "template S19", u00505)
	show(511, "fmt types S19", u00511)
	show(514, "deep equal S19", u00514)
	show(515, "reflect type S19", u00515)
	show(516, "reflect value S19", u00516)
	show(517, "sort S19", u00517)
	show(518, "maps S19", u00518)
	show(520, "generic wrap S19", u00520)
	show(521, "json S20", u00521)
	show(522, "json indent S20", u00522)
	show(523, "json fresh S20", u00523)
	show(524, "json filled S20", u00524)
	show(525, "json decoder S20", u00525)
	show(526, "json errors S20", u00526)
	show(527, "xml S20", u00527)
	show(528, "xml filled and errors S20", u00528)
	show(529, "gob S20", u00529)
	show(530, "gob stream S20", u00530)
	show(531, "template S20", u00531)
	show(533, "fmt v S20", u00533)
	show(534, "fmt plus v S20", u00534)
	show(535, "fmt sharp v S20", u00535)
	show(537, "fmt types S20", u00537)
	show(540, "deep equal S20", u00540)
	show(541, "reflect type S20", u00541)
	show(542, "reflect value S20", u00542)
	show(543, "sort S20", u00543)
	show(544, "maps S20", u00544)
	show(545, "map key S20", u00545)
	show(546, "generic wrap S20", u00546)
	show(547, "json S21", u00547)
	show(548, "json indent S21", u00548)
	show(549, "json fresh S21", u00549)
	show(550, "json filled S21", u00550)
	show(551, "json decoder S21", u00551)
	show(552, "json errors S21", u00552)
	show(553, "xml S21", u00553)
	show(554, "xml filled and errors S21", u00554)
	show(555, "gob S21", u00555)
	show(556, "gob stream S21", u00556)
	show(557, "template S21", u00557)
	show(563, "fmt types S21", u00563)
	show(566, "deep equal S21", u00566)
	show(567, "reflect type S21", u00567)
	show(568, "reflect value S21", u00568)
	show(569, "sort S21", u00569)
	show(570, "maps S21", u00570)
	show(572, "generic wrap S21", u00572)
	show(573, "json time.Duration", u00573)
	show(574, "json indent time.Duration", u00574)
	show(575, "json fresh time.Duration", u00575)
	show(576, "json filled time.Duration", u00576)
	show(577, "json decoder time.Duration", u00577)
	show(578, "json errors time.Duration", u00578)
	show(579, "xml time.Duration", u00579)
	show(580, "xml filled and errors time.Duration", u00580)
	show(581, "gob time.Duration", u00581)
	show(582, "gob stream time.Duration", u00582)
	show(583, "template time.Duration", u00583)
	show(584, "template errors time.Duration", u00584)
	show(585, "fmt v time.Duration", u00585)
	show(586, "fmt plus v time.Duration", u00586)
	show(587, "fmt sharp v time.Duration", u00587)
	show(588, "fmt sharp v others time.Duration", u00588)
	show(589, "fmt types time.Duration", u00589)
	show(590, "fmt verbs time.Duration", u00590)
	show(592, "deep equal time.Duration", u00592)
	show(593, "reflect type time.Duration", u00593)
	show(594, "reflect value time.Duration", u00594)
	show(595, "sort time.Duration", u00595)
	show(596, "maps time.Duration", u00596)
	show(597, "map key time.Duration", u00597)
	show(598, "generic wrap time.Duration", u00598)
	show(599, "json Dict", u00599)
	show(600, "json indent Dict", u00600)
	show(601, "json fresh Dict", u00601)
	show(602, "json filled Dict", u00602)
	show(603, "json decoder Dict", u00603)
	show(604, "json errors Dict", u00604)
	show(605, "xml Dict", u00605)
	show(606, "xml filled and errors Dict", u00606)
	show(607, "gob Dict", u00607)
	show(608, "gob stream Dict", u00608)
	show(609, "template Dict", u00609)
	show(610, "template errors Dict", u00610)
	show(611, "fmt v Dict", u00611)
	show(612, "fmt plus v Dict", u00612)
	show(613, "fmt sharp v Dict", u00613)
	show(614, "fmt sharp v others Dict", u00614)
	show(615, "fmt types Dict", u00615)
	show(616, "fmt verbs Dict", u00616)
	show(617, "fmt widths Dict", u00617)
	show(618, "deep equal Dict", u00618)
	show(619, "reflect type Dict", u00619)
	show(620, "reflect value Dict", u00620)
	show(621, "sort Dict", u00621)
	show(622, "maps Dict", u00622)
	show(624, "generic wrap Dict", u00624)
	show(625, "json *int", u00625)
	show(626, "json indent *int", u00626)
	show(627, "json fresh *int", u00627)
	show(628, "json filled *int", u00628)
	show(629, "json decoder *int", u00629)
	show(630, "json errors *int", u00630)
	show(631, "xml *int", u00631)
	show(632, "xml filled and errors *int", u00632)
	show(633, "gob *int", u00633)
	show(634, "gob stream *int", u00634)
	show(635, "template *int", u00635)
	show(636, "template errors *int", u00636)
	show(641, "fmt types *int", u00641)
	show(644, "deep equal *int", u00644)
	show(645, "reflect type *int", u00645)
	show(646, "reflect value *int", u00646)
	show(647, "sort *int", u00647)
	show(648, "maps *int", u00648)
	show(649, "map key *int", u00649)
	show(650, "generic wrap *int", u00650)
	show(651, "json map[int][][2]JSONP", u00651)
	show(652, "json indent map[int][][2]JSONP", u00652)
	show(653, "json fresh map[int][][2]JSONP", u00653)
	show(654, "json filled map[int][][2]JSONP", u00654)
	show(655, "json decoder map[int][][2]JSONP", u00655)
	show(656, "json errors map[int][][2]JSONP", u00656)
	show(657, "xml map[int][][2]JSONP", u00657)
	show(658, "xml filled and errors map[int][][2]JSONP", u00658)
	show(659, "gob map[int][][2]JSONP", u00659)
	show(660, "gob stream map[int][][2]JSONP", u00660)
	show(661, "template map[int][][2]JSONP", u00661)
	show(662, "template errors map[int][][2]JSONP", u00662)
	show(663, "fmt v map[int][][2]JSONP", u00663)
	show(664, "fmt plus v map[int][][2]JSONP", u00664)
	show(665, "fmt sharp v map[int][][2]JSONP", u00665)
	show(666, "fmt sharp v others map[int][][2]JSONP", u00666)
	show(667, "fmt types map[int][][2]JSONP", u00667)
	show(668, "fmt verbs map[int][][2]JSONP", u00668)
	show(669, "fmt widths map[int][][2]JSONP", u00669)
	show(670, "deep equal map[int][][2]JSONP", u00670)
	show(671, "reflect type map[int][][2]JSONP", u00671)
	show(672, "reflect value map[int][][2]JSONP", u00672)
	show(673, "sort map[int][][2]JSONP", u00673)
	show(674, "maps map[int][][2]JSONP", u00674)
	show(676, "generic wrap map[int][][2]JSONP", u00676)
	show(677, "json G1[bool]", u00677)
	show(678, "json indent G1[bool]", u00678)
	show(679, "json fresh G1[bool]", u00679)
	show(680, "json filled G1[bool]", u00680)
	show(681, "json decoder G1[bool]", u00681)
	show(682, "json errors G1[bool]", u00682)
	show(683, "xml G1[bool]", u00683)
	show(684, "xml filled and errors G1[bool]", u00684)
	show(685, "gob G1[bool]", u00685)
	show(686, "gob stream G1[bool]", u00686)
	show(687, "template G1[bool]", u00687)
	show(688, "template errors G1[bool]", u00688)
	show(692, "fmt sharp v others G1[bool]", u00692)
	show(693, "fmt types G1[bool]", u00693)
	show(694, "fmt verbs G1[bool]", u00694)
	show(695, "fmt widths G1[bool]", u00695)
	show(696, "deep equal G1[bool]", u00696)
	show(697, "reflect type G1[bool]", u00697)
	show(698, "reflect value G1[bool]", u00698)
	show(699, "sort G1[bool]", u00699)
	show(700, "maps G1[bool]", u00700)
	show(702, "generic wrap G1[bool]", u00702)
	show(703, "json []S11", u00703)
	show(704, "json indent []S11", u00704)
	show(705, "json fresh []S11", u00705)
	show(706, "json filled []S11", u00706)
	show(707, "json decoder []S11", u00707)
	show(708, "json errors []S11", u00708)
	show(709, "xml []S11", u00709)
	show(710, "xml filled and errors []S11", u00710)
	show(711, "gob []S11", u00711)
	show(712, "gob stream []S11", u00712)
	show(713, "template []S11", u00713)
	show(714, "template errors []S11", u00714)
	show(715, "fmt v []S11", u00715)
	show(716, "fmt plus v []S11", u00716)
	show(719, "fmt types []S11", u00719)
	show(720, "fmt verbs []S11", u00720)
	show(722, "deep equal []S11", u00722)
	show(723, "reflect type []S11", u00723)
	show(724, "reflect value []S11", u00724)
	show(725, "sort []S11", u00725)
	show(726, "maps []S11", u00726)
	show(728, "generic wrap []S11", u00728)
	show(729, "json Small", u00729)
	show(730, "json indent Small", u00730)
	show(731, "json fresh Small", u00731)
	show(732, "json filled Small", u00732)
	show(733, "json decoder Small", u00733)
	show(734, "json errors Small", u00734)
	show(735, "xml Small", u00735)
	show(736, "xml filled and errors Small", u00736)
	show(737, "gob Small", u00737)
	show(738, "gob stream Small", u00738)
	show(739, "template Small", u00739)
	show(740, "template errors Small", u00740)
	show(741, "fmt v Small", u00741)
	show(742, "fmt plus v Small", u00742)
	show(743, "fmt sharp v Small", u00743)
	show(744, "fmt sharp v others Small", u00744)
	show(745, "fmt types Small", u00745)
	show(746, "fmt verbs Small", u00746)
	show(747, "fmt widths Small", u00747)
	show(748, "deep equal Small", u00748)
	show(749, "reflect type Small", u00749)
	show(750, "reflect value Small", u00750)
	show(751, "sort Small", u00751)
	show(752, "maps Small", u00752)
	show(753, "map key Small", u00753)
	show(754, "generic wrap Small", u00754)
	show(755, "json map[StrV]bool", u00755)
	show(756, "json indent map[StrV]bool", u00756)
	show(757, "json fresh map[StrV]bool", u00757)
	show(758, "json filled map[StrV]bool", u00758)
	show(759, "json decoder map[StrV]bool", u00759)
	show(760, "json errors map[StrV]bool", u00760)
	show(761, "xml map[StrV]bool", u00761)
	show(762, "xml filled and errors map[StrV]bool", u00762)
	show(763, "gob map[StrV]bool", u00763)
	show(764, "gob stream map[StrV]bool", u00764)
	show(765, "template map[StrV]bool", u00765)
	show(766, "template errors map[StrV]bool", u00766)
	show(767, "fmt v map[StrV]bool", u00767)
	show(768, "fmt plus v map[StrV]bool", u00768)
	show(769, "fmt sharp v map[StrV]bool", u00769)
	show(770, "fmt sharp v others map[StrV]bool", u00770)
	show(771, "fmt types map[StrV]bool", u00771)
	show(772, "fmt verbs map[StrV]bool", u00772)
	show(774, "deep equal map[StrV]bool", u00774)
	show(775, "reflect type map[StrV]bool", u00775)
	show(776, "reflect value map[StrV]bool", u00776)
	show(777, "sort map[StrV]bool", u00777)
	show(778, "maps map[StrV]bool", u00778)
	show(780, "generic wrap map[StrV]bool", u00780)
}
