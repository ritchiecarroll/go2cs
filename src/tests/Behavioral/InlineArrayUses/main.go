package main

import (
	"fmt"
	"reflect"
	"unsafe"
)

// The arrays of a struct that is read through an unsafe.Pointer are held inside the struct (go.arrays). This row uses
// such arrays in every way Go code uses an array: sliced, copied whole, stored, swapped, passed, returned, compared, read
// an element's address of, and walked by reflect and fmt.

// address is admitted: view converts it whole.
type address struct {
	Family uint16
	Data   [6]byte
	Words  [2]uint32
}

func view(a *address) []byte { return (*[16]byte)(unsafe.Pointer(a))[:] }

// request holds an address beside a string, so it has a Go reference and no pointer kind can pin it.
type request struct {
	Name string
	Addr address
	Next *request
}

func (r *request) data() []byte { return r.Addr.Data[1:4] }

func (a *address) clear() {
	for i := range a.Data[:] {
		a.Data[i] = 0
	}
	a.Words = [2]uint32{}
}

func sum(b [6]byte) (total int) {
	b[0] = 0
	for _, v := range b {
		total += int(v)
	}
	return total
}

func made(from byte) [6]byte { return [6]byte{from, from + 1, from + 2, from + 3, from + 4, from + 5} }

func slices() {
	var a address
	s := a.Data[:]
	copy(s, "abcdef")
	fmt.Println(string(a.Data[:]), len(s), cap(s), len(a.Data[2:4]), cap(a.Data[2:4:5]))
	s[0] = 'X'
	fmt.Println(string(a.Data[:3]), view(&a)[2] == 'X')

	words := a.Words[:]
	words[1] = 0x01020304
	fmt.Println(a.Words[1], view(&a)[12] == 4 || view(&a)[12] == 1)

	r := &request{Name: "r"}
	d := r.data()
	d[0], d[2] = 7, 9
	fmt.Println(r.Addr.Data, r.Name)

	list := []request{{Name: "zero"}, {Name: "one"}}
	copy(list[1].Addr.Data[2:], "zz")
	fmt.Println(list[1].Addr.Data, list[0].Addr.Data)

	defer func() { fmt.Println("recovered:", recover()) }()
	n := 7
	_ = a.Data[:n]
}

func elements() {
	var a address
	p := &a.Data[3]
	*p = 42
	q := &a.Words[0]
	*q += 5
	fmt.Println(a.Data[3], a.Words[0], p == &a.Data[3], p == &a.Data[2])

	r := request{Name: "r"}
	e := &r.Addr.Data[5]
	*e = 1
	fmt.Println(r.Addr.Data)
}

func whole() {
	var a, b address
	arr := made(1)
	a.Data = arr
	arr[0] = 100
	b.Data = a.Data
	a.Data[1] = 200
	fmt.Println(a.Data, b.Data, arr)

	held := a.Data[:]
	a.Data = made(10)
	fmt.Println(held)

	a.Data, b.Data = b.Data, a.Data
	fmt.Println(a.Data, b.Data)

	local := a.Data
	local[5] = 0
	fmt.Println(sum(a.Data), sum(local), a.Data == local, a.Data == b.Data, a.Data == made(1))

	c := address{Family: 3, Data: local, Words: [2]uint32{1, 2}}
	c.clear()
	fmt.Println(c.Data, c.Words, local)

	m := map[[6]byte]string{a.Data: "a", b.Data: "b"}
	fmt.Println(m[made(1)], m[made(10)])
}

func reflected() {
	a := address{Family: 2, Data: made(1), Words: [2]uint32{8, 9}}
	fmt.Println(a)
	fmt.Printf("%v %+v\n", &a, a)
	fmt.Printf("%#v\n", a)

	b := a
	fmt.Println(reflect.DeepEqual(a, b), reflect.DeepEqual(&a, &b))
	b.Data[5]++
	fmt.Println(reflect.DeepEqual(a, b), a == b)

	v := reflect.ValueOf(&a).Elem()
	f := v.Field(1)
	fmt.Println(f.Type(), f.Kind(), f.Len(), f.CanSet(), f.Index(2).Uint(), f.Type() == reflect.TypeOf([6]byte{}))
	f.Index(2).SetUint(77)
	fmt.Println(a.Data)
	f.Set(reflect.ValueOf(made(20)))
	fmt.Println(a.Data, f.Interface())
	reflect.Copy(f, reflect.ValueOf([]byte("go")))
	fmt.Println(a.Data, string(f.Slice(0, 2).Bytes()))
	f.Slice(1, 3).Index(0).SetUint(1)
	fmt.Println(a.Data)
	*f.Addr().Interface().(*[6]byte) = made(30)
	fmt.Println(a.Data)

	u := reflect.ValueOf(a)
	fmt.Println(u.Field(1).CanSet(), u.Field(1).Index(0), u.Field(2).Interface() == [2]uint32{8, 9})
	fmt.Println(v.Type().Field(1).Type, v.Type().Field(1).Offset, v.Type().Size())

	r := &request{Name: "r", Addr: a}
	fmt.Println(*r)
	reflect.ValueOf(r).Elem().Field(1).Field(1).Index(0).SetUint(5)
	fmt.Println(r.Addr.Data)
}

func main() {
	slices()
	elements()
	whole()
	reflected()
}
