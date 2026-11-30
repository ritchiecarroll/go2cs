// Conversion into a type defined over ANOTHER package's named type (logrus' hooks/slog:
// `type Level logrus.Level; var _ slog.Leveler = Level(0)`).
//
// Such a type wraps the base's BASIC underlying (`/*num:uint32*/`), as a same-package base does, so a
// constant or a basic value converts into it in one cast, `((Level)0)`, and a conversion between it
// and levellib.Level hops through the underlying. (It once wrapped the named base, which forced a hop
// through levellib.Level here.) The stdlib carries the shape in windows registry's `type Key
// syscall.Handle`, flag's `type durationValue time.Duration` and go/types' `type atPos token.Pos`.
package main

import (
	"fmt"
	"time"

	"ForeignDefinedConversion/levellib"
)

// Level is written over another package's named integer.
type Level levellib.Level

func (l Level) String() string { return fmt.Sprintf("Level(%d)", uint32(levellib.Level(l))) }

// Dur is written over a standard-library named integer.
type Dur time.Duration

// A package-level conversion of a constant, logrus' exact shape.
var _ fmt.Stringer = Level(0)

func main() {
	fmt.Println(Level(0), Level(3))

	var u uint32 = 5
	fmt.Println(Level(u))

	n := 7
	fmt.Println(Level(n), Level(n+1))

	fmt.Println(time.Duration(Dur(5)), time.Duration(Dur(2)*Dur(time.Second)))

	fmt.Println(levellib.Level(Level(4)).Double())
}
