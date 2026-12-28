// Package registered: a type registered in generic code and used outside, and the other way round.
package registered

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
	"sync"
)

type Any interface{}
type W struct{ X any }

func enc[T any](v T) string {
	var b bytes.Buffer
	if err := gob.NewEncoder(&b).Encode(W{v}); err != nil {
		return err.Error()
	}
	var w W
	err := gob.NewDecoder(&b).Decode(&w)
	return fmt.Sprint(w, err)
}
func reg[T any](v T)              { gob.Register(v) }
func typ[T any](v T) reflect.Type { return reflect.TypeOf(v) }

// Run runs it.
func Run() {
	gob.Register(map[int]Any{})
	fmt.Println(enc(map[int]Any{1: 1}))
	reg(map[string]Any{})
	var b bytes.Buffer
	fmt.Println(gob.NewEncoder(&b).Encode(W{map[string]Any{"a": 1}}))
	var s sync.Map
	s.Store(typ([]Any{}), 1)
	fmt.Println(s.Load(reflect.TypeOf([]Any{})))
	m := map[reflect.Type]int{typ([]Any{}): 1}
	fmt.Println(m[reflect.TypeOf([]Any{})])
}
