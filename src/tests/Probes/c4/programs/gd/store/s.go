package store

type W struct{ N int }
type T struct{ K int }

func (T) Put(w W) {}
