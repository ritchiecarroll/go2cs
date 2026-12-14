// Package clock sits at the ROOT of a module whose path has no "/" and is named unlike it: module
// RootPackageNameLib, package clock. A consumer's GoImplement record spelled the type through the import
// path alone (RootPackageNameLib_package.RealClock) while the package declares RootPackageNameLib.clock_package
// (CS0246), the shape `go mod init myapp` gives any library kept at the root of a local module.
package clock

// RealClock satisfies a consumer's interface by value; Ticker by pointer.
type RealClock struct {
	Base int
}

func (c RealClock) Now() int { return c.Base }

func (c RealClock) Since(t int) int { return c.Base - t }

type Ticker struct {
	n int
}

func (t *Ticker) Tick() int {
	t.n++
	return t.n
}

// Zone is referenced as a type from the consumer, outside any interface conversion.
type Zone struct {
	Name   string
	Offset int
}
