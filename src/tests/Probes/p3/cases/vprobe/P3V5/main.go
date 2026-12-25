// Review probe: a library generic that hands its type parameter to a third package's generic, which makes a container
// of it. The program imports the library and not the third package.
package main

import (
	"fmt"
	"time"

	"go2cs/P3V5/lib"
	"go2cs/P3V5/mid"
)

type own int

func (o own) String() string { return fmt.Sprint("own", int(o)) }

type ptr struct{ n int }

func (p *ptr) String() string { return fmt.Sprint("ptr", p.n) }

func main() {
	fmt.Println("01", lib.Gather(own(1)), lib.Gather(mid.Level(2)), lib.Gather(time.Second))
	fmt.Println("02", lib.Positions(own(1), own(2), own(1)), lib.Positions(time.Second, time.Minute))
	fmt.Println("03", lib.Shown(own(1)), lib.Shown(mid.Level(2)), lib.Shown(time.Second))
	fmt.Println("04", lib.Queued(own(1)), lib.Queued(mid.Level(2)), lib.Queued(time.Second))
	fmt.Println("05", lib.Own(own(1)), lib.Own(mid.Level(2)), lib.Own(time.Second))
	fmt.Println("06", mid.Gather(), mid.Positions(), mid.Pass(own(3)), mid.Pass(time.Hour))
	fmt.Println("07", lib.Shown(&ptr{n: 4}), lib.Queued(&ptr{n: 5}))
}
