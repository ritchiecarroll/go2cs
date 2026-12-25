// typelib supplies named types of ANOTHER package, one per reflect kind, each implementing the importing
// package's interface: by value, and one by pointer.
package typelib

// Count is a named int.
type Count int

// Name implements the importing package's interface by value.
func (c Count) Name() string { return "count" }

// Size is a named uint.
type Size uint

// Name implements the importing package's interface by value.
func (s Size) Name() string { return "size" }

// Ratio is a named float64.
type Ratio float64

// Name implements the importing package's interface by value.
func (r Ratio) Name() string { return "ratio" }

// Flag is a named bool.
type Flag bool

// Name implements the importing package's interface by value.
func (f Flag) Name() string { return "flag" }

// Label is a named string.
type Label string

// Name implements the importing package's interface by value.
func (l Label) Name() string { return "label" }

// Phase is a named complex128.
type Phase complex128

// Name implements the importing package's interface by value.
func (p Phase) Name() string { return "phase" }

// List is a named slice.
type List []int

// Name implements the importing package's interface by value.
func (l List) Name() string { return "list" }

// Trio is a named array.
type Trio [3]int

// Name implements the importing package's interface by value.
func (t Trio) Name() string { return "trio" }

// Dict is a named map.
type Dict map[string]int

// Name implements the importing package's interface by value.
func (d Dict) Name() string { return "dict" }

// Pipe is a named channel.
type Pipe chan int

// Name implements the importing package's interface by value.
func (p Pipe) Name() string { return "pipe" }

// Step is a named func.
type Step func(int) int

// Name implements the importing package's interface by value.
func (s Step) Name() string { return "step" }

// Mark is a struct, the control: the shape Value.Field already covers.
type Mark struct {
	Tag string
}

// Name implements the importing package's interface by value.
func (m Mark) Name() string { return "mark" }

// Box is a struct that implements the interface by POINTER.
type Box struct {
	Tag string
}

// Name implements the importing package's interface by pointer.
func (b *Box) Name() string { return "box" }

// NewList constructs a List.
func NewList() List { return List{1, 2, 3} }

// NewTrio constructs a Trio.
func NewTrio() Trio { return Trio{4, 5, 6} }

// NewDict constructs a Dict.
func NewDict() Dict { return Dict{"a": 1, "b": 2} }

// NewPipe constructs a Pipe that holds two values.
func NewPipe() Pipe {
	p := make(Pipe, 4)
	p <- 8
	p <- 9
	return p
}

// NewStep constructs a Step.
func NewStep() Step {
	return func(x int) int { return x + 1 }
}

// NewMark constructs a Mark.
func NewMark() Mark { return Mark{Tag: "x"} }

// NewBox constructs a Box, by pointer.
func NewBox() *Box { return &Box{Tag: "y"} }

// The E types below repeat the kinds above and ALSO implement error, so the error carrier is read apart from
// the types whose %v goes through reflect.

// CountE is a named type that implements error by value.
type CountE int

// Name implements the importing package's interface by value.
func (x CountE) Name() string { return "count" }

// Error implements the error interface by value.
func (x CountE) Error() string { return "count error" }

// SizeE is a named type that implements error by value.
type SizeE uint

// Name implements the importing package's interface by value.
func (x SizeE) Name() string { return "size" }

// Error implements the error interface by value.
func (x SizeE) Error() string { return "size error" }

// RatioE is a named type that implements error by value.
type RatioE float64

// Name implements the importing package's interface by value.
func (x RatioE) Name() string { return "ratio" }

// Error implements the error interface by value.
func (x RatioE) Error() string { return "ratio error" }

// FlagE is a named type that implements error by value.
type FlagE bool

// Name implements the importing package's interface by value.
func (x FlagE) Name() string { return "flag" }

// Error implements the error interface by value.
func (x FlagE) Error() string { return "flag error" }

// LabelE is a named type that implements error by value.
type LabelE string

// Name implements the importing package's interface by value.
func (x LabelE) Name() string { return "label" }

// Error implements the error interface by value.
func (x LabelE) Error() string { return "label error" }

// PhaseE is a named type that implements error by value.
type PhaseE complex128

// Name implements the importing package's interface by value.
func (x PhaseE) Name() string { return "phase" }

// Error implements the error interface by value.
func (x PhaseE) Error() string { return "phase error" }

// ListE is a named type that implements error by value.
type ListE []int

// Name implements the importing package's interface by value.
func (x ListE) Name() string { return "list" }

// Error implements the error interface by value.
func (x ListE) Error() string { return "list error" }

// TrioE is a named type that implements error by value.
type TrioE [3]int

// Name implements the importing package's interface by value.
func (x TrioE) Name() string { return "trio" }

// Error implements the error interface by value.
func (x TrioE) Error() string { return "trio error" }

// DictE is a named type that implements error by value.
type DictE map[string]int

// Name implements the importing package's interface by value.
func (x DictE) Name() string { return "dict" }

// Error implements the error interface by value.
func (x DictE) Error() string { return "dict error" }

// PipeE is a named type that implements error by value.
type PipeE chan int

// Name implements the importing package's interface by value.
func (x PipeE) Name() string { return "pipe" }

// Error implements the error interface by value.
func (x PipeE) Error() string { return "pipe error" }

// StepE is a named type that implements error by value.
type StepE func(int) int

// Name implements the importing package's interface by value.
func (x StepE) Name() string { return "step" }

// Error implements the error interface by value.
func (x StepE) Error() string { return "step error" }

// MarkE is a named type that implements error by value.
type MarkE struct {
	Tag string
}

// Name implements the importing package's interface by value.
func (x MarkE) Name() string { return "mark" }

// Error implements the error interface by value.
func (x MarkE) Error() string { return "mark error" }

// BoxE is a struct that implements error by POINTER.
type BoxE struct {
	Tag string
}

// Name implements the importing package's interface by pointer.
func (b *BoxE) Name() string { return "box" }

// Error implements the error interface by pointer.
func (b *BoxE) Error() string { return "box error" }

// NewListE constructs a ListE.
func NewListE() ListE { return ListE{1, 2, 3} }

// NewTrioE constructs a TrioE.
func NewTrioE() TrioE { return TrioE{4, 5, 6} }

// NewDictE constructs a DictE.
func NewDictE() DictE { return DictE{"a": 1, "b": 2} }

// NewPipeE constructs a PipeE that holds two values.
func NewPipeE() PipeE {
	p := make(PipeE, 4)
	p <- 8
	p <- 9
	return p
}

// NewStepE constructs a StepE.
func NewStepE() StepE {
	return func(x int) int { return x + 1 }
}

// NewMarkE constructs a MarkE.
func NewMarkE() MarkE { return MarkE{Tag: "x"} }

// NewBoxE constructs a BoxE, by pointer.
func NewBoxE() *BoxE { return &BoxE{Tag: "y"} }
