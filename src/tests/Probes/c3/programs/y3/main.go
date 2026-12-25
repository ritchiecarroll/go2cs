package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

type hash [4]byte
type table [3][2]int
type holder struct{ H hash }

func (h hash) Hex() string { return fmt.Sprintf("%x", h[:]) }

func main() {
	var a hash
	v := reflect.ValueOf(&a).Elem()
	fmt.Println(reflect.Copy(v, reflect.ValueOf([]byte{1, 2, 3, 4, 5})), a.Hex())

	var b hash
	s := reflect.ValueOf(&b).Elem().Slice(1, 3)
	s.Index(0).SetUint(7)
	copy(s.Bytes(), []byte{8, 9})
	fmt.Println(b, s)

	var c hash
	s = reflect.ValueOf(&c).Elem().Slice3(0, 2, 3)
	s.Index(1).SetUint(7)
	fmt.Println(c, s.Cap())

	var d hash
	copy(reflect.ValueOf(&d).Elem().Bytes(), "abcd")
	fmt.Println(d)

	var h holder
	copy(reflect.ValueOf(&h).Elem().Field(0).Slice(0, 4).Bytes(), "wxyz")
	fmt.Println(h)

	hs := make([]hash, 2)
	reflect.Copy(reflect.ValueOf(hs).Index(1), reflect.ValueOf("1234"))
	fmt.Println(hs)

	hp := map[string]*hash{"k": new(hash)}
	reflect.Copy(reflect.ValueOf(hp).MapIndex(reflect.ValueOf("k")).Elem(), reflect.ValueOf("1234"))
	fmt.Println(*hp["k"])

	n := reflect.New(reflect.TypeOf(hash{})).Elem()
	reflect.Copy(n, reflect.ValueOf("1234"))
	fmt.Println(n.Interface().(hash).Hex())

	var t table
	r := reflect.ValueOf(&t).Elem().Slice(1, 2).Index(0)
	r.Index(1).SetInt(3)
	fmt.Println(t)
	for i := range t {
		x := reflect.ValueOf(&t).Elem().Index(i)
		reflect.Copy(x, reflect.ValueOf([]int{i, i}))
	}
	fmt.Println(t)

	var u hash
	p := (*[4]byte)(unsafe.Pointer(&u))
	p[2] = 5
	fmt.Println(u)

	var z [0]int
	fmt.Println(reflect.Copy(reflect.ValueOf(&z).Elem(), reflect.ValueOf([]int{1})))
	var e hash
	reflect.ValueOf(&e).Elem().Set(reflect.ValueOf(hash{1}))
	fmt.Println(e, reflect.ValueOf(&e).Elem().Len(), reflect.ValueOf(&e).Elem().CanAddr())
}
