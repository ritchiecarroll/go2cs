package lib

type hid interface{ Hid() string }

type H struct{}

func (H) Hid() string { return "hid" }

// X embeds lib's own unexported interface.
type X struct{ hid }

func NewX() X { return X{H{}} }

type E struct{}

func (E) Error() string { return "E" }

// B embeds the predeclared error.
type B struct{ error }

func NewB() B { return B{E{}} }

type Namer interface{ Name() string }

type N struct{}

func (N) Name() string { return "N" }

type mid struct{ Namer }

// Box reaches an exported interface through a hidden struct.
type Box struct{ mid }

func NewBox() Box { return Box{mid{N{}}} }
