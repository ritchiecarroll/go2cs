// RootPackageName consumes a module-root package named unlike its slashless module path (see
// RootPackageNameLib): a value cast and a pointer cast to local interfaces, and a field of one of its types.
package main

import (
	"fmt"

	clock "RootPackageNameLib"
)

type Nower interface {
	Now() int
	Since(t int) int
}

type Ticker interface {
	Tick() int
}

type event struct {
	at   clock.Zone
	when int
}

func describe(n Nower) string {
	return fmt.Sprintf("%d %d", n.Now(), n.Since(2))
}

func main() {
	c := clock.RealClock{Base: 42}

	var n Nower = c
	c.Base = 7 // the interface holds a copy
	fmt.Println("value:", describe(n), c.Now())

	t := &clock.Ticker{}
	var tk Ticker = t
	tk.Tick()
	fmt.Println("pointer:", tk.Tick(), t.Tick())

	e := event{at: clock.Zone{Name: "UTC", Offset: 0}, when: 3}
	fmt.Println("zone:", e.at.Name, e.at.Offset, e.when)

	back, ok := n.(clock.RealClock)
	fmt.Println("back:", back.Base, ok)
}
