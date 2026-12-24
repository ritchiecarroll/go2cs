// An anonymous struct over a FUNCTION-LOCAL type is a type of its own function. Go spells the local type by its package and
// its name, so `struct { tmp; ID any }` reads the same in every function that declares a `tmp`, and one lifted struct served
// them all: a method decoded through another method's fields.
package main

import (
	"encoding/json"
	"fmt"
)

// Two types, one method name, one local type name, other tags.
type service struct {
	Name string
	ID   string
}

type uptime struct {
	Name string
	ID   string
}

func (r *service) UnmarshalJSON(b []byte) error {
	type tmp struct {
		Name string `json:"service_name"`
	}
	var s struct {
		tmp
		ID any `json:"id"`
	}
	err := json.Unmarshal(b, &s)
	r.Name, r.ID = s.Name, fmt.Sprint(s.ID)
	return err
}

func (r *uptime) UnmarshalJSON(b []byte) error {
	type tmp struct {
		Name string `json:"host_name"`
	}
	var s struct {
		tmp
		ID any `json:"id"`
	}
	err := json.Unmarshal(b, &s)
	r.Name, r.ID = s.Name, fmt.Sprint(s.ID)
	return err
}

// Both methods on one type, each with its own Alias, by pointer and as a call's argument.
type result struct {
	Score int     `json:"score"`
	Note  *string `json:"note,omitempty"`
}

func (r result) MarshalJSON() ([]byte, error) {
	type Alias result
	return json.Marshal(&struct {
		*Alias
		Kind string `json:"kind"`
	}{Alias: (*Alias)(&r), Kind: "result"})
}

func (r *result) UnmarshalJSON(b []byte) error {
	type Alias result
	aux := &struct {
		*Alias
		Kind string `json:"kind"`
	}{Alias: (*Alias)(r)}
	if err := json.Unmarshal(b, aux); err != nil {
		return err
	}
	if aux.Kind != "result" {
		return fmt.Errorf("kind %q", aux.Kind)
	}
	return nil
}

// The same pair on another type.
type point struct {
	X int `json:"x"`
}

func (p point) MarshalJSON() ([]byte, error) {
	type Alias point
	return json.Marshal(&struct {
		*Alias
		Kind string `json:"kind"`
	}{Alias: (*Alias)(&p), Kind: "point"})
}

func (p *point) UnmarshalJSON(b []byte) error {
	type Alias point
	aux := &struct {
		*Alias
		Kind string `json:"kind"`
	}{Alias: (*Alias)(p)}
	return json.Unmarshal(b, aux)
}

// A generic receiver, beside a plain one with the same method.
type box[T any] struct {
	V T
	N int
}

func (b box[T]) show() string {
	type plain struct {
		V T
		N int
	}
	return fmt.Sprintf("%+v", struct {
		Plain plain
		Kind  string
	}{plain{b.V, b.N}, "box"})
}

type tag struct{ S string }

func (t tag) show() string {
	type plain tag
	return fmt.Sprintf("%+v", struct {
		Plain plain
		Kind  string
	}{plain(t), "tag"})
}

// A plain function beside the methods.
func show() string {
	type plain struct{ A, B int }
	return fmt.Sprintf("%+v", struct {
		Plain plain
		Kind  string
	}{plain{1, 2}, "func"})
}

// One local type used twice in one function: Go has one type, and assigns one value to the other.
func twice() (string, bool) {
	type item struct{ N int }
	var a struct {
		item
		Tag string
	}
	a.N, a.Tag = 1, "a"
	b := struct {
		item
		Tag string
	}{item{2}, "b"}
	list := []struct {
		item
		Tag string
	}{a, b}
	a = b
	var x any = a
	_, same := x.(struct {
		item
		Tag string
	})
	return fmt.Sprint(a, b, list, a == b), same
}

// Two local types of one name in two blocks of one function.
func blocks() (out string) {
	{
		type part struct{ A int }
		v := struct {
			part
			K int
		}{part{1}, 10}
		out += fmt.Sprintf("%+v ", v)
	}
	{
		type part struct{ B string }
		v := struct {
			part
			K int
		}{part{"two"}, 20}
		out += fmt.Sprintf("%+v", v)
	}
	return out
}

// An anonymous interface over a local type.
type left struct{}

type right struct{}

func (left) ask() string {
	type arg struct{ L int }
	var i interface{ get(arg) int } = getter[arg]{func(a arg) int { return a.L }}
	return fmt.Sprint(i.get(arg{3}))
}

func (right) ask() string {
	type arg struct{ R string }
	var i interface{ get(arg) int } = getter[arg]{func(a arg) int { return len(a.R) }}
	return fmt.Sprint(i.get(arg{"four"}))
}

type getter[T any] struct{ f func(T) int }

func (g getter[T]) get(v T) int { return g.f(v) }

func main() {
	var s service
	var u uptime
	fmt.Println(json.Unmarshal([]byte(`{"id":1,"service_name":"db","host_name":"no"}`), &s), s.Name, s.ID)
	fmt.Println(json.Unmarshal([]byte(`{"id":2,"host_name":"h1","service_name":"no"}`), &u), u.Name, u.ID)

	note := "n"
	b, err := json.Marshal(result{Score: 7, Note: &note})
	fmt.Println(string(b), err)
	var r result
	fmt.Println(json.Unmarshal(b, &r), r.Score, *r.Note)
	fmt.Println(json.Unmarshal([]byte(`{"kind":"other"}`), &r))

	b, err = json.Marshal(point{X: 5})
	fmt.Println(string(b), err)
	var p point
	fmt.Println(json.Unmarshal(b, &p), p.X)

	fmt.Println(box[string]{"v", 1}.show(), box[int]{8, 2}.show(), tag{"t"}.show(), show())
	fmt.Println(twice())
	fmt.Println(blocks())
	fmt.Println(left{}.ask(), right{}.ask())
}
