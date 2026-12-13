package clock

// Clock is the sub-library's interface. Its simple name is the same as main's local Clock.
type Clock interface {
	Now() int
}

// Real has VALUE methods, so main converts a Real value to an interface through a value
// adapter minted in main's own assembly.
type Real struct {
	Base int
}

func (r Real) Now() int { return r.Base + 1 }

func (r Real) Sleep(d int) int { return r.Base + d }

// WithSleep embeds Clock, and Real is asserted against it here. The record for WithSleep covers
// Clock through C# interface inheritance, so the sub-library keeps no Real -> Clock record of its
// own, and main mints its own value adapter for clock.Clock (k8s.io/utils/clock's RealClock and
// WithTicker have this shape).
type WithSleep interface {
	Clock
	Sleep(d int) int
}

var _ = WithSleep(Real{})
