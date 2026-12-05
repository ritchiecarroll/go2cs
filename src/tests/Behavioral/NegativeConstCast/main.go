// NegativeConstCast guards beyond-int32 integer constants that need an unchecked cast. A NEGATIVE one was emitted as
// `unchecked((nint)-9223372036854775808)`, which C# refuses (CS0075: a cast of a negative value needs parentheses):
// json-iterator's `const minInt = -maxInt - 1` (extra/fuzzy_decoder.go), package-level and local. A constant of a
// NAMED type over int got no cast at all, so its long literal had no conversion to the wrapper (CS0266), positive or
// negative. Siblings that always built stay in: int64/int32 minimums, a named int64, a negative float, arguments.
package main

import "fmt"

const maxInt = int(^uint(0) >> 1)

const minInt = -maxInt - 1

const minInt64 = int64(-1 << 63)

const minInt32 = int32(-1 << 31)

const negSmall = -7

type Big int64

const minBig Big = -1 << 63

type Native int

const minNative = Native(-maxInt - 1)

const negNative Native = -3

const bigNative Native = 1 << 40

const negF = -1.5e300

func use(n int) int { return n }

func useBig(b Big) Big { return b }

func main() {
	const localMin = -maxInt - 1

	fmt.Println(minInt, minInt64, minInt32, negSmall, minBig, minNative, negNative, bigNative, negF, localMin)
	fmt.Println(use(minInt), use(-maxInt-1), int64(minInt), useBig(minBig), useBig(-1<<63), Native(-maxInt-1))
}
