package lib

// Make is exported from a package another imports, and the package itself passes it an array.
func Make[V any](n int) []V { return make([]V, n) }

func Arr[V any]() [2]V { var a [2]V; return a }

func inner[V any](n int) []V { return make([]V, n) }

func Own() ([][2]int, [][2]int, [2][2]int) { return Make[[2]int](1), inner[[2]int](1), Arr[[2]int]() }

func Through[V any](n int) []V { return inner[V](n) }
