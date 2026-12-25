package system

type Console struct{ Lines []string }
func (c *Console) WriteLine(s string) { c.Lines = append(c.Lines, s) }
type String string
type Object struct{ Type string }
func Action(f func()) { f() }
var Int32 = 32
