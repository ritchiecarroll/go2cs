package main

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

func main() {
	id := uuid.New()
	fmt.Println(id.Version(), id.Variant(), len(id.String()), id != uuid.Nil, len(uuid.NewString()))
	uuid.SetRand(strings.NewReader(strings.Repeat("0123456789abcdef", 8)))
	fmt.Println(uuid.New(), uuid.Must(uuid.NewRandom()))
	v7 := uuid.Must(uuid.NewV7())
	fmt.Println(v7.Version(), v7.Variant())
	uuid.SetRand(nil)
	a, b := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	fmt.Println(bytes.Compare(a[:], b[:]) < 0, a.String() < b.String())
	s := uuid.NewSHA1(uuid.NameSpaceDNS, []byte("example.com"))
	fmt.Println(s, uuid.NewMD5(uuid.NameSpaceURL, []byte("http://example.com")), s.Version())
	for _, in := range []string{"6ba7b810-9dad-11d1-80b4-00c04fd430c8", "{6ba7b810-9dad-11d1-80b4-00c04fd430c8}", "urn:uuid:6ba7b810-9dad-11d1-80b4-00c04fd430c8", "6ba7b8109dad11d180b400c04fd430c8", "6ba7b810-9dad-11d1-80b4-00c04fd430cg", "short", "urn:guid:6ba7b810-9dad-11d1-80b4-00c04fd430c8"} {
		u, err := uuid.Parse(in)
		fmt.Println(u, err, uuid.Validate(in))
		if err == nil {
			sec, ns := u.Time().UnixTime()
			fmt.Println(u.Version(), u.Variant(), u.URN(), u.ClockSequence(), time.Unix(sec, ns).UTC(), fmt.Sprintf("%x", u.NodeID()), u.ID(), u.Domain())
		}
	}
	type rec struct {
		ID   uuid.UUID     `json:"id"`
		Null uuid.NullUUID `json:"null"`
		M    map[uuid.UUID]int
	}
	r := rec{ID: s, M: map[uuid.UUID]int{s: 1}}
	j, err := json.Marshal(r)
	fmt.Println(string(j), err)
	var back rec
	fmt.Println(json.Unmarshal(j, &back), back.ID == s, back.Null.Valid, back.M[s])
	fmt.Println(json.Unmarshal([]byte(`{"id":"zz"}`), &back))
	var u uuid.UUID
	fmt.Println(u.Scan("6ba7b810-9dad-11d1-80b4-00c04fd430c8"), u, u.Scan(5), u.Scan([]byte{1, 2}))
	var val driver.Valuer = u
	fmt.Println(val.Value())
	bin, _ := u.MarshalBinary()
	fmt.Printf("%x %v\n", bin, u.UnmarshalBinary(bin[:3]))
	_, err = uuid.FromBytes(bin[:5])
	fmt.Println(err, uuid.IsInvalidLengthError(func() error { _, e := uuid.Parse("x"); return e }()))
	func() {
		defer func() { fmt.Println(recover()) }()
		uuid.MustParse("bad")
	}()
	t1, _ := uuid.NewUUID()
	t2, _ := uuid.NewUUID()
	fmt.Println(t1.Version(), t1 != t2, bytes.Equal(t1.NodeID(), t2.NodeID()), errors.Is(err, nil))
	m := map[uuid.UUID]string{s: "x"}
	fmt.Println(m[uuid.NewSHA1(uuid.NameSpaceDNS, []byte("example.com"))], uuid.UUIDs{s, u}.Strings())
}
