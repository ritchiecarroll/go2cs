package main

func (o Ord[U]) Below(t U) bool { return o.v.Less(t) }

func (o *Ord[T]) Set(t T) { o.v = t }
