package main

import (
	"fmt"

	jsoniter "github.com/json-iterator/go"
)

type msg struct {
	Names []string
	N     int
	Raw   jsoniter.RawMessage
}

func main() {
	b, err := jsoniter.Marshal(map[string]int{"a": 1})
	fmt.Println(string(b), err)
	var m struct{ N int }
	fmt.Println(jsoniter.Unmarshal([]byte(`{"N":3}`), &m), m)
	b, err = jsoniter.Marshal(struct{ A []int }{[]int{1, 2}})
	fmt.Println(string(b), err)
	var xs []int
	fmt.Println(jsoniter.Unmarshal([]byte("[1,2,3]"), &xs), xs)
	var q msg
	fmt.Println(jsoniter.Unmarshal([]byte(`{"Names":["x","y"],"N":3,"Raw":{"k":1}}`), &q), q.Names, q.N, string(q.Raw))
	b, err = jsoniter.Marshal(q)
	fmt.Println(string(b), err)
}
