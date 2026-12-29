// Reflection reaches a struct's array of arrays through a pointer to the struct, and its stores land in the struct, also where the struct is
// laid out as in Go because the package looks at it through unsafe.Pointer. The address of such a field was refused, so encoding/binary,
// encoding/json and fmt panicked on a pointer to the struct.
package main

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"reflect"
	"unsafe"
)

type row [3]uint8

func (r row) String() string { return fmt.Sprint("row", r[0], r[1], r[2]) }

type grid [2]row

type cell struct {
	A uint8
	B [2]uint16
}

type rec struct {
	N uint16
	M [2][3]uint8
	G grid
	C [2][2]cell
	D [2][2][2]int32
	F float32
}

func (r *rec) raw() []byte { return (*[unsafe.Sizeof(rec{})]byte)(unsafe.Pointer(r))[:] }

func fill() *rec {
	r := &rec{N: 7, M: [2][3]uint8{{1, 2, 3}, {4, 5, 6}}, G: grid{{7}, {8, 9}}, F: 1.5}
	r.C[1][0] = cell{3, [2]uint16{4, 5}}
	r.D[1][0][1] = -6
	return r
}

func main() {
	r := fill()
	whole := r.M
	fmt.Println(r, *r, len(r.raw()))
	fmt.Printf("%v %+v %T\n", r.M, r.G, r.D)

	var b bytes.Buffer
	fmt.Println(binary.Write(&b, binary.LittleEndian, r), b.Len(), b.Bytes()[:14])
	var s rec
	fmt.Println(binary.Read(&b, binary.LittleEndian, &s), s == *r, s.raw()[3])

	j, err := json.Marshal(r)
	fmt.Println(string(j), err)
	s = rec{}
	fmt.Println(json.Unmarshal(j, &s), s == *r, s.D)
	fmt.Println(json.Unmarshal([]byte(`{"M":[[9],[8,7,6]],"C":[[{"A":1}]]}`), &s), s.M, s.C)

	b.Reset()
	var o2 rec
	fmt.Println(gob.NewEncoder(&b).Encode(r), gob.NewDecoder(&b).Decode(&o2), o2 == *r)
	fmt.Println(reflect.DeepEqual(r, &o2), reflect.DeepEqual(r, &s))

	v := reflect.ValueOf(r).Elem()
	m := v.FieldByName("M")
	first := r.M[0][:]
	m.Index(0).Index(1).SetUint(20)
	m.Index(1).Set(reflect.ValueOf([3]uint8{30, 31, 32}))
	fmt.Println(r.M, first, r.raw()[2:8], m.Interface() == any(r.M))
	m.Set(reflect.ValueOf(whole))
	fmt.Println(r.M, first, m.Index(1).Len())
	r.M[1][2] = 99
	fmt.Println(m.Index(1).Index(2).Uint(), m)
	reflect.Copy(m.Index(0), m.Index(1))
	fmt.Println(r.M, m.Index(0).Slice(1, 3))
	m.SetZero()
	fmt.Println(r.M, first)

	p := v.FieldByName("M").Addr().Interface().(*[2][3]uint8)
	p[1][0] = 5
	q := &p[0]
	q[2] = 6
	fmt.Println(r.M, len(p), *p)
	*p = whole
	fmt.Println(r.M, *q, *p == whole)

	addr := func(v reflect.Value) any { return v.Addr().Interface() }
	fmt.Println(addr(m) == addr(m), addr(m) == any(p), addr(m.Index(1)) == any(&r.M[1]), addr(m.Index(0)) == any(&r.M[1]), addr(m.Index(1).Index(2)) == any(&r.M[1][2]))
	seen := map[any]int{addr(m): 1, addr(m.Index(1)): 2}
	seen[addr(v.Field(1))]++
	seen[&r.M[1]]++
	fmt.Println(len(seen), seen[p], seen[&p[1]])
	g := v.FieldByName("G")
	fmt.Println(addr(g) == addr(g), map[any]int{addr(g): 1}[addr(v.Field(2))], addr(g.Index(1)) == any(&r.G[1]))

	n := g
	n.Index(1).Set(reflect.ValueOf(row{1, 1, 1}))
	n.Addr().Interface().(*grid)[0][1] = 2
	fmt.Println(r.G, n.Interface().(grid)[1], n.Index(0).Interface())

	c := v.FieldByName("C").Index(1).Index(1)
	c.Field(0).SetUint(77)
	c.Field(1).Index(1).SetUint(78)
	fmt.Println(r.C, c.Addr().Interface().(*cell).B)
	d := v.FieldByName("D").Index(0).Index(1)
	d.Index(0).SetInt(-1)
	v.FieldByName("D").Index(1).Set(v.FieldByName("D").Index(0))
	fmt.Println(r.D, v.NumField(), v.Field(4).Type())

	rs := []rec{*fill(), *fill()}
	e := reflect.ValueOf(rs).Index(1)
	e.Field(1).Index(1).Index(1).SetUint(50)
	fmt.Println(rs[1].M, rs[0].M, rs[1].raw()[6])
	raw := make([]byte, unsafe.Sizeof(rec{}))
	o := (*rec)(unsafe.Pointer(&raw[0]))
	reflect.ValueOf(o).Elem().Field(1).Index(1).Index(0).SetUint(60)
	reflect.ValueOf(o).Elem().Field(0).SetUint(258)
	fmt.Println(raw[:9], o.M)
}
