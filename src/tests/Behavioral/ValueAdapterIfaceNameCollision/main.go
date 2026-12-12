// ValueAdapterIfaceNameCollision converts ONE foreign value type to TWO interfaces that share a simple name: this
// package's own Clock (which embeds the foreign PassiveClock) and the foreign package's Clock. That is the shape of
// k8s.io/client-go's util/flowcontrol against k8s.io/utils/clock, where both value adapters composed the same class
// name and the package did not build (CS0102, CS0579, CS0111, CS8646).
package main

import (
	"fmt"

	clk "ValueAdapterIfaceNameCollisionLib"
)

// Clock embeds the foreign PassiveClock and shares its simple name with the foreign Clock.
type Clock interface {
	clk.PassiveClock
	Sleep(d int)
}

var _ Clock = (*clk.RealClock)(nil)

type Backoff struct {
	Clock clk.Clock
}

func newBackoff(c clk.Clock) *Backoff { return &Backoff{Clock: c} }

func main() {
	real := clk.RealClock{Base: 42}

	var local Clock = real
	b := newBackoff(real)
	var passive clk.PassiveClock = real

	local.Sleep(1)
	b.Clock.Sleep(1)

	// Value semantics: each interface holds its own copy.
	real.Base = 7

	fmt.Println("local:", local.Now(), local.Since(40))
	fmt.Println("foreign:", b.Clock.Now(), b.Clock.Since(2))
	fmt.Println("passive:", passive.Now(), real.Now())

	_, localIsForeign := local.(clk.Clock)
	_, foreignIsLocal := b.Clock.(Clock)
	fmt.Println("cross-asserts:", localIsForeign, foreignIsLocal)

	back, ok := local.(clk.RealClock)
	fmt.Println("back:", back.Base, ok)
}
