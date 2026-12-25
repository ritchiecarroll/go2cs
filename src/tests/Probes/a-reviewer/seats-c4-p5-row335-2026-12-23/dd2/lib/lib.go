package lib

type hid interface{ Hid() string }

type H struct{}

func (H) Hid() string { return "hid" }

type X struct{ hid }

func NewX() X { return X{H{}} }

type Y struct{ X }

func NewY() Y { return Y{NewX()} }

type E struct{}

func (E) Error() string { return "E" }

type B struct{ error }

func NewB() B { return B{E{}} }

type inner struct{ hid }

// Z reaches the unexported interface through an unexported struct.
type Z struct{ inner }

func NewZ() Z { return Z{inner{H{}}} }

// DX is lib's own defined type over X.
type DX X
