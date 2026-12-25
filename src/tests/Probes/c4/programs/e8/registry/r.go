package registry

import cache0 "example.com/e8/cache"

type cache = cache0.Config

type Node struct{ *cache }

func Make() cache    { return cache0.Config{3} }
func MakeN() Node { c := Make(); return Node{&c} }
