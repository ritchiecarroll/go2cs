package main

import (
	"fmt"

	"github.com/goccy/go-json"
)

type inner struct {
	X float64 `json:"x"`
	Y *int    `json:"y,omitempty"`
}

type doc struct {
	Name  string            `json:"name"`
	N     int               `json:"n"`
	U     uint8             `json:"u"`
	B     bool              `json:"b"`
	Tags  []string          `json:"tags"`
	M     map[string]int    `json:"m"`
	MS    map[string]string `json:"ms"`
	In    inner             `json:"in"`
	P     *inner            `json:"p"`
	Any   any               `json:"any"`
	Bytes []byte            `json:"bytes"`
	Arr   [3]int            `json:"arr"`
	Ins   []inner           `json:"ins"`
}

func main() {
	text := `{"name":"a\u0041b","n":-5,"u":200,"b":true,"tags":["x","y"],"m":{"k":1,"l":2},"ms":{"a":"b"},"in":{"x":1.5},"p":{"x":2.5,"y":7},"any":{"q":[1,"s",null,true]},"bytes":"aGk=","arr":[1,2,3],"ins":[{"x":1},{"x":2,"y":3}]}`
	var d doc
	err := json.Unmarshal([]byte(text), &d)
	fmt.Println(err)
	fmt.Println(d.Name, d.N, d.U, d.B, d.Tags, d.M, d.MS, d.In.X, d.P.X, *d.P.Y, d.Any, string(d.Bytes), d.Arr, len(d.Ins), *d.Ins[1].Y)
	out, err := json.Marshal(d)
	fmt.Println(string(out), err)
	out, err = json.Marshal(map[string]any{"b": 1, "a": []int{1, 2}})
	fmt.Println(string(out), err)
	var a any
	fmt.Println(json.Unmarshal([]byte(`[1,{"a":null}]`), &a), a)
	fmt.Println(json.Unmarshal([]byte(`{"n":"x"}`), &d))
}
