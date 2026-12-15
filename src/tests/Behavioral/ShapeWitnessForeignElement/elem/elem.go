// Package elem declares elements that shape does not import.
package elem

import "ShapeWitnessForeignElement/shape"

// Item satisfies shape.Named through its pointer.
type Item struct{ N string }

func (i *Item) Name() string { return "item:" + i.N }

func (i *Item) Rename(s string) shape.Named { i.N += s; return i }

// Tag satisfies shape.Named as a value.
type Tag string

func (t Tag) Name() string { return "tag:" + string(t) }

func (t Tag) Rename(s string) shape.Named { return t + Tag(s) }

// Num satisfies shape.Getter[int] as a value.
type Num int

func (n Num) Get() int { return int(n) * 2 }
