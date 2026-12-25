// gen14 writes a Go program of random types and random values of them, run through reflect-driven libraries:
// encoding/json, encoding/xml, encoding/gob, text/template, fmt, reflect, sort, slices, maps.
// One function per unit, one output line per unit: "id label | result".
// usage: gen14 -seed N [-structs N] [-extra N] [skipfile...] > main.go
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

type ty struct {
	expr  string
	cmp   bool   // comparable at compile time
	attr  bool   // usable as an xml attribute
	kind  byte   // b basic, l leaf, s declared struct, p pointer, S slice, a array, m map, i interface, n anonymous struct, g generic
	arg   bool   // usable as a generic type argument and as a top-level type (no unnamed array)
	embed string // field name when embedded, "" if not embeddable
	first string // json name of the first exported field
	tmpl  string // template text
	call  string // a method to call from a template, "" if none
	val   func(d int) string
}

var r *rand.Rand

func pick(xs []string) string { return xs[r.IntN(len(xs))] }
func chance(p int) bool       { return r.IntN(100) < p }

var basicPools = [][]string{
	{"bool", "true", "false"},
	{"int", "-1", "0", "42", "1 << 40", "-9007199254740993"},
	{"int8", "-128", "127", "5"},
	{"int16", "-32768", "300"},
	{"int32", "2147483647", "-7"},
	{"int64", "math.MinInt64", "9007199254740993", "0"},
	{"uint", "0", "7", "1 << 63"},
	{"uint8", "0", "255", "65"},
	{"uint16", "65535", "1"},
	{"uint32", "4294967295", "9"},
	{"uint64", "math.MaxUint64", "3"},
	{"float32", "0.1", "-2.5", "16777216", "0"},
	{"float64", "1.5", "-0.25", "1e21", "1e-7", "3", "0", "math.Pi", "math.NaN()", "math.Inf(-1)", "2.5", "100"},
	{"string", `""`, `"plain"`, `"with \"quotes\""`, `"<tag>&amp"`, `"line\nbreak"`, `"héllo ☃"`, `"\xff\xfe"`, `"  spaced  "`, `"null"`, `"123"`},
	{"complex128", "complex(1, -2)"},
}

type leafDef struct {
	expr  string
	cmp   bool
	attr  bool
	embed string
	call  string
	pool  []string
}

var leafDefs = []leafDef{
	{"Level", true, true, "", "", []string{"Level(0)", "Level(3)", "Level(-2)"}},
	{"Name", true, true, "", "", []string{`Name("n1")`, `Name("")`, `Name("ünï")`}},
	{"Flag", true, true, "", "", []string{"Flag(true)", "Flag(false)"}},
	{"Ratio", true, true, "", "", []string{"Ratio(0.5)", "Ratio(-3)", "Ratio(0)"}},
	{"Small", true, true, "", "", []string{"Small(-7)", "Small(0)"}},
	{"Big", true, true, "", "", []string{"Big(math.MaxUint64)", "Big(1)"}},
	{"Blob", false, false, "", "", []string{`Blob("bytes")`, "Blob(nil)", "Blob{0, 255}"}},
	{"Tags", false, false, "", "", []string{`Tags{"x", "y"}`, "Tags(nil)", "Tags{}"}},
	{"Dict", false, false, "", "", []string{`Dict{"k": 1, "j": 2}`, "Dict(nil)", "Dict{}"}},
	{"StrV", true, true, "", "String", []string{"StrV(4)", "StrV(0)"}},
	{"StrP", true, false, "StrP", "", []string{"StrP{5}", "StrP{}"}},
	{"ErrV", true, false, "ErrV", "Error", []string{"ErrV{3}", "ErrV{}"}},
	{"ErrP", true, false, "ErrP", "", []string{`ErrP{"m"}`, "ErrP{}"}},
	{"TextV", true, true, "TextV", "", []string{"TextV{1, 2}", "TextV{}", "TextV{-5, 0}"}},
	{"TextP", true, false, "TextP", "", []string{`TextP{"s"}`, "TextP{}"}},
	{"JSONV", true, false, "JSONV", "", []string{"JSONV{7}", "JSONV{}"}},
	{"JSONP", true, false, "JSONP", "", []string{"JSONP{8}", "JSONP{}"}},
	{"JSONErr", true, false, "", "", []string{"JSONErr{1}", "JSONErr{0}", "JSONErr{2}", "JSONErr{3}", "JSONErr{-1}"}},
	{"GobV", true, false, "GobV", "", []string{"GobV{a: 1, b: 2}", "GobV{}"}},
	{"GobP", true, false, "GobP", "", []string{`GobP{s: "g"}`, "GobP{}"}},
	{"time.Time", true, true, "", "Year", []string{"time.Date(2024, 3, 5, 10, 30, 0, 0, time.UTC)", "time.Time{}", `time.Date(1999, 12, 31, 23, 59, 59, 123456789, time.FixedZone("X", 3600))`, "time.Unix(1700000000, 0).UTC()"}},
	{"time.Duration", true, true, "", "Seconds", []string{"time.Duration(1500 * time.Millisecond)", "time.Duration(0)", "time.Duration(-1)"}},
	{"[]byte", false, false, "", "", []string{`[]byte("raw\x00")`, "[]byte(nil)", "[]byte{}"}},
	{"json.RawMessage", false, false, "", "", []string{"json.RawMessage(`{\"raw\":[1,2]}`)", `json.RawMessage("null")`, "json.RawMessage(nil)", `json.RawMessage("17")`}},
	{"netip.Addr", true, true, "", "IsValid", []string{`netip.MustParseAddr("10.0.0.1")`, "netip.Addr{}", `netip.MustParseAddr("::1")`}},
}

var ifaceDefs = [][]string{
	{"any", "nil", "int(7)", `"s"`, "float64(1.5)", "true", `[]any{float64(1), "x", nil}`, `map[string]any{"k": float64(2)}`, "StrV(3)", "TextV{1, 2}", "ptr(StrP{9})"},
	{"fmt.Stringer", "nil", "StrV(4)", "&StrP{5}", "time.Duration(3)"},
	{"error", "nil", "ErrV{3}", `&ErrP{"m"}`, `errors.New("plain")`},
}

var mapKeys = [][]string{
	{"string", `"k1"`, `"k2"`, `""`, `"ключ"`},
	{"string", `"b"`, `"a"`, `"c"`},
	{"int", "1", "-2", "30"},
	{"Level", "Level(1)", "Level(2)", "Level(5)"},
	{"Name", `Name("a")`, `Name("b")`},
	{"StrV", "StrV(1)", "StrV(2)"},
	{"uint8", "1", "200"},
	{"bool", "true", "false"},
}

var jsonNames = []string{"a", "b", "id", "Name", "x-y", "ключ", "f0", "v"}

var (
	basics, leaves, ifaces, structs []*ty
	decls                            strings.Builder
)

func setup() {
	for _, p := range basicPools {
		name, pool := p[0], p[1:]
		basics = append(basics, &ty{expr: name, cmp: true, attr: name != "complex128", kind: 'b', arg: true,
			val: func(int) string { return name + "(" + pick(pool) + ")" }})
	}
	for _, l := range leafDefs {
		leaves = append(leaves, &ty{expr: l.expr, cmp: l.cmp, attr: l.attr, kind: 'l', arg: true, embed: l.embed, call: l.call,
			val: func(int) string { return pick(l.pool) }})
	}
	for _, p := range ifaceDefs {
		pool := p[1:]
		ifaces = append(ifaces, &ty{expr: p[0], cmp: true, kind: 'i', arg: true, val: func(int) string { return pick(pool) }})
	}
}

func elemType() *ty {
	x := r.IntN(100)
	switch {
	case x < 40:
		return basics[r.IntN(len(basics)-1)]
	case x < 75 || len(structs) == 0:
		return leaves[r.IntN(len(leaves))]
	}
	return structs[r.IntN(len(structs))]
}

func ptrTo(e *ty) *ty {
	return &ty{expr: "*" + e.expr, cmp: true, kind: 'p', arg: e.arg, val: func(d int) string {
		if d > 4 || chance(25) {
			return "(*" + e.expr + ")(nil)"
		}
		return "ptr(" + e.val(d+1) + ")"
	}}
}

func sliceOf(e *ty) *ty {
	return &ty{expr: "[]" + e.expr, kind: 'S', arg: true, val: func(d int) string {
		if d > 3 || chance(15) {
			return "[]" + e.expr + "(nil)"
		}
		var es []string
		for n := r.IntN(4); n > 0; n-- {
			es = append(es, e.val(d+1))
		}
		return "[]" + e.expr + "{" + strings.Join(es, ", ") + "}"
	}}
}

func arrayOf(e *ty, n int) *ty {
	expr := "[" + strconv.Itoa(n) + "]" + e.expr
	return &ty{expr: expr, cmp: e.cmp, kind: 'a', val: func(d int) string {
		var es []string
		for k := r.IntN(n + 1); k > 0; k-- {
			es = append(es, e.val(d+1))
		}
		return expr + "{" + strings.Join(es, ", ") + "}"
	}}
}

func mapOf(e *ty) *ty {
	k := mapKeys[r.IntN(len(mapKeys))]
	if k[0] == "bool" && chance(70) {
		k = mapKeys[0]
	}
	expr := "map[" + k[0] + "]" + e.expr
	return &ty{expr: expr, kind: 'm', arg: true, val: func(d int) string {
		if d > 3 || chance(15) {
			return expr + "(nil)"
		}
		keys := append([]string(nil), k[1:]...)
		r.Shuffle(len(keys), func(i, j int) { keys[i], keys[j] = keys[j], keys[i] })
		var es []string
		for _, key := range keys[:r.IntN(min(3, len(keys))+1)] {
			es = append(es, key+": "+e.val(d+1))
		}
		return expr + "{" + strings.Join(es, ", ") + "}"
	}}
}

func anonStruct() *ty {
	if chance(50) {
		expr := "struct {\n\tA int\n\tB string `json:\"b,omitempty\"`\n}"
		return &ty{expr: expr, cmp: true, kind: 'n', arg: true, val: func(int) string {
			return expr + "{" + pick([]string{"", "A: 1", `A: -4, B: "x"`}) + "}"
		}}
	}
	expr := "struct {\n\tOn bool `xml:\"on,attr\"`\n\tXs []int\n}"
	return &ty{expr: expr, kind: 'n', arg: true, val: func(int) string {
		return expr + "{" + pick([]string{"", "On: true", "Xs: []int{1, 2}"}) + "}"
	}}
}

func argType() *ty {
	switch x := r.IntN(100); {
	case x < 30:
		return basics[r.IntN(len(basics)-1)]
	case x < 60 || len(structs) == 0:
		return leaves[r.IntN(len(leaves))]
	case x < 85:
		return structs[r.IntN(len(structs))]
	}
	return sliceOf(basics[r.IntN(len(basics)-1)])
}

func genericOf() *ty {
	x := argType()
	if chance(65) {
		expr := "G1[" + x.expr + "]"
		return &ty{expr: expr, kind: 'g', arg: true, call: "Count", val: func(d int) string {
			var es []string
			if chance(80) {
				es = append(es, "V: "+x.val(d+1))
			}
			if chance(50) {
				es = append(es, "Vs: []"+x.expr+"{"+x.val(d+1)+"}")
			}
			if chance(40) {
				es = append(es, "M: map[string]"+x.expr+"{\"k\": "+x.val(d+1)+"}")
			}
			if chance(40) {
				es = append(es, "P: ptr("+x.val(d+1)+")")
			}
			return expr + "{" + strings.Join(es, ", ") + "}"
		}}
	}
	k := mapKeys[r.IntN(5)]
	expr := "G2[" + k[0] + ", " + x.expr + "]"
	return &ty{expr: expr, kind: 'g', arg: true, val: func(d int) string {
		var es []string
		if chance(80) {
			es = append(es, "Key: "+k[1])
		}
		if chance(80) {
			es = append(es, "Val: "+x.val(d+1))
		}
		if chance(50) {
			es = append(es, "ByKey: map["+k[0]+"]"+x.expr+"{"+k[2]+": "+x.val(d+1)+"}")
		}
		return expr + "{" + strings.Join(es, ", ") + "}"
	}}
}

func pickType(d int) *ty {
	x := r.IntN(100)
	switch {
	case x < 26:
		return basics[r.IntN(len(basics))]
	case x < 48:
		return leaves[r.IntN(len(leaves))]
	case x < 58 && len(structs) > 0:
		return structs[r.IntN(len(structs))]
	case x < 66:
		return ptrTo(elemType())
	case x < 77 && d < 2:
		return sliceOf(pickType(d + 1))
	case x < 82:
		return arrayOf(elemType(), 1+r.IntN(3))
	case x < 90 && d < 2:
		return mapOf(pickType(d + 1))
	case x < 94:
		return ifaces[r.IntN(len(ifaces))]
	case x < 96:
		return anonStruct()
	case x < 100:
		return genericOf()
	}
	return leaves[r.IntN(len(leaves))]
}

func randTag(t *ty) string {
	var parts []string
	name := pick(jsonNames)
	switch x := r.IntN(100); {
	case x < 45:
	case x < 60:
		parts = append(parts, `json:"`+name+`"`)
	case x < 72:
		parts = append(parts, `json:"`+name+`,omitempty"`)
	case x < 80:
		parts = append(parts, `json:",omitempty"`)
	case x < 85:
		parts = append(parts, `json:"-"`)
	case x < 90:
		parts = append(parts, `json:",omitzero"`)
	case x < 95:
		parts = append(parts, `json:",string"`)
	default:
		parts = append(parts, `json:"-,"`)
	}
	switch x := r.IntN(100); {
	case x < 58:
	case x < 70:
		parts = append(parts, `xml:"`+pick([]string{"a", "b", "item", "Name"})+`"`)
	case x < 82:
		if t.attr {
			parts = append(parts, `xml:"`+pick([]string{"a", "b", "at"})+`,attr"`)
		}
	case x < 88:
		parts = append(parts, `xml:"w>item"`)
	case x < 93:
		parts = append(parts, `xml:",omitempty"`)
	case x < 96:
		parts = append(parts, `xml:"-"`)
	}
	if len(parts) == 0 {
		return ""
	}
	return " `" + strings.Join(parts, " ") + "`"
}

func jsonName(field, tag string) string {
	i := strings.Index(tag, `json:"`)
	if i < 0 {
		return field
	}
	n := tag[i+6:]
	n = n[:strings.IndexAny(n, `,"`)]
	if n == "" || n == "-" {
		return field
	}
	return n
}

type fld struct {
	name string
	t    *ty
}

func newStruct(i int) *ty {
	name := "S" + strconv.Itoa(i)
	st := &ty{expr: name, cmp: true, kind: 's', arg: true, embed: name, first: "F0"}
	var fs []fld
	var tm strings.Builder
	tm.WriteString(`{{printf "%T" .}}`)
	used := map[string]bool{}
	fmt.Fprintf(&decls, "\ntype %s struct {\n", name)
	gotFirst := false
	for j, nf := 0, 2+r.IntN(5); j < nf; j++ {
		if chance(11) {
			var e *ty
			if len(structs) > 0 && chance(85) {
				e = structs[r.IntN(len(structs))]
			} else {
				e = leaves[r.IntN(len(leaves))]
			}
			if e.embed != "" && !used[e.embed] {
				used[e.embed] = true
				t := e
				if chance(35) {
					t = ptrTo(e)
				}
				fmt.Fprintf(&decls, "\t%s\n", t.expr)
				fs = append(fs, fld{e.embed, t})
				st.cmp = st.cmp && t.cmp
				continue
			}
		}
		t := pickType(0)
		fname := "F" + strconv.Itoa(j)
		if chance(12) {
			fname = "f" + strconv.Itoa(j)
		}
		tag := randTag(t)
		fmt.Fprintf(&decls, "\t%s %s%s\n", fname, strings.ReplaceAll(t.expr, "\n", "\n\t"), tag)
		fs = append(fs, fld{fname, t})
		st.cmp = st.cmp && t.cmp
		if fname[0] != 'F' {
			continue
		}
		if !gotFirst && !strings.Contains(tag, `json:"-"`) {
			gotFirst, st.first = true, jsonName(fname, tag)
		}
		switch t.kind {
		case 'S', 'a', 'm':
			fmt.Fprintf(&tm, "[%s#{{len .%s}}{{range $k, $e := .%s}}<{{$k}}={{dump $e}}>{{end}}]", fname, fname, fname)
		case 'p':
			fmt.Fprintf(&tm, "[%s{{with .%s}}={{dump .}}{{else}}nil{{end}}]", fname, fname)
		case 'b':
			fmt.Fprintf(&tm, "[%s={{.%s}}{{if .%s}}+{{end}}{{printf \"%%5v\" .%s}}]", fname, fname, fname, fname)
		default:
			fmt.Fprintf(&tm, "[%s={{dump .%s}}]", fname, fname)
			if t.call != "" {
				fmt.Fprintf(&tm, "{{.%s.%s}}", fname, t.call)
			}
		}
	}
	self := chance(7)
	if self {
		fmt.Fprintf(&decls, "\tNext *%s `json:\"next,omitempty\"`\n", name)
		tm.WriteString("[Next{{with .Next}}={{dump .}}{{end}}]")
	}
	decls.WriteString("}\n")
	if chance(12) {
		fmt.Fprintf(&decls, "\nfunc (s %s) String() string { return %q }\n", name, "<"+name+">")
	} else if chance(8) {
		fmt.Fprintf(&decls, "\nfunc (s *%s) MarshalJSON() ([]byte, error) { return []byte(`{\"%s\":true}`), nil }\n", name, name)
	}
	st.tmpl = tm.String()
	st.val = func(d int) string {
		var es []string
		for _, f := range fs {
			if d > 5 || chance(15) {
				continue
			}
			es = append(es, f.name+": "+f.t.val(d+1))
		}
		if self && d < 2 && chance(40) {
			es = append(es, "Next: &"+st.val(d+2))
		}
		return name + "{" + strings.Join(es, ", ") + "}"
	}
	return st
}

type unit struct{ name, need, body string }

var units = []unit{
	{"json", "", `v := $V1
	b, err := json.Marshal(v)
	pb, perr := json.Marshal(&v)
	return fmt.Sprint(string(b), err, string(pb), perr)`},
	{"json indent", "", `b, err := json.MarshalIndent($V2, ">", "\t")
	var cb, hb bytes.Buffer
	cerr := json.Compact(&cb, b)
	json.HTMLEscape(&hb, b)
	return fmt.Sprintf("%q %v %v %v %d %v", b, err, cb.Len(), cerr, hb.Len(), json.Valid(b))`},
	{"json fresh", "", `v := $V1
	b, _ := json.Marshal(&v)
	var x $T
	err := json.Unmarshal(b, &x)
	b2, err2 := json.Marshal(&x)
	return fmt.Sprint(dump(x), err, string(b2) == string(b), err2, reflect.DeepEqual(v, x))`},
	{"json filled", "", `src := $V1
	b, _ := json.Marshal(&src)
	x := $V2
	err := json.Unmarshal(b, &x)
	y := $V3
	err2 := json.Unmarshal([]byte("null"), &y)
	return fmt.Sprint(dump(x), err, dump(y), err2)`},
	{"json decoder", "", `b, _ := json.Marshal($V1)
	doc := string(b)
	if doc == "{}" {
		doc = "{\"zzExtra\":1}"
	} else if strings.HasPrefix(doc, "{") {
		doc = "{\"zzExtra\":[1,{\"a\":null}]," + doc[1:]
	}
	var x $T
	d := json.NewDecoder(strings.NewReader(doc))
	d.DisallowUnknownFields()
	err := d.Decode(&x)
	var y $T
	err2 := json.NewDecoder(strings.NewReader(doc + " 17")).Decode(&y)
	var o $O
	d3 := json.NewDecoder(bytes.NewReader(b))
	d3.DisallowUnknownFields()
	err3 := d3.Decode(&o)
	var a any
	d4 := json.NewDecoder(bytes.NewReader(b))
	d4.UseNumber()
	err4 := d4.Decode(&a)
	return fmt.Sprint(err, "|", dump(y), err2, "|", err3, "|", dump(a), err4, d4.More(), d4.InputOffset())`},
	{"json errors", "", `out := ""
	for _, doc := range []string{"{\"", "[1,2]", "\"str\"", "123", "null", "tru", "{\"$F\":{\"x\":1}}", "{\"$F\":\"s\"}", "{\"$F\":123456789012345678901234567890}", "{\"$F\":[true]}", "{\"$F\":null}", "{\"$F\":-1.5}", "[{\"$F\":1}]", "{\"$F\":1}x"} {
		var x $T
		err := json.Unmarshal([]byte(doc), &x)
		out += fmt.Sprintf("%T:%v;", err, err)
	}
	return out`},
	{"xml", "", `v := $V1
	b, err := xml.Marshal(v)
	ib, ierr := xml.MarshalIndent(&v, " ", "  ")
	var x $T
	uerr := xml.Unmarshal(b, &x)
	return fmt.Sprintf("%s %v %q %v | %s %v", b, err, ib, ierr, dump(x), uerr)`},
	{"xml filled and errors", "", `b, _ := xml.Marshal($V1)
	x := $V2
	err := xml.Unmarshal(b, &x)
	out := fmt.Sprint(dump(x), err)
	for _, doc := range []string{"", "<a>", "<a></b>", "<a><$F>zz</$F></a>", "<a $F=\"q\"><$F>1</$F><$F>2</$F></a>", "<a>&bogus;</a>"} {
		var y $T
		err := xml.Unmarshal([]byte(doc), &y)
		out += fmt.Sprintf(" %T:%v:%s;", err, err, dump(y))
	}
	return out`},
	{"gob", "", `v := $V1
	var buf bytes.Buffer
	err := gob.NewEncoder(&buf).Encode(&v)
	n := buf.Len()
	var x $T
	derr := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprint(err, n, derr, dump(x), reflect.DeepEqual(v, x))`},
	{"gob stream", "", `var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	e1 := enc.Encode($V1)
	e2 := enc.Encode($V2)
	e3 := enc.Encode([]$T{$V3})
	dec := gob.NewDecoder(&buf)
	var a $T
	d1 := dec.Decode(&a)
	b := $V3
	d2 := dec.Decode(&b)
	var c []$T
	d3 := dec.Decode(&c)
	var z $T
	d4 := dec.Decode(&z)
	return fmt.Sprint(e1, e2, e3, d1, d2, d3, d4, dump(a), dump(b), dump(c))`},
	{"template", "", `t, err := template.New("t").Funcs(template.FuncMap{"dump": dump}).Parse($TM)
	if err != nil {
		return err.Error()
	}
	v := $V1
	var sb, pb strings.Builder
	err = t.Execute(&sb, v)
	perr := t.Execute(&pb, &v)
	return fmt.Sprintf("%q %v %v %v", sb.String(), err, pb.String() == sb.String(), perr)`},
	{"template errors", "", `out := ""
	for _, text := range []string{"{{.NoSuchField}}", "{{.f1}}", "{{index . 0}}", "{{.F0.NoMethod 1}}", "{{len .}}", "{{range .}}x{{break}}{{end}}", "{{template \"missing\"}}", "{{.F0 | printf \"%d\"}}", "{{call .F0}}", "{{if", "{{slice . 1 2}}", "{{eq . 1}}", "{{print .}}{{break}}"} {
		t, err := template.New("e").Parse(text)
		if err != nil {
			out += "parse:" + err.Error() + ";"
			continue
		}
		var sb strings.Builder
		err = t.Execute(&sb, $V2)
		out += fmt.Sprintf("%v;", err)
	}
	return out`},
	{"fmt v", "", `return fmt.Sprintf("%v", $V1)`},
	{"fmt plus v", "", `return fmt.Sprintf("%+v", $V1)`},
	{"fmt sharp v", "", `return fmt.Sprintf("%#v", $V1)`},
	{"fmt sharp v others", "", `return fmt.Sprintf("%#v|%#v|%#v", []$T{$V2}, map[string]$T{"k": $V3}, struct{ P *$T }{})`},
	{"fmt types", "", `v := $V1
	return fmt.Sprintf("%T|%T|%T|%T|%T", v, &v, []$T{v}, map[string]$T{}, func($T) *$T { return nil })`},
	{"fmt verbs", "", `v := $V2
	return fmt.Sprintf("%q|%x|%s|%d|%t|%e", v, v, v, v, v, v)`},
	{"fmt widths", "", `v := $V3
	return fmt.Sprintf("%30v|%-30v|%6.2v|%+d|%08v|% x|%#x|%U", v, v, v, v, v, v, v, v)`},
	{"deep equal", "", `a, b := $V1, $V1
	c := a
	return fmt.Sprint(reflect.DeepEqual(a, b), reflect.DeepEqual(a, c), reflect.DeepEqual(a, $V2), reflect.DeepEqual(&a, &b), reflect.DeepEqual([]$T{a}, []$T{b}), reflect.DeepEqual(map[string]$T{"k": a}, map[string]$T{"k": b}), reflect.DeepEqual(any(a), any(&a)), dump(a) == dump(b))`},
	{"reflect type", "", `t := reflect.TypeFor[$T]()
	pt := reflect.PointerTo(t)
	out := fmt.Sprint(t.String(), t.Kind(), t.Name(), t.PkgPath(), t.NumMethod(), pt.NumMethod(), t.Comparable(), pt.Elem() == t, reflect.TypeOf($V1) == t)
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
	return out`},
	{"reflect value", "", `v := $V1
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
	return out + " " + dump(n.Interface()) + " " + dump(v) + fmt.Sprint(rv.IsZero(), reflect.DeepEqual(n.Interface(), v))`},
	{"sort", "", `xs := []$T{$V1, $V2, $V3, $V1}
	key := func(v $T) string { return dump(v) }
	sort.Slice(xs, func(i, j int) bool { return key(xs[i]) < key(xs[j]) })
	ys := []$T{$V3, $V1, $V2, $V1}
	slices.SortFunc(ys, func(a, b $T) int { return cmp.Compare(key(a), key(b)) })
	zs := slices.Clone(ys)
	sort.SliceStable(zs, func(i, j int) bool { return len(key(zs[i])) > len(key(zs[j])) })
	i, found := slices.BinarySearchFunc(ys, $V2, func(a, b $T) int { return cmp.Compare(key(a), key(b)) })
	return fmt.Sprint(dump(xs), dump(xs) == dump(ys), dump(zs[0]), i, found, slices.IsSortedFunc(xs, func(a, b $T) int { return cmp.Compare(key(a), key(b)) }))`},
	{"maps", "", `m := map[string]$T{"b": $V1, "a": $V2, "c": $V3}
	ml := map[Level]$T{2: $V1, 1: $V2}
	mp := map[int]*$T{3: ptr($V3), -1: nil}
	jb, err := json.Marshal(m)
	jl, err2 := json.Marshal(ml)
	jp, err3 := json.Marshal(mp)
	var back map[Level]$T
	err4 := json.Unmarshal(jl, &back)
	return fmt.Sprint(slices.Sorted(maps.Keys(m)), slices.Sorted(maps.Keys(ml)), slices.Sorted(maps.Keys(mp)), string(jb), err, string(jl), err2, string(jp), err3, dump(back), err4, len(slices.Collect(maps.Values(m))), dump(m))`},
	{"map key", "C", `m := map[$T]int{}
	m[$V1]++
	m[$V2] += 10
	m[$V1]++
	a, b := $V1, $V1
	return fmt.Sprint(len(m), m[a], a == b, a == $V2, any(a) == any(b), dump(m))`},
	{"generic wrap", "", `g := G1[$T]{V: $V1, Vs: []$T{$V2, $V3}, M: map[string]$T{"k": $V2}, P: ptr($V3)}
	b, err := json.Marshal(g)
	var back G1[$T]
	uerr := json.Unmarshal(b, &back)
	var buf bytes.Buffer
	gerr := gob.NewEncoder(&buf).Encode(g)
	var gback G1[$T]
	derr := gob.NewDecoder(&buf).Decode(&gback)
	xb, xerr := xml.Marshal(g)
	return fmt.Sprintf("%s %v %v %v %v %v %s %v %T %d %s", b, err, uerr, gerr, derr, dump(back) == dump(gback), xb, xerr, g, g.Count(), dump(gback))`},
}

func main() {
	seed := flag.Uint64("seed", 1, "seed")
	nstructs := flag.Int("structs", 22, "declared struct types")
	nextra := flag.Int("extra", 8, "other top-level types")
	flag.Parse()
	skip := map[int]bool{}
	for _, a := range flag.Args() {
		if f, err := os.Open(a); err == nil {
			sc := bufio.NewScanner(f)
			for sc.Scan() {
				var n int
				if _, err := fmt.Sscan(sc.Text(), &n); err == nil {
					skip[n] = true
				}
			}
			f.Close()
		}
	}
	r = rand.New(rand.NewPCG(*seed, 14))
	setup()
	pre, err := os.ReadFile("pre.go.txt")
	if err != nil {
		panic(err)
	}
	var tops []*ty
	for i := 0; i < *nstructs; i++ {
		st := newStruct(i)
		structs = append(structs, st)
		tops = append(tops, st)
	}
	for len(tops) < *nstructs+*nextra {
		t := pickType(0)
		if !t.arg || t.kind == 'i' || t.kind == 'b' || t.kind == 's' {
			continue
		}
		t.first, t.tmpl = "F0", `{{dump .}}|{{printf "%T" .}}|{{if .}}T{{else}}F{{end}}`
		tops = append(tops, t)
	}
	var out, calls strings.Builder
	out.Write(pre)
	out.WriteString(decls.String())
	for i, t := range tops {
		for k := 1; k <= 3; k++ {
			fmt.Fprintf(&out, "\nfunc v%d_%d() %s {\n\treturn %s\n}\n", i, k, t.expr, t.val(0))
		}
	}
	id := 0
	for i, t := range tops {
		other := structs[r.IntN(len(structs))]
		rep := strings.NewReplacer("$V1", fmt.Sprintf("v%d_1()", i), "$V2", fmt.Sprintf("v%d_2()", i), "$V3", fmt.Sprintf("v%d_3()", i),
			"$TM", strconv.Quote(t.tmpl), "$T", t.expr, "$O", other.expr, "$F", t.first)
		label := strings.Join(strings.Fields(t.expr), " ")
		if len(label) > 40 {
			label = label[:40]
		}
		for _, u := range units {
			id++
			if skip[id] || (u.need == "C" && !t.cmp) {
				continue
			}
			fmt.Fprintf(&out, "\nfunc u%05d() string {\n\t%s\n}\n", id, rep.Replace(u.body))
			fmt.Fprintf(&calls, "\tshow(%d, %q, u%05d)\n", id, u.name+" "+label, id)
		}
	}
	out.WriteString("\nfunc main() {\n" + calls.String() + "}\n")
	fmt.Print(out.String())
}
