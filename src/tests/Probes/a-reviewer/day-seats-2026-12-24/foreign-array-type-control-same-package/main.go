// The control: the same forms over an array type of this package, and over a type defined over one.
package main

import (
	"fmt"

	"fa4/lib"
)

type Key [4]byte
type MyKey Key
type Arr [2]lib.Item
type arr Arr

func main() {
	mk := MyKey{1, 2, 3, 4}
	plain := [4]byte(mk)
	back := MyKey(plain)
	items := [2]lib.Item(arr{{1}, {2}})
	ks := []MyKey{{1}, {2}}
	mp := map[string]MyKey{"a": {1, 2}}
	k := Key{5, 6}
	kp := [4]byte(k)
	kks := []Key{{1}, {2}}
	fmt.Println(plain, back, items, ks, mp, Key(kp), kks)
}
