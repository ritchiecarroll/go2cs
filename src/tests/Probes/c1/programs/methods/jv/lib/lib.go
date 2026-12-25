package lib

type Item struct{ N int }
type Arr [2]Item
type Ptrs [2]*Item
type Sl []Item
type Mp map[string]Item
type Mk map[Item]int
type Ch chan Item
type Fn func(Item) Item
type Grid [2][3]Item
type Nest []map[Item][]*Item
type Ints [2]int
type Of [2]Arr
