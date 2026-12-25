package mid

import "example.com/gd/store"

type M struct{ N int }

func (M) Get(w store.W) store.T { return store.T{} }
