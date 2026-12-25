package lib

type Decoder interface{ Decode() string }
type a0 struct{ s string }

func (a0) Decode() string { return "far" }

type a1 struct{ a0 }
type a2 struct{ a1 }
type a3 struct{ a2 }
type Far struct{ a3 }
type b0 struct{}

func (b0) Decode() string { return "near" }

type b1 struct{ b0 }
type Near struct{ b1 }
type c0 struct{ s string }

func (c0) Decode() string { return "shallow" }

type Shallow struct{ c0 }
