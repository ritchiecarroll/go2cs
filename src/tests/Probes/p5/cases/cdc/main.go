package main

import (
	"bytes"
	"fmt"
	"time"

	"github.com/ugorji/go/codec"
)

type User struct {
	Name string `codec:"name"`
	ID   UserID `codec:"id"`
	Tags []string
}
type UserID struct{ N int64 }
type UserIDs []UserID
type UserMap map[string]User
type Users struct {
	L UserIDs
	M UserMap
	P *User
	T time.Time
	A map[string]any
	U map[string]uint8
	F map[string]float64
	B []byte
	I any
}

func main() {
	in := Users{UserIDs{{1}, {-2}}, UserMap{"a": {"x", UserID{3}, []string{"t"}}}, &User{Name: "p"}, time.Unix(1e9, 5e8).UTC(),
		map[string]any{"k": 1.5}, map[string]uint8{"z": 200}, map[string]float64{"f": 2.25}, []byte{1, 2}, "s"}
	var mh codec.MsgpackHandle
	mh.Canonical = true
	mh.WriteExt = true
	var jh codec.JsonHandle
	jh.Canonical = true
	var ch codec.CborHandle
	ch.Canonical = true
	var bh codec.BincHandle
	bh.Canonical = true
	var sh codec.SimpleHandle
	sh.Canonical = true
	for _, h := range []codec.Handle{&mh, &jh, &ch, &bh, &sh} {
		var b bytes.Buffer
		err := codec.NewEncoder(&b, h).Encode(in)
		fmt.Printf("%s %v %d %x\n", h.Name(), err, b.Len(), b.Bytes())
		var out Users
		err = codec.NewDecoderBytes(b.Bytes(), h).Decode(&out)
		fmt.Println(err, out.L, out.M, *out.P, out.T, out.A, out.U, out.F, out.B, out.I)
		var gen any
		err = codec.NewDecoderBytes(b.Bytes(), h).Decode(&gen)
		fmt.Printf("%v %T\n", err, gen)
	}
}
