package main

import (
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
)

type Alias = int

type Named struct {
	Inner struct{ V any }
	List  []struct {
		K string
		V interface{}
	}
}

type box[T any] struct{ v T }

type row struct{ V any }

type impl struct{}

func (impl) Get() struct{ V any } { return struct{ V any }{16} }

var global = []struct {
	N Alias
	R rune
}{{1, 'a'}}

func is[T any](v any) bool { _, ok := v.(T); return ok }

func first[T any](xs []T) T { return xs[0] }







func c5() {
	var r interface{ io.Reader } = strings.NewReader("abc")
	var w interface {
		Read(p []byte) (n int, err error)
	} = r
	var q interface{ Read([]uint8) (int, error) } = w
	buf := make([]byte, 2)
	n, _ := q.Read(buf)
	var v any = []interface{ io.Reader }{r}
	_, ok1 := v.([]interface {
		Read(p []byte) (n int, err error)
	})
	_, ok2 := v.([]interface{ io.Reader })
	var u any = []interface{ Read([]uint8) (int, error) }{q}
	_, ok3 := u.([]interface {
		Read(p []byte) (n int, err error)
	})
	fmt.Println(5, n, string(buf), ok1, ok2, ok3)
}





















func main() {
	c5()
}

var _, _ = io.EOF, strings.NewReader
var _ = json.Marshal
var _ = reflect.TypeOf
var _ = slices.Contains[[]int]
var _ Named
var _ box[int]
var _ row
var _ = impl.Get
var _ = global
