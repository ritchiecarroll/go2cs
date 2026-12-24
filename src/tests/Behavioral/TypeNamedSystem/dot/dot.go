// Package dot has a type of the framework's name that another package names through a dot import.
package dot

type System struct{ N int }

func (s System) Name() string { return "dot" }
func (s *System) Up()         { s.N++ }

type Microsoft func(int) System

func (m Microsoft) Name() string { return m(1).Name() }
