// Review probe: a generic of another package that reads an S out of memory through package unsafe.
package main

import (
	"fmt"
	"time"

	"go2cs/P3X5/lib"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

func main() {
	d := 3 * time.Second
	m := time.March
	fmt.Println("01", lib.FromBits(d, int64(time.Minute)), lib.FromBits(m, 12), lib.FromBits(own(1), 513))
	fmt.Println("02", lib.Round(d), lib.Round(m), lib.Round(own(2)))
}
