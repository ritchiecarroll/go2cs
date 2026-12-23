package mid

import "go2cs/GenericValueHomeWitness/dirty"

type Index = dirty.Map[string, dirty.CloneableMap[string, int]]

func Bump(m *Index, k string) {
	m.Change(k, func(v dirty.CloneableMap[string, int]) { v["bumped"]++ })
}

var Mark dirty.Marked[dirty.Tag, int]
