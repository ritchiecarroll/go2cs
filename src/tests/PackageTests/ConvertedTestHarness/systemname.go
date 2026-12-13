package convertedtestharness

// Decimal shares its name with System.Decimal. Production never names it in a composite type: only the white-box
// test does (systemname_test.go), the shape shopspring/decimal's decimal_bench_test.go declares with
// `type DecimalSlice []Decimal`. The test file's class reaches it through a using, beside the converted project's
// `global using System;`.
type Decimal struct {
	units int
}

// Units returns the value in hundredths.
func (d Decimal) Units() int {
	return d.units
}

// Index and Range share their names with System.Index and System.Range: a named slice and a named map that the
// white-box test wraps in plain defined types.
type Index []int

type Range map[int]int
