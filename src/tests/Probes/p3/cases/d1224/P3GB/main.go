// GenericCallOfLiteralAddress passes the address of an anonymous struct literal to a generic function whose type
// arguments the emission writes out, as go-github's addOptions(u, &struct{ … }{…}) does. The type argument was emitted as
// raw Go and the conversion failed.
package main

import (
	"fmt"
	"reflect"
	"strings"
)

type structPtr[T any] interface{ *T }

type ListOptions struct {
	Page int `url:"page"`
}

func addOptions[P structPtr[T], T any](path string, opts P) string {
	if opts == nil {
		return path
	}

	value := reflect.ValueOf(opts).Elem()
	parts := []string{}

	for i := range value.NumField() {
		parts = append(parts, fmt.Sprintf("%s=%v", value.Type().Field(i).Tag.Get("url"), value.Field(i)))
	}

	return path + "?" + strings.Join(parts, "&")
}

type Box[T any] struct{ Value T }

func box[T any](value T) Box[T] { return Box[T]{value} }

func count[P structPtr[T], T any](all ...P) string { return fmt.Sprintf("%d of %T", len(all), all) }

func both[P structPtr[T], T, U any](first P, second U) string {
	return fmt.Sprintf("%+v %+v", *first, second)
}

func set[P structPtr[T], T any](target P, value T) { *target = value }

type client struct{ base string }

func (c client) list(owner string) string {
	return addOptions(c.base+"/"+owner, &struct {
		Owner string `url:"owner"`
		Limit int    `url:"limit"`
	}{Owner: owner, Limit: 5})
}

func same() any {
	return &struct {
		Owner string `url:"owner"`
		Limit int    `url:"limit"`
	}{"other", 6}
}

func main() {
	fmt.Println(addOptions("repos", &ListOptions{Page: 2}))
	fmt.Println(client{"repos"}.list("go"))

	var none *ListOptions
	fmt.Println(addOptions("none", none))

	held, ok := same().(*struct {
		Owner string `url:"owner"`
		Limit int    `url:"limit"`
	})
	fmt.Println(addOptions("same", held), ok)

	b := box(&struct{ A int }{1})
	b.Value.A++
	fmt.Printf("%T %d\n", b, b.Value.A)

	fmt.Println(count(&struct{ A int }{1}, &struct{ A int }{2}, b.Value))
	fmt.Println(both(&struct{ A int }{1}, struct{ B string }{"b"}))
	fmt.Println(both(&struct{ C []struct{ D int } }{}, []struct{ B string }{{"b"}}))
	fmt.Println(both((&struct{ E map[string]struct{ F bool } }{}), &[]struct{ G int }{{7}}))

	late := func() string { return addOptions("late", &struct{ When string }{"now"}) }
	fmt.Println(late())

	point := struct{ X, Y int }{1, 2}
	set(&point, struct{ X, Y int }{3, 4})
	fmt.Println(point)
}
