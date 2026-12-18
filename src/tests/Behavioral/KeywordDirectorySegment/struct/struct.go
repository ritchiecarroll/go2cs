// Package structpb lives in a directory named struct, a keyword in both Go and C#, as
// github.com/golang/protobuf/ptypes/struct does. Its name differs from the directory, so the directory stays a
// namespace segment of its own, and that segment must be escaped: namespace KeywordDirectorySegment.@struct.
package structpb

// Value holds one number.
type Value struct {
	Number float64
}

// NewValue makes a value.
func NewValue(n float64) *Value { return &Value{Number: n} }

// String renders the value.
func (v *Value) String() string { return "value" }
