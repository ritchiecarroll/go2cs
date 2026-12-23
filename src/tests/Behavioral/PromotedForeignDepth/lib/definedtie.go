package lib

// Other has a second Decode for Twin to tie with.
type Other struct{ n int }

func (Other) Decode() string { return "other" }
func (Other) Only() string   { return "only" }

type Twin struct {
	Direct
	Other
}

// DefinedTie has Twin's fields and none of its methods: Decode is tied, Only is promoted.
type DefinedTie Twin

// DefinedTieAgain is defined over a defined type.
type DefinedTieAgain DefinedTie

// DefinedMethod declares the name its fields tie for.
type DefinedMethod Twin

func (DefinedMethod) Decode() string { return "defined" }

type ifaceTie struct {
	Direct
	Decoder
}

// DefinedIfaceTie's tie is between a struct and an interface, and its struct is not exported.
type DefinedIfaceTie ifaceTie

// DefinedOne has one Decode, one level down.
type DefinedOne Mid

// DefinedPointers ties through pointer embeds.
type pointers struct {
	*Direct
	*Other
}
type DefinedPointers pointers

// Holder has Other's Decode one level down.
type Holder struct{ Other }

type twinOf[T any] struct {
	Direct
	Other
	V T
}

// DefinedGeneric is defined over an instantiation.
type DefinedGeneric twinOf[int]

// Named has a FIELD Decode, and DefinedFields the same field as its own.
type Named struct{ Decode int }
type DefinedFields Named
type named struct{ Decode int }
type DefinedHidden named
type overNamed struct{ Named }

// DefinedBelow promotes the field from one level down.
type DefinedBelow overNamed
