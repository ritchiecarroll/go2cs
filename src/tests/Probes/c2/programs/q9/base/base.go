package base

type B struct{ Msg string }

func (b *B) Error() string { return "b:" + b.Msg }

func (b *B) Code() int { return len(b.Msg) }
