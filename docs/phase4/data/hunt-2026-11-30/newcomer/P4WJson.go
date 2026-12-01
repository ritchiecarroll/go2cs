// A config/record tool using encoding/json the way a newcomer would.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Address struct {
	Street string `json:"street"`
	City   string `json:"city,omitempty"`
}

type Base struct {
	ID      int       `json:"id"`
	Created time.Time `json:"created"`
}

type Person struct {
	Base
	Name     string            `json:"name"`
	Age      int               `json:"age,omitempty"`
	Email    *string           `json:"email"`
	Tags     []string          `json:"tags"`
	Meta     map[string]any    `json:"meta,omitempty"`
	Addr     *Address          `json:"addr,omitempty"`
	Secret   string            `json:"-"`
	Dash     string            `json:"-,"`
	Score    float64           `json:"score,string"`
	Raw      json.RawMessage   `json:"raw,omitempty"`
	Extra    map[string]string `json:",omitempty"`
	private  int
	Level    Level `json:"level"`
	Duration time.Duration
}

type Level int

func (l Level) MarshalText() ([]byte, error) {
	return []byte([]string{"low", "mid", "high"}[l]), nil
}

func (l *Level) UnmarshalText(b []byte) error {
	switch string(b) {
	case "low":
		*l = 0
	case "mid":
		*l = 1
	case "high":
		*l = 2
	default:
		return fmt.Errorf("bad level %q", b)
	}
	return nil
}

type Temp float64

func (t Temp) MarshalJSON() ([]byte, error) { return []byte(fmt.Sprintf(`"%.1fC"`, float64(t))), nil }

func main() {
	email := "a@b.c"
	p := Person{
		Base:  Base{ID: 7, Created: time.Date(2024, 2, 29, 13, 4, 5, 123000000, time.UTC)},
		Name:  "Ann <admin> & co",
		Email: &email,
		Tags:  nil,
		Meta:  map[string]any{"z": 1, "a": []int{1, 2}, "m": map[string]bool{"t": true}},
		Score: 9.5, Dash: "dash", Secret: "s", private: 1,
		Raw:   json.RawMessage(`{"pre":"formatted"}`),
		Level: 2, Duration: 1500 * time.Millisecond,
	}
	out, err := json.Marshal(p)
	fmt.Println(string(out), err)
	ind, _ := json.MarshalIndent(map[string]any{"b": []any{1, "x", nil, true, 2.5}, "a": Temp(21.25)}, ">", "  ")
	fmt.Println(string(ind))

	var back Person
	err = json.Unmarshal(out, &back)
	fmt.Println(err, back.ID, back.Name, *back.Email, back.Tags == nil, back.Meta["a"], back.Score, back.Level, back.Created.Format(time.RFC3339Nano), back.Duration)
	fmt.Printf("%T %T %T\n", back.Meta["z"], back.Meta["a"], back.Meta["m"])

	// generic decode into any
	var anyv any
	json.Unmarshal([]byte(`{"n": 12345678901234567890, "f": 1.5, "s": "é😀", "arr": [1, {"x": null}]}`), &anyv)
	fmt.Printf("%v\n", anyv)
	dec := json.NewDecoder(strings.NewReader(`{"n": 12345678901234567890}`))
	dec.UseNumber()
	var nm map[string]any
	dec.Decode(&nm)
	fmt.Printf("%v %T\n", nm["n"], nm["n"])

	// errors a newcomer hits
	var target struct {
		Age int `json:"age"`
	}
	err = json.Unmarshal([]byte(`{"age": "old"}`), &target)
	var ute *json.UnmarshalTypeError
	fmt.Println(err, errors.As(err, &ute))
	if ute != nil {
		fmt.Println(ute.Field, ute.Value, ute.Offset)
	}
	err = json.Unmarshal([]byte(`{"age": 1,}`), &target)
	var se *json.SyntaxError
	fmt.Println(err, errors.As(err, &se))
	if se != nil {
		fmt.Println(se.Offset)
	}
	err = json.Unmarshal([]byte(`{"level": "extreme"}`), &back)
	fmt.Println(err)
	err = json.Unmarshal([]byte(`[1,2]`), nil)
	fmt.Println(err)
	_, err = json.Marshal(map[string]any{"c": make(chan int)})
	fmt.Println(err)
	strict := json.NewDecoder(strings.NewReader(`{"age": 3, "unknown": 1}`))
	strict.DisallowUnknownFields()
	fmt.Println(strict.Decode(&target))

	// streaming
	stream := json.NewDecoder(strings.NewReader(`{"a":1} {"a":2}
[{"a":3}]`))
	for {
		var v any
		if err := stream.Decode(&v); err != nil {
			fmt.Println("stream end:", err)
			break
		}
		fmt.Println("item", v)
	}
	tok := json.NewDecoder(strings.NewReader(`{"k": [true, null, "s", 1.0]}`))
	for {
		t, err := tok.Token()
		if err != nil {
			break
		}
		fmt.Printf("%T:%v ", t, t)
	}
	fmt.Println()

	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	enc.Encode(map[string]string{"html": "<b>&</b>"})
	var cb bytes.Buffer
	json.Compact(&cb, []byte("{ \"a\" : [ 1 , 2 ] }"))
	fmt.Println(cb.String(), json.Valid([]byte(`{"a":}`)))
	var hb bytes.Buffer
	json.HTMLEscape(&hb, []byte(`"<x>"`))
	fmt.Println(hb.String())
	// embedded struct conflicts and case-insensitive match
	var ci struct{ UserName string }
	json.Unmarshal([]byte(`{"username": "lower", "USERNAME": "upper"}`), &ci)
	fmt.Println(ci.UserName)
	// slices of structs and arrays
	var arr [2]int
	json.Unmarshal([]byte(`[5,6,7]`), &arr)
	var bs []byte
	json.Unmarshal([]byte(`"aGVsbG8="`), &bs)
	fmt.Println(arr, string(bs))
	b2, _ := json.Marshal(struct {
		B []byte
		F float64
		I any
		E struct{}
		P *int
	}{[]byte("hi"), 1e21, int64(-1), struct{}{}, nil})
	fmt.Println(string(b2))
}
