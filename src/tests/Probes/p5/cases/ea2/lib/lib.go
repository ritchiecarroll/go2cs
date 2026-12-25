package lib

type F func() int

func (F) Name() string { return "F" }

type S struct{}

func (S) Name() string { return "S" }

func (S) Size() int { return 1 }
