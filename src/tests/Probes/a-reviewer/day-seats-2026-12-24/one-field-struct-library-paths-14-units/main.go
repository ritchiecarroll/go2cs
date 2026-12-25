// A struct with one field against its field's value, where libraries use reflect: json, gob, text/template, errors.As,
// fmt's scanning and printing, sync/atomic's Value, sort.Slice, typed calls.
package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"sync/atomic"
	"text/template"
	"time"
)

type count int
type counts []int
type bytesT []byte
type dict map[string]int
type str string
type oneInt struct{ N int }
type overOneInt oneInt
type oneEmbedded struct{ oneInt }
type OneEmb struct{ Inner }
type Inner struct{ N int }
type oneCount struct{ C count }
type oneCounts struct{ C counts }
type oneAny struct{ I any }
type oneRaw struct{ R json.RawMessage }
type onePtr struct{ P *oneInt }
type oneDur struct{ D time.Duration }
type oneOf[T any] struct{ V T }
type G[T any] []T
type embStr struct{ count }
type oneStr struct{ S count }

func (c count) String() string { return "count!" }

type valErr struct{ code int }

func (e valErr) Error() string { return "valErr " + strconv.Itoa(e.code) }

type ptrErr struct{ code int }

func (e *ptrErr) Error() string { return "ptrErr " + strconv.Itoa(e.code) }

type wrapErr struct{ err error }

func (e wrapErr) Error() string { return "wrap(" + e.err.Error() + ")" }
func (e wrapErr) Unwrap() error { return e.err }

type custom struct{ n int }

func (c custom) MarshalJSON() ([]byte, error) { return []byte(strconv.Itoa(c.n * 2)), nil }
func (c *custom) UnmarshalJSON(b []byte) error {
	v, err := strconv.Atoi(string(b))
	c.n = v / 2
	return err
}

type all struct {
	A oneInt
	B overOneInt
	C OneEmb
	D oneCount
	E oneCounts
	F oneAny
	G oneRaw
	H onePtr
	I oneDur
	J oneOf[int]
	K oneOf[[]int]
	L G[int]
	M counts
	N count
	O dict
	P custom
	Q []oneInt
	R map[string]oneInt
	S *oneInt
	T [2]oneInt
	U bytesT
	V str
	W oneOf[oneInt]
}

func mk() all {
	return all{A: oneInt{1}, B: overOneInt{2}, C: OneEmb{Inner{3}}, D: oneCount{4}, E: oneCounts{counts{5, 6}}, F: oneAny{"x"},
		G: oneRaw{json.RawMessage(`{"z":1}`)}, H: onePtr{&oneInt{7}}, I: oneDur{time.Second}, J: oneOf[int]{8}, K: oneOf[[]int]{[]int{9}},
		L: G[int]{10}, M: counts{11}, N: 12, O: dict{"a": 13}, P: custom{14}, Q: []oneInt{{15}}, R: map[string]oneInt{"k": {16}},
		S: &oneInt{17}, T: [2]oneInt{{18}, {19}}, U: bytesT("uv"), V: "w", W: oneOf[oneInt]{oneInt{20}}}
}

func show(label string, f func() string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("%s: PANIC %v\n", label, r)
		}
	}()
	fmt.Printf("%s: %s\n", label, f())
}

func try(f func() string) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = "PANIC " + fmt.Sprint(r)
		}
	}()
	return f()
}

func js(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return "ERR " + err.Error()
	}
	return string(b)
}

func into[T any](text string) string {
	var x T
	err := json.Unmarshal([]byte(text), &x)
	return fmt.Sprintf("%T %s %v", x, js(x), err)
}

func gobInto[T any](v any) string {
	var buf bytes.Buffer
	if err := gob.NewEncoder(&buf).Encode(v); err != nil {
		return "ENC " + err.Error()
	}
	var x T
	err := gob.NewDecoder(&buf).Decode(&x)
	return fmt.Sprintf("%T %s %v", x, js(x), err)
}

type data struct {
	I  int
	C  count
	O  oneInt
	OV overOneInt
	OC oneCount
	S  []int
	CS counts
	P  *oneInt
	E  OneEmb
	R  map[string]oneInt
	A  any
}

func (d data) M(c count) string    { return "M" + strconv.Itoa(int(c)) }
func (d data) M2(o oneInt) string  { return "M2:" + strconv.Itoa(o.N) }
func (d data) M3(o oneCount) count { return o.C + 1 }

func tmpl(text string) string {
	funcs := template.FuncMap{
		"f1": func(c count) string { return "f1:" + strconv.Itoa(int(c)) },
		"f2": func(o oneInt) string { return "f2:" + strconv.Itoa(o.N) },
		"f3": func(c counts) int { return len(c) },
		"f4": func(o oneCount) string { return "f4:" + strconv.Itoa(int(o.C)) },
		"f5": func(a any) string { return fmt.Sprintf("f5:%T", a) },
		"f6": func(s fmt.Stringer) string { return "f6:" + s.String() },
		"f7": func(p *oneInt) string { return "f7:" + strconv.Itoa(p.N) },
		"f8": func(o overOneInt) string { return "f8:" + strconv.Itoa(o.N) },
		"f9": func(o oneOf[int]) string { return "f9:" + strconv.Itoa(o.V) },
		"mk": func(n int) oneInt { return oneInt{n} },
	}
	t, err := template.New("t").Funcs(funcs).Parse(text)
	if err != nil {
		return "PARSE " + err.Error()
	}
	var buf bytes.Buffer
	d := data{I: 7, C: 3, O: oneInt{5}, OV: overOneInt{6}, OC: oneCount{4}, S: []int{1, 2}, CS: counts{1, 2, 3}, P: &oneInt{9}, E: OneEmb{Inner{8}}, R: map[string]oneInt{"a": {2}}, A: oneInt{11}}
	if err := t.Execute(&buf, &d); err != nil {
		return buf.String() + " ERR " + err.Error()
	}
	return buf.String()
}

func main() {
	show("01 json out", func() string { return js(mk()) })
	show("02 json both ways", func() string {
		var back all
		err := json.Unmarshal([]byte(js(mk())), &back)
		return fmt.Sprint(err, " ", js(back) == js(mk()), " ", back.A, back.B, back.C, back.D, back.E, back.F, back.H.P.N, back.I, back.J, back.K, back.L, back.M, back.N, back.O, back.P, back.Q, back.R, *back.S, back.T, back.V, back.W)
	})
	show("03 json in, a wrong shape for each", func() string {
		return into[oneInt]("7") + " | " + into[count](`{"N":7}`) + " | " + into[oneCount]("7") + " | " + into[oneCounts]("[1]") + " | " + into[oneAny]("7") +
			" | " + into[oneOf[int]](`"s"`) + " | " + into[*oneInt]("7") + " | " + into[OneEmb]("7") + " | " + into[overOneInt]("7") + " | " + into[[]oneInt]("[7]") +
			" | " + into[map[string]oneInt](`{"a":7}`) + " | " + into[oneOf[oneInt]](`{"V":7}`) + " | " + into[onePtr](`{"P":7}`) + " | " + into[custom]("14") + " | " + into[oneDur]("5")
	})
	show("04 json in, the right shape for each", func() string {
		return into[oneInt](`{"N":7}`) + " | " + into[count]("7") + " | " + into[oneCount](`{"C":7}`) + " | " + into[oneCounts](`{"C":[1]}`) + " | " + into[oneAny](`{"I":7}`) +
			" | " + into[oneOf[int]](`{"V":3}`) + " | " + into[*oneInt](`{"N":7}`) + " | " + into[OneEmb](`{"N":7}`) + " | " + into[overOneInt](`{"N":7}`) +
			" | " + into[oneOf[oneInt]](`{"V":{"N":7}}`) + " | " + into[onePtr](`{"P":{"N":7}}`) + " | " + into[oneDur](`{"D":5}`) + " | " + into[any](`{"N":7}`) + " | " + into[embStr](`{}`)
	})
	show("05 gob both ways", func() string {
		type gall struct {
			A oneInt
			B overOneInt
			C OneEmb
			D oneCount
			E oneCounts
			H onePtr
			I oneDur
			J oneOf[int]
			L G[int]
			M counts
			O dict
			Q []oneInt
			R map[string]oneInt
			T [2]oneInt
			U bytesT
			V str
		}
		v := gall{A: oneInt{1}, B: overOneInt{2}, C: OneEmb{Inner{3}}, D: oneCount{4}, E: oneCounts{counts{5}}, H: onePtr{&oneInt{7}}, I: oneDur{9}, J: oneOf[int]{8},
			L: G[int]{10}, M: counts{11}, O: dict{"a": 13}, Q: []oneInt{{15}}, R: map[string]oneInt{"k": {16}}, T: [2]oneInt{{18}, {19}}, U: bytesT("uv"), V: "w"}
		return gobInto[gall](v)
	})
	show("06 gob, one shape written and another read", func() string {
		return gobInto[oneInt](7) + " | " + gobInto[int](oneInt{7}) + " | " + gobInto[overOneInt](oneInt{7}) + " | " + gobInto[oneCount](count(7)) + " | " + gobInto[count](oneCount{7}) +
			" | " + gobInto[oneCounts](counts{1}) + " | " + gobInto[counts](oneCounts{counts{1}}) + " | " + gobInto[oneOf[int]](7) + " | " + gobInto[oneOf[int]](oneInt{7}) +
			" | " + gobInto[struct{ N int }](oneInt{7}) + " | " + gobInto[OneEmb](Inner{7}) + " | " + gobInto[count](7) + " | " + gobInto[counts]([]int{7})
	})
	show("07 text/template, arguments of calls", func() string {
		out := ""
		for _, text := range []string{"{{f1 .I}}", "{{f1 7}}", "{{f1 .C}}", "{{f2 .I}}", "{{f2 7}}", "{{f2 .O}}", "{{f2 .OV}}", "{{f8 .O}}", "{{f8 .OV}}", "{{f3 .S}}", "{{f3 .CS}}",
			"{{f4 .C}}", "{{f4 .I}}", "{{f4 .OC}}", "{{f4 4}}", "{{f5 .O}}", "{{f5 .OC}}", "{{f6 .C}}", "{{f6 .OC}}", "{{f7 .P}}", "{{f7 .O}}", "{{f2 .P}}", "{{f9 .I}}", "{{f9 8}}",
			"{{f2 .A}}", "{{f4 .A}}", "{{f1 .A}}", "{{f2 (mk 3)}}", "{{f4 (mk 3)}}", "{{f1 (mk 3)}}", "{{.M 7}}", "{{.M .I}}", "{{.M .C}}", "{{.M .OC}}", "{{.M2 .O}}", "{{.M2 .I}}", "{{.M2 5}}",
			"{{.M3 .OC}}", "{{.M3 .C}}", "{{.M3 4}}"} {
			out += text + "=" + try(func() string { return tmpl(text) }) + " | "
		}
		return out
	})
	show("08 text/template, fields and builtins", func() string {
		out := ""
		for _, text := range []string{"{{.O.N}}", "{{.OC.C}}", "{{.E.N}}", "{{.E.Inner.N}}", "{{index .R \"a\"}}", "{{(index .R \"a\").N}}", "{{len .CS}}", "{{eq .C 3}}", "{{eq .O.N 5}}",
			"{{eq .O .O}}", "{{eq .O 5}}", "{{eq .OC .C}}", "{{printf \"%v %T\" .O .OC}}", "{{.P.N}}", "{{with .O}}{{.N}}{{end}}", "{{range .CS}}{{.}}{{end}}", "{{.A.N}}", "{{lt .C 4}}", "{{.OC}}", "{{.C}}"} {
			out += text + "=" + try(func() string { return tmpl(text) }) + " | "
		}
		return out
	})
	show("09 errors.As and errors.Is", func() string {
		err := fmt.Errorf("w: %w", valErr{3})
		var ve valErr
		a1 := errors.As(err, &ve)
		var pe *ptrErr
		a2 := errors.As(err, &pe)
		a3 := errors.As(fmt.Errorf("x: %w", &ptrErr{4}), &pe)
		var we wrapErr
		deep := fmt.Errorf("y: %w", wrapErr{valErr{5}})
		a4 := errors.As(deep, &we)
		var ve2 valErr
		a5 := errors.As(deep, &ve2)
		var coder interface{ Error() string }
		a6 := errors.As(deep, &coder)
		p1 := try(func() string { var o oneInt; return fmt.Sprint(errors.As(err, &o)) })
		p2 := try(func() string { var n int; return fmt.Sprint(errors.As(err, &n)) })
		return fmt.Sprint(a1, ve, " ", a2, pe == nil, " ", a3, pe.code, " ", a4, we, " ", a5, ve2, " ", a6, coder, " ", errors.Is(err, valErr{3}), errors.Is(err, valErr{4}), errors.Is(deep, valErr{5}), errors.Is(deep, wrapErr{valErr{5}}), " ", p1, " | ", p2)
	})
	show("10 fmt scanning and printing", func() string {
		var c count
		var s str
		var f float64
		var o oneInt
		n1, e1 := fmt.Sscan("5 x 2.5", &c, &s, &f)
		n2, e2 := fmt.Sscan("5", &o)
		var oc oneCount
		n3, e3 := fmt.Sscan("5", &oc.C)
		return fmt.Sprint(n1, e1, int(c), s, f, " ", n2, e2, " ", n3, e3, int(oc.C)) + fmt.Sprintf(" | %v %+v %#v %T | %v %+v %#v | %v %+v | %v %d %s | %v %#v | %v %d",
			oneInt{1}, oneInt{1}, oneInt{1}, oneInt{1}, oneCount{2}, oneCount{2}, oneCount{2}, embStr{3}, embStr{3}, oneStr{4}, oneStr{4}, oneStr{4}, oneOf[int]{5}, oneOf[oneInt]{oneInt{6}}, overOneInt{7}, overOneInt{7})
	})
	show("11 atomic.Value", func() string {
		var v atomic.Value
		v.Store(oneInt{1})
		a := v.Load().(oneInt)
		p1 := try(func() string { v.Store(1); return "stored an int" })
		p2 := try(func() string { v.Store(struct{ N int }{1}); return "stored an unnamed struct" })
		p3 := try(func() string { v.Store(overOneInt{1}); return "stored the type over it" })
		sw := v.CompareAndSwap(oneInt{1}, oneInt{2})
		p4 := try(func() string { return fmt.Sprint(v.CompareAndSwap(1, oneInt{3})) })
		old := v.Swap(oneInt{4})
		var w atomic.Value
		w.Store(count(1))
		p5 := try(func() string { w.Store(oneCount{1}); return "stored a struct over a count" })
		p6 := try(func() string { w.Store(1); return "stored an int" })
		return fmt.Sprint(a, " ", p1, " | ", p2, " | ", p3, " | ", sw, " ", p4, " | ", old, v.Load(), " | ", p5, " | ", p6, " | ", w.Load())
	})
	show("12 keys of map[any], ==, a type switch, DeepEqual", func() string {
		m := map[any]string{oneInt{1}: "struct", 1: "int", count(1): "count", overOneInt{1}: "over", oneCount{1}: "oc", oneOf[int]{1}: "of", struct{ N int }{1}: "anon", oneOf[count]{1}: "ofc"}
		which := func(x any) string {
			switch x.(type) {
			case int:
				return "int"
			case count:
				return "count"
			case oneInt:
				return "oneInt"
			case overOneInt:
				return "overOneInt"
			case struct{ N int }:
				return "anon"
			case oneCount:
				return "oneCount"
			case oneOf[int]:
				return "oneOf[int]"
			}
			return "other"
		}
		_, ok1 := any(oneInt{1}).(interface{ String() string })
		_, ok2 := any(oneStr{1}).(fmt.Stringer)
		_, ok3 := any(embStr{1}).(fmt.Stringer)
		return fmt.Sprint(len(m), m[oneInt{1}], m[1], m[count(1)], m[overOneInt{1}], m[oneCount{1}], m[oneOf[int]{1}], m[struct{ N int }{1}], m[oneOf[count]{1}], " ",
			any(oneInt{1}) == any(1), any(oneInt{1}) == any(struct{ N int }{1}), any(oneCount{1}) == any(count(1)), any(oneInt{1}) == any(oneInt{1}), any(overOneInt{1}) == any(oneInt{1}), " ",
			which(1), which(count(1)), which(oneInt{1}), which(overOneInt{1}), which(struct{ N int }{1}), which(oneCount{1}), which(oneOf[int]{1}), which(oneOf[count]{1}), " ",
			reflect.DeepEqual(oneInt{1}, 1), reflect.DeepEqual(oneCount{1}, count(1)), reflect.DeepEqual(oneInt{1}, struct{ N int }{1}), reflect.DeepEqual(oneInt{1}, oneInt{1}), reflect.DeepEqual(oneOf[int]{1}, 1), " ", ok1, ok2, ok3)
	})
	show("13 typed calls", func() string {
		f := func(o oneInt, c count, cs counts, a any, p *oneInt, oc oneCount) string {
			return fmt.Sprint(o, int(c), cs, a, p.N, int(oc.C))
		}
		call := func(args ...any) string {
			return try(func() string {
				in := make([]reflect.Value, len(args))
				for i, a := range args {
					in[i] = reflect.ValueOf(a)
				}
				return reflect.ValueOf(f).Call(in)[0].String()
			})
		}
		p := &oneInt{9}
		mf := func(ret any) string {
			return try(func() string {
				g := reflect.MakeFunc(reflect.TypeFor[func(oneInt) oneCount](), func(a []reflect.Value) []reflect.Value { return []reflect.Value{reflect.ValueOf(ret)} })
				return fmt.Sprint(g.Interface().(func(oneInt) oneCount)(oneInt{1}))
			})
		}
		return call(oneInt{1}, count(2), counts{3}, 4, p, oneCount{5}) + " | " + call(oneInt{1}, count(2), []int{3}, oneInt{4}, p, oneCount{5}) + " | " + call(1, count(2), counts{3}, 4, p, oneCount{5}) +
			" | " + call(oneInt{1}, 2, counts{3}, 4, p, oneCount{5}) + " | " + call(oneInt{1}, count(2), counts{3}, 4, p, count(5)) + " | " + call(oneInt{1}, count(2), counts{3}, 4, p, 5) +
			" | " + call(struct{ N int }{1}, count(2), counts{3}, 4, p, oneCount{5}) + " | " + call(overOneInt{1}, count(2), counts{3}, 4, p, oneCount{5}) + " | " + call(oneInt{1}, count(2), counts{3}, 4, oneInt{9}, oneCount{5}) +
			" || " + mf(oneCount{6}) + " | " + mf(count(6)) + " | " + mf(6) + " | " + mf(struct{ C count }{6}) + " | " + mf(oneInt{6})
	})
	show("14 Set through a pointer, Copy, AppendSlice, Swapper, sort.Slice, Select", func() string {
		set := func(dst any, v any) string {
			return try(func() string {
				reflect.ValueOf(dst).Elem().Set(reflect.ValueOf(v))
				return fmt.Sprint(reflect.ValueOf(dst).Elem().Interface())
			})
		}
		var o oneInt
		var a any
		var cs counts
		var ocs oneCounts
		var ov overOneInt
		var oc oneCount
		var of oneOf[int]
		out := set(&o, oneInt{1}) + " | " + set(&o, 7) + " | " + set(&o, struct{ N int }{2}) + " | " + set(&o, overOneInt{3}) + " | " + set(&a, oneInt{4}) + " | " + set(&cs, []int{5}) +
			" | " + set(&ocs, counts{6}) + " | " + set(&ocs, []int{6}) + " | " + set(&ov, oneInt{7}) + " | " + set(&ov, 7) + " | " + set(&oc, count(8)) + " | " + set(&oc, 8) + " | " + set(&of, 9) + " | " + set(&of, oneOf[int]{9})
		out += " || " + try(func() string {
			reflect.ValueOf(&oc).Elem().Field(0).Set(reflect.ValueOf(count(2)))
			reflect.ValueOf(&oc).Elem().Field(0).SetInt(oc.C.plus())
			return fmt.Sprint(int(oc.C))
		}) + " | " + try(func() string { reflect.ValueOf(&oc).Elem().Field(0).Set(reflect.ValueOf(2)); return "set an int" })
		out += " || " + try(func() string {
			return fmt.Sprint(reflect.Copy(reflect.ValueOf([]oneInt{{0}}), reflect.ValueOf([]int{1})))
		}) +
			" | " + try(func() string {
			return fmt.Sprint(reflect.Copy(reflect.ValueOf([]oneInt{{0}}), reflect.ValueOf([]oneInt{{1}})))
		}) +
			" | " + try(func() string {
			return fmt.Sprint(reflect.AppendSlice(reflect.ValueOf([]oneInt{{0}}), reflect.ValueOf([]struct{ N int }{{1}})))
		}) +
			" | " + try(func() string {
			return fmt.Sprint(reflect.AppendSlice(reflect.ValueOf([]oneInt{{0}}), reflect.ValueOf([]int{1})))
		}) +
			" | " + try(func() string {
			return fmt.Sprint(reflect.AppendSlice(reflect.ValueOf([]oneCount{{0}}), reflect.ValueOf([]oneCount{{1}})))
		})
		s1 := []oneInt{{3}, {1}, {2}}
		sort.Slice(s1, func(i, j int) bool { return s1[i].N < s1[j].N })
		s2 := []oneCount{{3}, {1}, {2}}
		sort.Slice(s2, func(i, j int) bool { return s2[i].C < s2[j].C })
		s3 := []oneOf[int]{{3}, {1}, {2}}
		reflect.Swapper(s3)(0, 2)
		s4 := []oneCounts{{counts{3}}, {counts{1}}}
		reflect.Swapper(s4)(0, 1)
		s5 := []oneAny{{3}, {"a"}}
		reflect.Swapper(s5)(0, 1)
		c := make(chan oneInt, 2)
		sel := try(func() string {
			i, _, _ := reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(c), Send: reflect.ValueOf(oneInt{1})}})
			return fmt.Sprint(i, <-c)
		}) + " | " + try(func() string {
			reflect.Select([]reflect.SelectCase{{Dir: reflect.SelectSend, Chan: reflect.ValueOf(c), Send: reflect.ValueOf(1)}})
			return fmt.Sprint("sent an int ", len(c))
		}) + " | " + try(func() string { return fmt.Sprint(reflect.ValueOf(c).TrySend(reflect.ValueOf(1))) })
		return out + " || " + fmt.Sprint(s1, s2, s3, s4, s5) + " || " + sel
	})
}

func (c count) plus() int64 { return int64(c) + 40 }
