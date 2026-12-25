// Review probe: a type parameter whose pointer has the method, handed to another package.
package main

import (
	"fmt"

	"go2cs/P3Z3/mid"
)

type pt struct{ x int }

func (p *pt) String() string { return fmt.Sprint("pt", p.x) }

func main() {
	fmt.Println("01", mid.Ptr(pt{8}), mid.Ptr[pt](pt{9}))
}
