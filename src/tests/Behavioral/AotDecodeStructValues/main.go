// Decoders build struct values no source code ever points to. encoding/json and encoding/gob
// allocate each map value, slice element and array element through reflect.New, so every struct
// below reaches golib's GoTypeOps for its operations at run time. Under the JIT any type answers;
// under Native AOT only a type whose operations compiled code names does, and a struct that is
// only a map value, an element or a key was named by nothing (exit 2, NotSupportedException
// "GoTypeOps`1[...] is missing native code" at the decoder's reflect.New).
//
// Each group runs under its own recover, so a refusal reads as one named line and the others
// still run. An argument selects one group (`AotDecodeStructValues 7`); with none, all run.
//
//	1-6   encoding/json: map value, slice element, array element, nested pointer, struct map key,
//	      a chan field
//	7-12  encoding/gob: the same shapes, 12 a pointer map key beside a chan field
//	13    encoding/xml: a slice element (the control: xml reaches no map and passed before)
//	14    a map value of a package main does not import (json and gob)
//	15    json inside generic code (the decoded type is a type parameter at the call)
//	16-17 json and gob: map values of named non-struct types (a number, a string, a slice),
//	      which the converter also emits as C# structs
//	18    json into a type defined over a struct with embeds: `type Alias Event` inside Event's own
//	      UnmarshalJSON, the usual way to decode the fields without calling the method again
//	19    the same over a struct of another package
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"os"
	"sort"
	"strings"

	"AotDecodeStructValues/lib"
)

// ---- encoding/json shapes ----

type jInner struct {
	A int
	B string
}

type jMapValue struct {
	ByKey map[string]jInner
}

type jElem struct {
	X float64
	T []string
}

type jSliceElem struct {
	List []jElem
}

type jArr struct {
	Y bool
	N uint8
}

type jArrayElem struct {
	Arr [2]jArr
}

type jLeaf struct {
	Z int
}

type jMid struct {
	Leaf map[string]jLeaf
}

type jNested struct {
	Mid *jMid
}

// jKey is a struct map key, spelled in text by its own methods.
type jKey struct {
	P, Q string
}

func (k jKey) MarshalText() ([]byte, error) { return []byte(k.P + "/" + k.Q), nil }

func (k *jKey) UnmarshalText(b []byte) error {
	p, q, _ := strings.Cut(string(b), "/")
	k.P, k.Q = p, q
	return nil
}

type jKeyed struct {
	Count map[jKey]int
}

// jChanField carries a chan field json skips (json refuses a pointer map key itself, at Unmarshal,
// so its pointer-key half is gob's: group 12).
type jChanField struct {
	C chan int `json:"-"`
	N int
}

// ---- encoding/gob shapes ----

type gInner struct {
	A int
	B string
}

type gMapValue struct {
	ByKey map[string]gInner
	Name  string
}

type gElem struct {
	X float64
}

type gSliceElem struct {
	List []gElem
}

type gArr struct {
	Y int
}

type gArrayElem struct {
	Arr [2]gArr
}

type gLeaf struct {
	Z int
}

type gMid struct {
	Leaf map[string]gLeaf
}

type gNested struct {
	Mid *gMid
}

type gKey struct {
	P, Q string
}

type gKeyed struct {
	Count map[gKey]int
}

type gPKey struct {
	S string
}

type gPointerKey struct {
	ByPtr map[*gPKey]int
	C     chan int
	N     int
}

// ---- encoding/xml control ----

type xItem struct {
	Name string `xml:"name"`
	Qty  int    `xml:"qty"`
}

type xOrder struct {
	XMLName xml.Name `xml:"order"`
	Items   []xItem  `xml:"item"`
}

// ---- named non-struct map values ----

type celsius float64

type label string

type tags []string

type nNamed struct {
	Temp  map[string]celsius
	Label map[string]label
	Tags  map[string]tags
}

// ---- a defined type over a struct with embeds ----

// Event's own UnmarshalJSON decodes into a type defined over it, which has the fields and not the
// method. Its embeds are fields of that type too, and the decoder takes a pointer to each.
type Meta struct {
	Source string
}

type Trace struct {
	ID int
}

type Event struct {
	Meta
	*Trace
	Name string `json:"name"`
}

func (e *Event) UnmarshalJSON(b []byte) error {
	type Alias Event
	return json.Unmarshal(b, (*Alias)(e))
}

type stamped lib.Stamped

// ---- generic decode ----

type genInner struct {
	N int
}

type genOuter struct {
	M map[string]genInner
}

func decodeJSON[T any](data string) (T, error) {
	var v T
	err := json.Unmarshal([]byte(data), &v)
	return v, err
}

func run(name string, f func()) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: recovered: %v\n", name, r)
		}
	}()
	f()
}

func check(name string, err error) {
	if err != nil {
		fmt.Printf("%s: error: %v\n", name, err)
	}
}

func jsonRoundTrip[T any](name, data string) {
	run(name, func() {
		var v T
		check(name+" unmarshal", json.Unmarshal([]byte(data), &v))
		fmt.Printf("%s decoded: %+v\n", name, v)
		out, err := json.Marshal(v)
		check(name+" marshal", err)
		fmt.Printf("%s encoded: %s\n", name, out)
	})
}

func gobRoundTrip[T any](name string, in T, show func(T) string) {
	run(name, func() {
		var buf bytes.Buffer
		check(name+" encode", gob.NewEncoder(&buf).Encode(in))
		var out T
		check(name+" decode", gob.NewDecoder(&buf).Decode(&out))
		fmt.Printf("%s decoded: %s\n", name, show(out))
	})
}

func plus[T any](v T) string { return fmt.Sprintf("%+v", v) }

func main() {
	only := ""
	if len(os.Args) > 1 {
		only = os.Args[1]
	}
	want := func(group string) bool { return only == "" || only == group }

	if want("1") {
		jsonRoundTrip[jMapValue]("1 json map value", `{"ByKey":{"a":{"A":1,"B":"x"},"b":{"A":2,"B":"y"}}}`)
	}
	if want("2") {
		jsonRoundTrip[jSliceElem]("2 json slice element", `{"List":[{"X":1.5,"T":["p","q"]},{"X":-2,"T":null}]}`)
	}
	if want("3") {
		jsonRoundTrip[jArrayElem]("3 json array element", `{"Arr":[{"Y":true,"N":7},{"Y":false,"N":255}]}`)
	}
	if want("4") {
		run("4 json nested pointer", func() {
			var v jNested
			check("4 unmarshal", json.Unmarshal([]byte(`{"Mid":{"Leaf":{"k":{"Z":9},"j":{"Z":-1}}}}`), &v))
			fmt.Printf("4 json nested pointer decoded: %+v\n", *v.Mid)
			out, err := json.Marshal(v)
			check("4 marshal", err)
			fmt.Printf("4 json nested pointer encoded: %s\n", out)
		})
	}
	if want("5") {
		jsonRoundTrip[jKeyed]("5 json struct map key", `{"Count":{"a/b":3,"c/d":4}}`)
	}
	if want("6") {
		run("6 json chan field", func() {
			var v jChanField
			check("6 unmarshal", json.Unmarshal([]byte(`{"N":5}`), &v))
			fmt.Printf("6 json chan field decoded: N=%d chan nil %v\n", v.N, v.C == nil)
			out, err := json.Marshal(v)
			check("6 marshal", err)
			fmt.Printf("6 json chan field encoded: %s\n", out)
		})
	}
	if want("7") {
		gobRoundTrip("7 gob map value", gMapValue{ByKey: map[string]gInner{"a": {1, "x"}, "b": {2, "y"}}, Name: "n"}, plus[gMapValue])
	}
	if want("8") {
		gobRoundTrip("8 gob slice element", gSliceElem{List: []gElem{{1.5}, {-2}}}, plus[gSliceElem])
	}
	if want("9") {
		gobRoundTrip("9 gob array element", gArrayElem{Arr: [2]gArr{{3}, {4}}}, plus[gArrayElem])
	}
	if want("10") {
		gobRoundTrip("10 gob nested pointer", gNested{Mid: &gMid{Leaf: map[string]gLeaf{"k": {9}}}},
			func(v gNested) string { return fmt.Sprintf("%+v", *v.Mid) })
	}
	if want("11") {
		gobRoundTrip("11 gob struct map key", gKeyed{Count: map[gKey]int{{"a", "b"}: 3, {"c", "d"}: 4}}, plus[gKeyed])
	}
	if want("12") {
		gobRoundTrip("12 gob pointer map key and chan field",
			gPointerKey{ByPtr: map[*gPKey]int{{"k1"}: 1, {"k2"}: 2}, C: make(chan int), N: 5},
			func(v gPointerKey) string {
				var keys []string
				for k, n := range v.ByPtr {
					keys = append(keys, fmt.Sprintf("%s=%d", k.S, n))
				}
				sort.Strings(keys)
				return fmt.Sprintf("%v N=%d chan nil %v", keys, v.N, v.C == nil)
			})
	}
	if want("13") {
		run("13 xml slice element", func() {
			var o xOrder
			check("13 unmarshal", xml.Unmarshal([]byte(`<order><item><name>a</name><qty>1</qty></item><item><name>b</name><qty>2</qty></item></order>`), &o))
			fmt.Printf("13 xml slice element decoded: %+v\n", o.Items)
			out, err := xml.Marshal(o)
			check("13 marshal", err)
			fmt.Printf("13 xml slice element encoded: %s\n", out)
		})
	}
	if want("14") {
		jsonRoundTrip[lib.Config]("14 json unimported map value", `{"Name":"c","Items":{"i":{"Code":7,"Label":"seven"}}}`)
		run("14 gob unimported map value", func() {
			var in lib.Config
			check("14 seed", json.Unmarshal([]byte(`{"Name":"g","Items":{"j":{"Code":8,"Label":"eight"}}}`), &in))
			var buf bytes.Buffer
			check("14 encode", gob.NewEncoder(&buf).Encode(in))
			var out lib.Config
			check("14 decode", gob.NewDecoder(&buf).Decode(&out))
			fmt.Printf("14 gob unimported map value decoded: %+v\n", out)
		})
	}
	if want("15") {
		run("15 json generic decode", func() {
			v, err := decodeJSON[genOuter](`{"M":{"a":{"N":1},"b":{"N":2}}}`)
			check("15 unmarshal", err)
			fmt.Println("15 json generic decode decoded:", len(v.M), v.M["a"].N, v.M["b"].N)
		})
	}
	if want("16") {
		jsonRoundTrip[nNamed]("16 json named map values", `{"Temp":{"t":21.5},"Label":{"l":"x"},"Tags":{"g":["a","b"]}}`)
	}
	if want("17") {
		gobRoundTrip("17 gob named map values",
			nNamed{Temp: map[string]celsius{"t": 21.5}, Label: map[string]label{"l": "x"}, Tags: map[string]tags{"g": {"a", "b"}}}, plus[nNamed])
	}
	if want("18") {
		run("18 json defined type with embeds", func() {
			e := Event{Trace: &Trace{}}
			check("18 unmarshal", json.Unmarshal([]byte(`{"Source":"s","ID":7,"name":"n"}`), &e))
			fmt.Println("18 json defined type with embeds decoded:", e.Source, e.ID, e.Name)
		})
	}
	if want("19") {
		run("19 json defined type over another package's struct", func() {
			var v lib.Stamped
			check("19 unmarshal", json.Unmarshal([]byte(`{"By":"b","Title":"t"}`), (*stamped)(&v)))
			fmt.Println("19 json defined type over another package's struct decoded:", v.By, v.Title)
		})
	}
}
