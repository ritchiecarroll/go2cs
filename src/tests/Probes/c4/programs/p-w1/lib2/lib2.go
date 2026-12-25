package lib2

type z0 struct{ s string }

func (z0) Decode() string { return "z" }

type z1 struct{ z0 }
type z2 struct{ z1 }
type z3 struct{ z2 }

// Z has Decode four fields down.
type Z struct{ z3 }
