package lib2

type U0 struct{ ID, V int }
type d1 struct{ ID, V int }
type d2 struct{ d1 }
type D3 struct{ d2 }
type D4 struct{ D3 }
