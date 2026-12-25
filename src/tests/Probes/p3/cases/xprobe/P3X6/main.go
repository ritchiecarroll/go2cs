// Review probe: one type parameter handed, in its own package, to a generic that reads memory and to one that does not.
package main

import (
	"fmt"
	"time"

	"go2cs/P3X6/lib"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type ptr struct{ n int64 }

func (p *ptr) String() string { return fmt.Sprint("ptr", p.n) }

func main() {
	fmt.Println("01", lib.Report(own(1)), lib.Report(&ptr{2}), lib.Levels())
	fmt.Println("02", lib.Report(time.Second), lib.Name(time.March), lib.Size(time.Minute), lib.Name(own(5)))
}
