// An array field of a struct that is also read over raw memory, used as a whole: copied, stored, passed, returned,
// compared, sliced, and addressed. The struct holds its arrays inline, so it has Go's layout, and each of these uses is
// one of the struct's own memory. golang.org/x/sys/unix decodes a socket address this way.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"reflect"
	"unsafe"

	"go2cs/InlineArrayWholeUses/kept"
	"go2cs/InlineArrayWholeUses/sockaddr"
	"go2cs/InlineArrayWholeUses/views"
)

type packet struct {
	Kind uint16
	Mac  [6]byte
	Seq  [2]uint32
}

func packetAt(b []byte) *packet {
	return (*packet)(unsafe.Pointer(&b[0]))
}

var last packet

func (p packet) masked() []byte {
	m := p.Mac[:]
	m[0] = 0xff

	return m
}

func zero(b *byte) { *b = 0 }

func sum(a [2]uint32) uint32 {
	a[0] += a[1]
	return a[0]
}

func sockets() {
	var rsa sockaddr.RawAny

	in := &sockaddr.Inet4{Port: 8080, Addr: [4]byte{127, 0, 0, 1}}
	p, n := in.Raw()
	sockaddr.Receive(&rsa, p, n)
	out := sockaddr.Decode(&rsa).(*sockaddr.Inet4)
	fmt.Println(out.Port, out.Addr, n)

	name := append([]byte{sockaddr.FamilyUnix, 0}, "/run/x.sock\x00"...)
	sockaddr.Receive(&rsa, unsafe.Pointer(&name[0]), uint32(len(name)))
	fmt.Println(sockaddr.Decode(&rsa).(*sockaddr.Unix).Name)

	abstract := append([]byte{sockaddr.FamilyUnix, 0}, "\x00hidden\x00"...)
	sockaddr.Receive(&rsa, unsafe.Pointer(&abstract[0]), uint32(len(abstract)))
	fmt.Println(sockaddr.Decode(&rsa).(*sockaddr.Unix).Name, rsa.Addr.Data[0])

	service := &sockaddr.Service{Id: 7, Name: "print"}
	p, n = service.Raw()
	sockaddr.Receive(&rsa, p, n)
	named := sockaddr.Decode(&rsa).(*sockaddr.Service)
	fmt.Println(named.Id, named.Name, n)
	fmt.Println(service.Rename("xy"))

	request := sockaddr.NewRequest("eth0")
	held := request.Name()
	held[3] = '1'
	fmt.Println(string(request.Name()), request.Word())
	request.Clear()
	fmt.Println(held, request.Word())
}

func privileges() {
	b := make([]byte, 4+2*12)
	b[0] = 2

	for i := range 6 {
		b[4+4*i] = byte(10 + i)
	}

	p := sockaddr.View(b)
	all := p.All()
	fmt.Println(p.Count, all, *p)

	all[1].Attr = 0x0102
	q := &p.First[0]
	q.High = 77
	fmt.Println(b[8], b[24], b[25], p.First[0].High)
}

func records() {
	r := sockaddr.Make(1, [4]uint32{1, 2, 3, 4}, [8]byte{'a', 'b'})
	c := r
	r.SetKey([4]uint32{5, 6, 7, 8})
	k := r.GetKey()
	k[0] = 100
	fmt.Println(r, c, k, r.SameKey(c))

	*r.KeyPointer() = 60
	r.KeySlice()[1] = 70
	*r.NameWord() |= 0x7a << 56
	fmt.Println(r.Key, r.Name, sockaddr.Bytes(&r)[8], len(r.KeySlice()), cap(r.KeySlice()))

	other := sockaddr.From(&r)
	renamed := other.Renamed([8]byte{'n'})
	fmt.Println(other, renamed.Name, r.SameKey(other))

	err := r.Fill()
	fmt.Println(err, r.Key)
	fmt.Println(sockaddr.Exchange(&r, &c, [4]uint32{0, 0, 0, 1}), r.Key, c.Key)
}

// importer uses the arrays of another package's structs.
func importer() {
	var r sockaddr.Record

	key := [4]uint32{4, 3, 2, 1}
	r.Key = key
	key[0] = 0
	fmt.Println(r.Key, r.Key == key)

	r.Key, r.Name = key, [8]byte{1}
	var err error
	r.Key, err = sockaddr.Split()
	fmt.Println(r, err)

	s := sockaddr.Record{Key: key, Name: r.Name}
	s.Key, r.Key = r.Key, s.Key
	fmt.Println(s, r)

	p := &s.Key[2]
	*p = 55
	word := (*[2]uint32)(unsafe.Pointer(&s.Key))
	word[1] = 44
	window := s.Key[1:]
	window[2] = 66
	fmt.Println(s.Key, window, p == &s.Key[2], p == &s.Key[1])
}

// capture holds a packet beside a string, so its memory cannot be held still.
type capture struct {
	Name string
	Pkt  packet
}

// reflected reads and writes the arrays through reflect, as fmt and encoding/binary do.
func reflected() {
	pk := packet{Kind: 7, Mac: [6]byte{1, 2, 3, 4, 5, 6}, Seq: [2]uint32{8, 9}}
	fmt.Printf("%v %+v %#v %x\n", pk, &pk, pk, pk)

	v := reflect.ValueOf(pk)
	fmt.Println(v.Field(1).Type(), v.Field(1).Type() == reflect.TypeOf([6]byte{}), v.Field(1).Len(), v.Field(1).Index(2), v.Field(1).CanAddr())
	fmt.Println(v.Field(2).Interface().([2]uint32)[1], v.Type().Field(1).Type, v.Type().Field(2).Offset)

	e := reflect.ValueOf(&pk).Elem()
	e.Field(1).Index(0).SetUint(100)
	e.Field(2).Set(reflect.ValueOf([2]uint32{10, 11}))
	copy(e.Field(1).Bytes()[4:], "z")
	e.Field(2).Slice(1, 2).Index(0).SetUint(12)
	copy(e.Field(1).Addr().Interface().(*[6]byte)[:], []byte{1, 0, 0, 0, 0, pk.Mac[4]})
	*e.Field(2).Index(0).Addr().Interface().(*uint32) += 5
	fmt.Println(pk, reflect.DeepEqual(pk, last), e.Field(1).IsZero())

	c := capture{"c", pk}
	h := reflect.ValueOf(&c).Elem().Field(1)
	h.Field(1).Index(1).SetUint(33)
	h.Field(2).Set(reflect.Zero(h.Field(2).Type()))
	seq := h.Field(2).Index(1).Addr().Interface().(*uint32)
	*seq = 6
	fmt.Printf("%v %+v %v\n", c, &c, *seq)

	var out bytes.Buffer
	fmt.Println(binary.Write(&out, binary.BigEndian, &pk), out.Bytes())

	var back packet
	fmt.Println(binary.Read(&out, binary.BigEndian, &back), back == pk, back)
}

// grid has an array of arrays, whose rows are used as wholes, and an array of structs.
type grid struct {
	M [2][3]int32
	E [2]struct{ G, K int32 }
}

func nested() {
	b := make([]int32, 10)

	for i := range b {
		b[i] = int32(i)
	}

	g := (*grid)(unsafe.Pointer(&b[0]))
	boxed := any(g.M[1])
	row := g.M[1]
	row[0] = 100
	g.M[0] = row
	g.M[1][2] = 77
	fmt.Println(boxed, row, g.M[0], b, g.M[1] == row, g.M[0] == [3]int32{100, 4, 5})
	fmt.Println(g.E, *g, g.M, reflect.TypeOf(*g).Field(0).Type)
}

func main() {
	sockets()
	nested()
	reflected()
	privileges()
	records()
	importer()
	stepped()
	pointers()
	distances()
	places()
	offsets()
	spellings()
	numbers()
	moved()
	converted()
	views.Run()
	kept.Run()

	b := []byte{1, 0, 2, 3, 4, 5, 6, 7, 1, 0, 0, 0, 2, 0, 0, 0}
	pk := packetAt(b)
	mac := pk.Mac
	last = *pk
	zero(&pk.Mac[1])
	zero(&last.Mac[2])
	fmt.Println(mac, pk.Mac, last.Mac, b[3], sum(pk.Seq), pk.Seq)

	fmt.Println(last.masked(), last.Mac)

	seq := last.Seq[:]
	seq[1] = 9
	last.Seq[0]++
	fmt.Println(last.Seq, pk.Seq == last.Seq, pk.Seq == [2]uint32{1, 2})

	local := packet{Kind: 3, Mac: mac, Seq: pk.Seq}
	first := &local.Mac[0]
	*first = 200
	saved := local
	*first = 201
	local.Mac, saved.Mac = saved.Mac, local.Mac
	fmt.Println(local, saved, *first)

	byMac := map[[6]byte]string{mac: "known"}
	fmt.Println(byMac[mac], byMac[pk.Mac] == "", any(pk.Seq) == any([2]uint32{1, 2}))

	func() {
		defer func() { fmt.Println(recover()) }()
		i := len(mac)
		zero(&pk.Mac[i])
	}()
}
