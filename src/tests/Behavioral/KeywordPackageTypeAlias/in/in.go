package in

type A = struct {
	X int
	S []string
}

type B = struct{ Y int }

type C struct{ Z B }

func Mk() A { return A{X: 1} }

func Of(b B) C { return C{b} }
