// ValueAdapterIfaceNameCollisionLib is the library half of the value-adapter interface-name collision guard. It
// mirrors k8s.io/utils/clock: a PassiveClock, a Clock that embeds it, a WithTicker that embeds Clock, and a
// value-receiver RealClock whose only cast in its own package is to the WIDER WithTicker, so this package carries no
// value record for RealClock against Clock and a consumer that converts to Clock records the pair itself.
package ValueAdapterIfaceNameCollisionLib

type PassiveClock interface {
	Now() int
	Since(ts int) int
}

type Clock interface {
	PassiveClock
	Sleep(d int)
}

type WithTicker interface {
	Clock
	Tick(d int) int
}

type RealClock struct{ Base int }

func (c RealClock) Now() int         { return c.Base }
func (c RealClock) Since(ts int) int { return c.Base - ts }
func (RealClock) Sleep(d int)        {}
func (RealClock) Tick(d int) int     { return d * 2 }

// Record meets main's own Recorder and its event.Recorder: the second colliding group, whose foreign interface
// lives in a package named for a C# keyword.
func (c RealClock) Record() int { return c.Base + 1 }

var _ = WithTicker(RealClock{})
