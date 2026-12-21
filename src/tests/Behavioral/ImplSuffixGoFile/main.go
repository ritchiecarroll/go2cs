package main

import "fmt"

// A Go file whose name ends in _impl (table_impl.go) used to convert to table_impl.cs, the
// hand-own companion name space: go2cs-gen skipped every type declared there, so the table's
// constructors, the named types' conversions and enc's method host were all missing (zap's
// zapcore/json_encoder_impl_test.go: 117 errors). It now converts to table_Δimpl.cs.
func main() {
	run()
	fmt.Println(int(three), string(ASCII("ok")), counts(4)+three)
}
