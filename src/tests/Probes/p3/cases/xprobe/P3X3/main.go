// Review probe: the program imports hub alone; lib and util are reached through it.
package main

import (
	"fmt"
	"math/big"
	"time"

	"go2cs/P3X3/hub"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

func main() {
	d := 3 * time.Second
	m := time.March
	acc := big.Above
	fmt.Println("01", hub.Size(d), hub.Size(own(11)), hub.Size(acc))
	fmt.Println("02", hub.Shown(d), hub.Shown(own(12)), hub.Shown(m))
	fmt.Println("03", hub.Pair(d, m), hub.Pair(own(13), acc))
	fmt.Println("04", hub.Second())
	fmt.Println("05", hub.KeySize(d, d), hub.KeySize(own(1), own(2)))
}
