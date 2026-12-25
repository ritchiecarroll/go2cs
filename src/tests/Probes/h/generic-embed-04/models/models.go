package models

type Item struct{ Name string }

func (i *Item) ID() string { return i.Name }
