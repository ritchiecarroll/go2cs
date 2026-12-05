package main

import (
	"fmt"

	"PointerCoreTypeDynamic/marsh"
)

type user struct {
	name string
	seen int
}

func (u *user) Marshal(enc *marsh.Encoder) error {
	if u == nil {
		enc.Add("nil user")
		return nil
	}
	u.seen++
	enc.Add("user " + u.name)
	return nil
}

func main() {
	users := []user{{name: "a"}, {name: "b"}, {name: "c"}}

	var enc marsh.Encoder
	am := marsh.Values(users)
	fmt.Println(am.MarshalArray(&enc), enc.Lines())

	// The element pointers alias the caller's slice: Marshal's writes are visible here.
	fmt.Println(users[0].seen, users[1].seen, users[2].seen)

	first, last, nilM, anyV := marsh.Inspect(users)
	var enc2 marsh.Encoder
	fmt.Println(first.Marshal(&enc2), last.Marshal(&enc2), enc2.Lines())
	fmt.Println(nilM != nil, nilM.Marshal(&enc2), enc2.Lines()[2])
	u, ok := anyV.(*user)
	fmt.Println(ok, u.name, u.seen, users[0].seen)

	var h marsh.Holder[*user, user]
	fmt.Println(h.IsNil(), h.Set(&users[1]).IsNil(), h.Set(nil).IsNil())
}
