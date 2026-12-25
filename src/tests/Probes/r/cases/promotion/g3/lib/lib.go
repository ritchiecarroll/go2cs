package lib

type Fields struct{ Decode int }
type Over Fields
type hidden struct{ Decode int }
type OverHidden hidden
type Below struct{ Fields }
type OverBelow Below
type Decoder interface{ Decode() string }
