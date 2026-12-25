// Review probe: one type parameter handed to a generic that reads memory and to one that does not, in another package.
package main

import (
	"fmt"

	"go2cs/P3X4/lib"
	"go2cs/P3X4/mid"
)

type own int16

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type ptr struct{ n int64 }

func (p *ptr) String() string { return fmt.Sprint("ptr", p.n) }

func main() {
	fmt.Println("01", mid.Report(own(1)), mid.Report(&ptr{2}), mid.Levels())
	fmt.Println("02", lib.Size(own(3)), lib.Name(own(4)), lib.Size(mid.Level(5)), lib.Name(mid.Level(6)))
}
