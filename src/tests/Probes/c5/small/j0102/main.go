package main

import (
	"fmt"

	"github.com/goccy/go-json"
)

type item struct {
	Name string            `json:"name"`
	Tags map[string]string `json:"tags"`
	N    []int             `json:"n"`
}

func main() {
	var it item
	err := json.Unmarshal([]byte(`{"name":"x","tags":{"a":"b"},"n":[1,2]}`), &it)
	fmt.Println(it.Name, it.Tags["a"], it.N, err)
	b, err := json.Marshal(it)
	fmt.Println(string(b), err)
}
