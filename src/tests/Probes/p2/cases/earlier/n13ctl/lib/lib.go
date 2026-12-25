package lib

type Tally struct{ N int }

func (t *Tally) Add() { t.N++ }

type cell struct{ Tally }

type Row struct{ *cell }

func NewRow() *Row { return &Row{&cell{}} }

type Spot struct{ N int }

func (s *Spot) Nudge() { s.N++ }

type Frame struct{ Spot }

type rim struct{ *Frame }

// Panel is a VALUE outer: Panel -> rim -> *Frame -> Spot.
type Panel struct{ rim }
