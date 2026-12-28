// The sample program for github.com/stretchr/objx v0.5.3: values out of nested JSON by path, with their types and defaults.
package main

import (
	"fmt"

	"github.com/stretchr/objx"
)

func main() {
	m, err := objx.FromJSON(`{"name":"go2cs","tags":["go","cs"],"place":{"city":"Bonn","zip":53111}}`)
	fmt.Println(err, m.Get("name").Str(), m.Get("tags[1]").Str(), m.Get("place.city").Str())
	fmt.Println(m.Get("place.zip").Float64(), m.Get("place.street").Str("none"), m.Has("place.street"))
	m.Set("place.street", "Markt")
	fmt.Println(m.Get("place.street").IsStr(), m.Get("tags").InterSlice())
	out, err := m.Exclude([]string{"tags"}).JSON()
	fmt.Println(out, err)
}
