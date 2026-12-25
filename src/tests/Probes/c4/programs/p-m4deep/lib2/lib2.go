package lib2

type z0 struct{}

func (z0) Decode() string { return "z" }

type z1 struct{ z0 }
type z2 struct{ z1 }
type Z struct{ z2 }
