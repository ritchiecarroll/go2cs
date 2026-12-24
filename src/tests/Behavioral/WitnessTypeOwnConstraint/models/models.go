package models

// Branch is an element type that lib's lists hold: neither lib's own nor its caller's.
type Branch struct{ Name string }

func (b *Branch) ID() string { return "branch " + b.Name }

// Tag is one held by value.
type Tag struct{ Name string }

func (t Tag) ID() string { return "tag " + t.Name }
