package main

type Deep struct{ v int }

func (d Deep) Get() int { return d.v }
