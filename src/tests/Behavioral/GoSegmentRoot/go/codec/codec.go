// Package codec sits under a directory named go, as github.com/json-iterator/go does, so its namespace carries a
// `go` element: go.GoSegmentRoot.go. It imports math and math/big, so its big alias is root-qualified
// (`go.math.big_package`), and a bare leading `go` there binds to go.GoSegmentRoot.go instead of the root.
package codec

import (
	"math"
	"math/big"
)

// Scale multiplies n by 2^k exactly and reports whether it still fits a float64.
func Scale(n int64, k uint) (string, bool) {
	v := new(big.Int).Lsh(big.NewInt(n), k)
	f, _ := new(big.Float).SetInt(v).Float64()

	return v.String(), !math.IsInf(f, 0)
}
