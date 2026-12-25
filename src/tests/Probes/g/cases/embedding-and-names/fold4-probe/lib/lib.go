package lib

type hidden struct{ Elem int; elem int }
type Hold struct{ hidden }
type deeper struct{ hidden }
type Hold2 struct{ deeper }
