package wrap

import "fmt"

// next is named like the parent directory of next/stats, whose namespace hides the type outside this package's class:
// a method of it names the type through the class, and package_info.cs names it bare in the records the method adds.
type next struct{ n int }

type stepper interface{ Step() stepper }

func (p *next) Step() stepper {
	q := &next{p.n + 1}
	q.n++
	return q
}

// Hidden reads the interface value a method of next builds.
func Hidden() {
	fmt.Println("hidden:", (&next{1}).Step().Step().(*next).n)
}
