package main

import (
	"encoding/json"
	"fmt"
)

type Result struct {
	A int
	S string `json:"-"`
}

func (b *Result) MarshalJSON() ([]byte, error) {
	type Alias Result
	return json.Marshal(struct {
		Alias
		Statement json.RawMessage `json:"statement,omitempty"`
	}{Alias: Alias(*b), Statement: json.RawMessage(`"` + b.S + `"`)})
}

func (b *Result) UnmarshalJSON(data []byte) error {
	type Alias Result
	aux := &struct {
		Alias
		Statement json.RawMessage `json:"statement,omitempty"`
	}{Alias: Alias(*b)}
	if err := json.Unmarshal(data, aux); err != nil {
		return err
	}
	b.A = aux.A
	return json.Unmarshal(aux.Statement, &b.S)
}

func main() {
	d, err := json.Marshal(&Result{3, "s"})
	fmt.Println(string(d), err)
	var r Result
	fmt.Println(json.Unmarshal(d, &r), r.A, r.S)
}
