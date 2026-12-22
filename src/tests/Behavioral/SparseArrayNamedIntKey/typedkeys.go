package main

import (
	"fmt"
	"os"
)

// grpclog's severity table (google.golang.org/grpc grpclog/internal): keys that are constants of Go's own int
// type, not a defined one. C# types such a constant nint, which narrows to the SparseArray's int indexer no
// more than a defined type over int does (CS1503 x4), so it takes the same cast.
const (
	infoLog int = iota
	warningLog
	errorLog
	fatalLog
)

var severityName = []string{
	infoLog:    "INFO",
	warningLog: "WARNING",
	errorLog:   "ERROR",
	fatalLog:   "FATAL",
}

// Every other typed basic key kind, beside one that widens (int32) and an untyped key, both left uncast.
const (
	k64  int64   = 1
	kU   uint    = 2
	kU32 uint32  = 3
	kU64 uint64  = 4
	kPtr uintptr = 5
	kI32 int32   = 6
	kUnt         = 7
)

var basicKinds = [...]string{k64: "int64", kU: "uint", kU32: "uint32", kU64: "uint64", kPtr: "uintptr", kI32: "int32", kUnt: "untyped", 0: "zero"}

// A composite key over typed constants.
var composite = []string{errorLog + 1: "past error", infoLog: "info"}

// Keys built by a conversion, by a builtin and by another package's typed constant (os.O_RDWR is 2 on every
// target), and one already in parentheses.
var lenSource [3]int

var shapedKeys = []string{int(9): "conv", len(lenSource) + 10: "builtin", os.O_RDWR: "pkg", (warningLog + 3): "paren"}

func typedKeysArm() {
	fmt.Println(severityName, len(severityName))
	fmt.Println(basicKinds, len(basicKinds))
	fmt.Println(composite, len(composite), composite[fatalLog])
	for i, name := range shapedKeys {
		if name != "" {
			fmt.Print(i, "=", name, " ")
		}
	}
	fmt.Println(len(shapedKeys))
	localKeysArm()
}

// The same table keyed by constants declared inside the function. An untyped one that is only ever used as an int is a
// C# `const nint` there, where the package-level kUnt above is an UntypedInt, so it needs the cast the typed keys take.
// A map key takes none, and neither does a constant with uses of several types, which stays an UntypedInt.
func localKeysArm() {
	const (
		low = iota
		mid
		high
	)
	names := []string{low: "low", mid: "mid", high: "high"}
	fmt.Println(names, len(names), names[mid])

	const first, last = 0, 3
	fmt.Println([4]int{first: 5, last: 7}, [...]string{last: "last"}, [][]int{{first: 1}, {last: 4}}, map[int]string{last: "m"})

	const typed int = 1
	const shared = 2
	fmt.Println([]any{typed: "any", shared: 1.5}, []error{typed: nil, shared: nil}, []int{shared + 1: 6}, float64(shared)/4)
}
