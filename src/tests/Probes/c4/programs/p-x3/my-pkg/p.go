package mypkg

type Action int
const ( Start Action = iota; Stop )
func (a Action) String() string { return [...]string{"start", "stop"}[a] }
var Hook = map[Action]string{Stop: "s"}
