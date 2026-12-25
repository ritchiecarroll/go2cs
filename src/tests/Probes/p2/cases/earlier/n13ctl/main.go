package main

import "example/ctl/lib"

type r struct{ *lib.Row }

type pv struct{ lib.Panel }

type pt struct{ *point }

type point struct{ x int }

func (p *point) Move() { p.x++ }

func main() {
	x := r{lib.NewRow()}
	defer x.Add() // refused
	go x.Add()    // refused
	f := x.Add    // refused + mvvalue
	_ = f
	v := pv{}
	defer v.Nudge() // foreign1
	o := pt{&point{}}
	g := o.Move // mvvalue
	_ = g
	o.Move() // call: none
}
