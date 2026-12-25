package lib

type Inner struct{ Info string }

type A14 struct {
	Inner
	Seq int
}

// MD has a method Info over the promoted field Info.
type MD A14

func (v MD) Info() string { return "lib-method:" + v.Inner.Info }

func NewMD(s string) MD { return MD{Inner{s}, 1} }
