package main

type point struct{ x int }

func (p *point) Move(d int) { p.x += d }

func (p *point) Reset() { p.x = 0 }

func (p *point) Show() int { return p.x }

type outer struct{ *point }

type twoPtr struct{ *outer }

func groupArg(o outer) { defer o.Move(7) }

func groupNullary(o outer) { defer o.Reset() }

func groupPointer(op *outer) { defer op.Move(2) }

func groupGo(o outer) { go o.Reset() }

func resultPointer(op *outer) { defer op.Show() }

func resultElement(os []outer) { defer os[0].Show() }

func resultTwoPointers(t twoPtr) { defer t.Show() }

func resultGo(op *outer) { go op.Show() }

func main() {}
