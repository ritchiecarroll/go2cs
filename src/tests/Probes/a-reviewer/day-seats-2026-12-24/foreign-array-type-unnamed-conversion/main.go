// A type defined over another package's array type, converted to and from the unnamed array type, and written as an
// element without its type.
package main

import (
	"fmt"

	"fa3/lib"
)

type MyKey lib.Key
type arr lib.Arr

func main() {
	mk := MyKey{1, 2, 3, 4}
	plain := [4]byte(mk)
	back := MyKey(plain)
	items := [2]lib.Item(arr{{1}, {2}})
	ks := []MyKey{{1}, {2}}
	mp := map[string]MyKey{"a": {1, 2}}
	fmt.Println(plain, back, items, ks, mp)
}
