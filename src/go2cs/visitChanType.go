// visitChanType.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// Handles channel types in context of a TypeSpec
func (v *Visitor) visitChanType(chanType *ast.ChanType, identType types.Type, name string) {
	v.emitDefinedChanType(v.info.TypeOf(chanType.Value), identType, name)
}

// emitDefinedChanType declares a defined channel type from its element's go/types type, so a defined type over ANOTHER
// package's channel alias (`type C lib.CH` with `CH = chan T`, which has no *ast.ChanType here) takes the same
// declaration (emitDefinedOverAliasTarget).
func (v *Visitor) emitDefinedChanType(elemGoType types.Type, identType types.Type, name string) {
	// A defined channel type — `type closeWaiter chan struct{}` (net/http's h2 bundle) — emits
	// the `[GoType("chan T")] partial struct` forward declaration whose Channel template
	// go2cs-gen implements (the wrapper holds a `channel<T>` and forwards its send/receive/
	// select surface). The old stub emitted only a comment, leaving the type undeclared
	// (CS0246). The descriptor is direction-agnostic: golib's `channel<T>` does not model
	// `<-chan`/`chan<-` restrictions, so a directional named type wraps the same surface.
	elemType := convertToCSTypeName(v.getAliasQualifiedTypeName(elemGoType, false))
	access := v.consumePendingTypeAccess()

	// A channel type declared inside a function body cannot be a method-body statement in C#; hoist
	// it to member level (see liftLocalTypeDecl). A package-level declaration is unaffected — target
	// is v.outputBuilder and finish() is a no-op.
	preLiftName := name
	name, target, finish := v.liftLocalTypeDecl(name, identType)

	// The element was resolved ABOVE, i.e. before this declaration's own hoist registered its
	// lifted name — so a SELF-referential local type (`type C chan C`) rendered the source name,
	// which no longer exists at member level. Re-resolve through liftedTypeMap whenever a hoist
	// actually renamed the declaration; a package-level declaration never renames, so its
	// emission is unchanged.
	if name != preLiftName {
		if elemGoType != nil {
			if lifted, ok := v.liftedTypeMap[elemGoType]; ok {
				elemType = lifted
			}
		}
	}

	if !v.inFunction {
		target.WriteString(v.newline)
	}
	v.writePendingTypeDoc(target)

	// A generic defined channel (`type Pipe[T any] chan T`) declares its type parameters and their
	// constraints, as the map, array and slice shells do. A non-generic channel renders "" for both.
	typeParams, constraints := v.getGenericDefinition(identType)
	typeParams = v.liftedDeclTypeParams(identType, typeParams)

	// A lifted function-local type's Go name rides its accessibility record where one is written.
	localName, localNameRecord := v.recordedLocalName(identType, getSanitizedIdentifier(name))

	v.recordTypeAccessibility("struct", getSanitizedIdentifier(name), typeParams, access, localNameRecord+v.goTypeArgsAttr(identType)+v.definedShapeAttr(identType))
	// A DIRECTIONAL defined channel type carries its direction chain on the wrapper as TYPE-level descriptor
	// cargo (increment E3 follow-up 7e-b): the marker stays `chan T` -- go2cs-gen dispatches the Channel
	// template on that prefix -- and `[GoChanDir(...)]` beside it is what reflect's descriptor reads back,
	// so `type R <-chan T` answers ChanDir() RecvDir and ConvertibleTo refuses what Go refuses. The chain
	// walks the UNDERLYING channel (chanDirChain refuses a Named type by design); a bidirectional type
	// stamps nothing, so no existing emission moves (census: production 0 named directional channel types).
	dirAttr := ""
	chain := chanDirChain(identType.Underlying())

	if len(chain) > 0 {
		members := make([]string, len(chain))

		for i, dir := range chain {
			members[i] = goChanDirMember(dir)
		}

		dirAttr = "[GoChanDir(" + strings.Join(members, ", ") + ")] "
	}

	goTypeAttr, goTypeComment := goTypeMarker(fmt.Sprintf("chan %s", rootGoTypeDescriptor(elemType)))

	// Face-lift row 3 (docs/PLAN-marker-comment-parity.md §11): a direction on the OUTERMOST level only rides
	// the definition comment, spelled as Go spells it -- `partial struct R /*<-chan T*/;` -- in place of
	// [GoChanDir]; go2cs-gen reads it back as `chan T` and re-emits both attributes on its generated part
	// (Common.NormalizeChanDefinition). A NESTED chain has no such spelling over the C# element, and a
	// definition kept as an attribute (goTypeMarker) keeps its chain beside it, both exactly as before.
	if len(chain) == 1 && goTypeAttr == "" {
		spelling := "<-chan "

		if chain[0] == types.SendOnly {
			spelling = "chan<- "
		}

		if attr, comment := goTypeMarker(spelling + rootGoTypeDescriptor(elemType)); attr == "" {
			goTypeComment, dirAttr = comment, ""
		}
	}
	v.writeString(target, "%s%s%s%s%s%s%spartial struct %s%s%s%s;", localName, v.twinValueAttribute(identType), goTypeAttr, dirAttr, keyDimsComment(definedContainerKeyDims(identType)), definedContainerDimsComment(identType), access, getSanitizedIdentifier(name), typeParams, goTypeComment, constraints)
	v.writePendingTypeComment(target, identType)
	target.WriteString(v.newline)
	finish()
}

// namedChanElemTypeArg returns an explicit type-argument list ("<T>") for a golib channel-op
// free-function call (`ᐸꟷ(ch)`, `close(ch)`) whose operand's static type is a NAMED channel
// type: the `[GoType("chan T")]` wrapper struct reaches `channel<T>` only through a
// user-defined conversion, which C# generic inference never considers (CS0411) — naming the
// element type explicitly lets the wrapper's implicit conversion apply at the argument
// instead. A plain `chan T` operand returns "" (emission unchanged, byte-identical).
func (v *Visitor) namedChanElemTypeArg(expr ast.Expr) string {
	named, ok := types.Unalias(v.getExprType(expr)).(*types.Named)

	if !ok {
		return ""
	}

	chanType, ok := named.Underlying().(*types.Chan)

	if !ok {
		return ""
	}

	return fmt.Sprintf("<%s>", convertToCSTypeName(v.getAliasQualifiedTypeName(chanType.Elem(), false)))
}

// namedMethodModeChanMembers are the channel members named-method mode (-uco=false) spells for a send, a receive and a
// select case.
var namedMethodModeChanMembers = []string{"Send", "Sent", "Receive", "Received", "Receiving", "Sending"}

// chanOperatorSpelling reports whether a channel operation on expr spells golib's operator glyphs (ChannelLeftOp,
// ChannelRightOp) rather than the named members: always in the default operator mode, and in named-method mode for a
// named channel whose Go type declares a method named like one of the members that mode spells. go2cs-gen's wrapper
// moves such a member out of the way (an explicit IChannel<T> implementation or a Δ name), since C# would
// otherwise bind the Go method's extension in its place, while the glyph members are the wrapper's own whatever its
// method set. Decided per channel, so a select case's registration and its `when` test always agree.
func (v *Visitor) chanOperatorSpelling(expr ast.Expr) bool {
	if v.options.useChannelOperators {
		return true
	}

	// The type's own NAME claims the member too (go2cs-gen's GoMethodNames carries it; `type Receive chan int`).
	named, _ := types.Unalias(v.getExprType(expr)).(*types.Named)

	for _, member := range namedMethodModeChanMembers {
		if declaresGoMethod(v.getExprType(expr), member) || named != nil && named.Obj().Name() == member {
			return true
		}
	}

	return false
}
