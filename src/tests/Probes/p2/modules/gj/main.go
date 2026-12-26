package main

import (
	"fmt"
	"strings"

	json "github.com/goccy/go-json"
)

type addr struct {
	City string            `json:"city"`
	Tags []string          `json:"tags,omitempty"`
	Meta map[string]any    `json:"meta,omitempty"`
	M    map[string]string `json:"m,omitempty"`
}

type person struct {
	Name  string           `json:"name"`
	Age   int              `json:"age"`
	Ratio float64          `json:"ratio"`
	Addr  *addr            `json:"addr"`
	Counts map[int]int64   `json:"counts"`
	Any   any              `json:"any"`
	Raw   json.RawMessage  `json:"raw"`
}

func main() {
	p := person{Name: "Ann <b>", Age: 7, Ratio: 1.5, Addr: &addr{City: "Oslo", Tags: []string{"a", "b"}, M: map[string]string{"y": "2", "x": "1"}}, Counts: map[int]int64{2: 20, 1: 10}, Any: []any{1, "two", nil, true}, Raw: json.RawMessage(`{"k":[1,2]}`)}
	b, err := json.Marshal(p)
	fmt.Println(string(b), err)
	b, err = json.MarshalIndent(p.Addr, "", "  ")
	fmt.Println(string(b), err)

	var q person
	err = json.Unmarshal([]byte(`{"name":"Bob","age":42,"ratio":2.25,"addr":{"city":"Rome","tags":["x","y","z"],"meta":{"a":1,"b":[true,null,"s"]},"m":{"k":"v"}},"counts":{"5":50,"6":60},"any":{"z":[1.5]},"raw":[1, 2]}`), &q)
	fmt.Println(err, q.Name, q.Age, q.Ratio, *q.Addr, q.Counts, q.Any, string(q.Raw))

	var m map[string]any
	fmt.Println(json.Unmarshal([]byte(`{"a":{"b":[1,2,{"c":"d"}]},"e":1e3}`), &m), m)
	var l []map[string]int
	fmt.Println(json.Unmarshal([]byte(`[{"a":1},{"b":2},null]`), &l), l)
	var bad person
	fmt.Println(json.Unmarshal([]byte(`{"name":5}`), &bad))
	fmt.Println(json.Unmarshal([]byte(`{"name":`), &bad))

	d := json.NewDecoder(strings.NewReader(`{"name":"one"} {"name":"two","counts":{"1":1}}`))
	for d.More() {
		var x person
		if err := d.Decode(&x); err != nil {
			fmt.Println(err)
			break
		}
		fmt.Println(x.Name, x.Counts)
	}
}
