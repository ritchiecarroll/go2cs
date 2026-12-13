package main

import (
	"fmt"

	"ValueAdapterNameCollision/clock"
)

// A value adapter class is named "<struct>ᴠ<ifaceSimple>", with the struct package-qualified when it
// is foreign, and the interface side composed from its bare simple name. One foreign struct converted
// by value to TWO interfaces sharing a simple name therefore produced ONE class name twice: CS0102 for
// the class, CS0111 per member and CS8646. k8s.io/client-go's flowcontrol is the real case: its own
// Clock embeds clock.PassiveClock, and clock.RealClock{} is converted to both its Clock and the
// foreign clock.Clock. The pointer form has the collision-conditional name rule
// (AdapterNameInterfaceCollision); this row is the value form.
type Clock interface {
	clock.Clock
	Sleep(int) int
}

// viaForeign takes the FOREIGN interface.
func viaForeign(c clock.Clock) int {
	return c.Now()
}

// viaLocal takes the local interface of the same simple name, and calls the member that tells the
// two apart, so the adapters cannot be conflated at run time either.
func viaLocal(c Clock) string {
	return fmt.Sprintf("%d|%d", c.Now(), c.Sleep(5))
}

func main() {
	r := clock.Real{Base: 10}
	fmt.Println(viaLocal(r))
	fmt.Println(viaForeign(r))

	// Stored in variables of both interface types, then read back.
	var local Clock = clock.Real{Base: 20}
	var foreign clock.Clock = clock.Real{Base: 30}
	fmt.Println(local.Now(), local.Sleep(2), foreign.Now())

	// The local value also satisfies the foreign interface.
	fmt.Println(viaForeign(local))
}
