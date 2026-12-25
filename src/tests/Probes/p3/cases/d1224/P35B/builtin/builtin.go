package builtin

type Tool struct{ ID int }

func (t Tool) Name() string { return "tool" }
func (t *Tool) Grow()       { t.ID += 10 }
