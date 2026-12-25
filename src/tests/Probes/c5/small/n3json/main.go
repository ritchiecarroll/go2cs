package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

type Item struct {
	ID    int               `json:"id"`
	Name  string            `json:"name"`
	Price float64           `json:"price"`
	Tags  []string          `json:"tags,omitempty"`
	Meta  map[string]any    `json:"meta"`
	Dim   *Dim              `json:"dim,omitempty"`
	Attr  map[string]string `json:"attr,omitempty"`
	skip  int
	Skip  string `json:"-"`
}
type Dim struct{ W, H float32 }
type Base struct {
	Created time.Time `json:"created"`
	Status  Status    `json:"status"`
}
type Status int

func (s Status) MarshalJSON() ([]byte, error) { return json.Marshal([]string{"new", "paid"}[s]) }
func (s *Status) UnmarshalJSON(b []byte) error {
	var t string
	if err := json.Unmarshal(b, &t); err != nil {
		return err
	}
	switch t {
	case "new":
		*s = 0
	case "paid":
		*s = 1
	default:
		return fmt.Errorf("bad status %q", t)
	}
	return nil
}

type Order struct {
	Base
	Items []Item        `json:"items"`
	Total json.Number   `json:"total"`
	Raw   json.RawMessage `json:"raw"`
	Big   int64         `json:"big,string"`
	Wait  time.Duration `json:"wait"`
}

var ErrNotFound = errors.New("not found")

type ValidationError struct {
	Field string
	Err   error
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Err.Error() }
func (e *ValidationError) Unwrap() error { return e.Err }

type codeErr int

func (c codeErr) Error() string { return "code " + strconv.Itoa(int(c)) }

func find(id int) error {
	switch {
	case id < 0:
		return &ValidationError{"id", fmt.Errorf("negative %d: %w", id, ErrNotFound)}
	case id == 0:
		return codeErr(7)
	}
	return nil
}

func main() {
	o := Order{Base: Base{time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC), 1}, Total: "12.50", Raw: json.RawMessage(`{"a":[1,2]}`), Big: 1 << 60, Wait: time.Second,
		Items: []Item{{ID: 1, Name: "a<b>&\"é", Price: 1.10, Tags: []string{"x"}, Meta: map[string]any{"z": 1, "a": nil, "m": []int{1}}, Dim: &Dim{1.5, 2}}, {ID: 2, Price: 1e21}}}
	b, err := json.Marshal(o)
	fmt.Println(string(b), err)
	var back Order
	fmt.Println(json.Unmarshal(b, &back))
	fmt.Printf("%+v\n%v %v %v %T\n", back.Base, back.Items[0].Meta, *back.Items[0].Dim, back.Total, back.Items[0].Meta["z"])
	ind, _ := json.MarshalIndent(map[string]any{"b": 1.0, "a": []any{true, nil, "s", 0.1}}, "", "  ")
	fmt.Println(string(ind))
	var v any
	for _, s := range []string{`{"a":1,"b":[1,{"c":null}],"n":12345678901}`, `{"a":}`, `[1,2`, `"x"`, `{"id":"no"}`, ``} {
		err := json.Unmarshal([]byte(s), &v)
		fmt.Println(v, err)
	}
	var it Item
	err = json.Unmarshal([]byte(`{"id":"no","NAME":"case"}`), &it)
	var ute *json.UnmarshalTypeError
	fmt.Println(err, errors.As(err, &ute), it.Name)
	if ute != nil {
		fmt.Println(ute.Field, ute.Value, ute.Type)
	}
	var st Status
	fmt.Println(json.Unmarshal([]byte(`"lost"`), &st))
	dec := json.NewDecoder(strings.NewReader(`{"id":1} {"id":2,"zzz":3}`))
	dec.DisallowUnknownFields()
	for {
		var i Item
		if err := dec.Decode(&i); err == io.EOF {
			break
		} else if err != nil {
			fmt.Println(err)
			break
		}
		fmt.Println(i.ID)
	}
	for _, id := range []int{-1, 0, 1} {
		err := fmt.Errorf("lookup %d: %w", id, find(id))
		var ve *ValidationError
		var ce codeErr
		fmt.Println(err, errors.Is(err, ErrNotFound), errors.As(err, &ve), errors.As(err, &ce), ce, ve != nil && ve.Field == "id")
	}
	j := errors.Join(ErrNotFound, codeErr(3))
	fmt.Println(j, errors.Is(j, ErrNotFound), errors.Is(j, codeErr(3)), errors.Unwrap(j) == nil)
	_, err = strconv.Atoi("12a")
	fmt.Println(err, errors.Is(err, strconv.ErrSyntax))
	_, err = strconv.ParseInt("999999999999999999999", 10, 64)
	fmt.Println(err)
	f, _ := strconv.ParseFloat("3.25", 64)
	bb, err := strconv.ParseBool("maybe")
	fmt.Println(f, bb, err, strconv.Quote("a\tb"), strconv.FormatInt(-255, 16))
}
