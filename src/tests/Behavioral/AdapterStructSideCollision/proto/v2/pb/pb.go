// Package pb mirrors one generation of a protobuf package that a newer generation ships beside it
// under the same package name (github.com/google/s2a-go's internal/proto/common_go_proto and
// internal/proto/v2/common_go_proto).
package pb

import "fmt"

// Identity holds a oneof the way protoc-gen-go generates it: an unexported interface field whose
// wrappers implement it by pointer.
type Identity struct {
	IdentityOneof isIdentity_IdentityOneof
}

type isIdentity_IdentityOneof interface {
	isIdentity_IdentityOneof()
}

type Identity_Uid struct {
	Uid string
}

func (*Identity_Uid) isIdentity_IdentityOneof() {}

// Describe reads the oneof back through this generation's own interface.
func (x *Identity) Describe() string {
	if u, ok := x.IdentityOneof.(*Identity_Uid); ok {
		return "v2 uid " + u.Uid
	}

	return "v2 none"
}

// Kind converts BY VALUE to an interface another package declares.
type Kind uint8

func (k Kind) Show() string { return fmt.Sprintf("v2 kind %d", uint8(k)) }
