package fieldlib

import "fmt"

// fxamacker/cbor's shape: a struct type named field, embedded by value in two others. Inside a C# 14 property
// accessor a bare `field` is the contextual backing-field keyword, so a promoted accessor reaching through the
// embed must name the member, not the keyword.
type field struct {
	name      string
	nameAsInt int64
	idx       []int
}

type EncodingField struct {
	field
	cborName []byte
}

type DecodingField struct {
	field
	typInfo *int
}

func NewEncoding(n string) *EncodingField {
	return &EncodingField{field: field{name: n, nameAsInt: 7, idx: []int{1}}, cborName: []byte("!")}
}

func (e *EncodingField) Describe() string {
	e.idx = append(e.idx, 2)
	return fmt.Sprint(e.name, string(e.cborName), e.nameAsInt, e.idx)
}

func NewDecoding(n string) DecodingField { return DecodingField{field: field{name: n}} }

func (d DecodingField) Name() string { return d.name }
