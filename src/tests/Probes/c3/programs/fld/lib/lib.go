package lib

type Namer interface{ Name() string }

type Base struct{ S string }

func (b Base) Name() string { return "base " + b.S }

type PBase struct{ S string }

func (b *PBase) Name() string { return "pbase " + b.S }

// Holder has a method of its own and an ordinary field named as its interface type.
type Holder struct{ Namer Namer }

func (h Holder) Name() string { return "holder" }

type PHolder struct{ Namer Namer }

func (h *PHolder) Name() string { return "pholder" }
