// Aliases declared in a second package over the first one's types.
package mid

import "wa1/lib"

type More interface {
	lib.Both
	Name() string
}

type MAl[S lib.Labeler] = lib.Holder[S]
type MAl2[S lib.Labeler] = lib.Alias[S]
type MTag[S lib.Labeler] = lib.Pair[S, lib.Tag]
type MBoth[S lib.Both] = lib.Holder[S]
type MSl[S lib.Labeler] = []*lib.Holder[S]

func Via[S lib.Both](x S) any     { return &MAl[S]{Items: []S{x}} }
func Via2[S lib.Both](x S) any    { return &MAl2[S]{Items: []S{x}} }
func ViaT[S lib.Both](x S) any    { return MTag[S]{x, "m"} }
func ViaL[S lib.Both](x S) any    { return &lib.Alias[S]{Items: []S{x}} }
func ViaMB[S More](x S) *MBoth[S] { return &MBoth[S]{Items: []S{x}} }
func ViaSl[S More](x S) any       { return MSl[S]{{Items: []S{x}}} }
func Thru[S More](x S) any        { return lib.ViaAlias(x) }
