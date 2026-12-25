// Package lib exports a function selected from its own source that names the generic interface in its own type
// parameter list.
package lib

import "fmt"

type Key interface{ Bytes() []byte }

type Holder[E Key] interface {
	Key() E
}

func Fill[E Key, D Holder[E]](dst map[string]E, name string, d D) {
	dst[name] = d.Key()
	fmt.Println(name, dst[name].Bytes(), len(dst))
}
