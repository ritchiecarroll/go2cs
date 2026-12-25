package lib

func V() any { return struct{ X, Y int }{1, 2} }
func P() any { return &struct{ X, Y int }{1, 2} }
func S() any { return []struct{ X, Y int }{{1, 2}} }
func M() any { return map[string]struct{ X, Y int }{"a": {1, 2}} }
func C() any { return make(chan struct{ X, Y int }, 1) }
func F() any { return func(struct{ X, Y int }) {} }
