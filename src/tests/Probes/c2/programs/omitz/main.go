package main

import (
	"encoding/json"
	"fmt"
)

type Zeroer interface{ IsZero() bool }

type day struct{ n int }

func (d day) IsZero() bool { return d.n == 0 }

type event struct {
	Name string `json:"name"`
	At   Zeroer `json:"at,omitzero"`
}

func main() {
	for _, e := range []event{{"a", day{0}}, {"b", nil}, {"c", day{3}}} {
		out, err := json.Marshal(e)
		fmt.Println(string(out), err)
	}
}
