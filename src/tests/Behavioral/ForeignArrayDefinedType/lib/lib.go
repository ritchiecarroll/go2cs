package lib

type Item struct{ N int }

type Arr [2]Item
type Ptrs [2]*Item
type Grid [2][3]Item
type Of [2]Arr
type Maps [2]map[Item][]*Item
type Funcs [2]func(Item) Item
type Ints [2]int
type Pair[T any] [2]T
type Deep Arr

// The method of Arr is not one of a type defined over it.
func (a Arr) Sum() int { return a[0].N + a[1].N }

// Needy has a zero value that is not all zero bits in C#: an array of its own.
type Needy struct{ B [2]int }
type Needies [2]Needy

type Items []Item
