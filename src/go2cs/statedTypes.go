// statedTypes.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

// The types whose Go name their C# type does not say, and the places where the converter says it. A `<-chan int`, a `chan<- int` and a
// `chan int` are one channel<nint>, and `type Any interface{}` is object. A channel's value knows its direction, but no value says that of
// the type []<-chan int, map[string]<-chan int or func(<-chan int): each is the C# type of its `chan int` twin. So golib has a descriptor
// carrier for each direction, RecvChanᴅ<T> and SendChanᴅ<T>, beside the one the converter declares for Any, and typeof(slice<RecvChanᴅ<nint>>)
// names []<-chan int. It is written where such a type goes into an interface, in an assertion and a type switch label, as the type
// argument that reflect.TypeFor reads, and in the record of a struct field and of a defined type.

package main

import (
	"fmt"
	"go/ast"
	"go/types"
)

// needsStatedType reports whether a value of type t goes into an interface with its Go type stated. A channel has its direction in the value.
func (v *Visitor) needsStatedType(t types.Type) bool {
	return isUnnamedComposite(t) && (v.namesInterfaceCarrier(t) || namesDirectionBelow(t)) && !v.holdsHiddenInterface(t)
}

// holdsHiddenInterface reports whether t is built over an unexported defined interface type of another package, `[]hidden` as the result of
// lib.Make(). Its descriptor carrier is internal to that package, so this one cannot name it, and the value states nothing.
func (v *Visitor) holdsHiddenInterface(t types.Type) bool {
	return holdsInner(t, func(inner types.Type) bool {
		named, isNamed := types.Unalias(inner).(*types.Named)

		return isNamed && !named.Obj().Exported() && named.Obj().Pkg() != nil && named.Obj().Pkg() != v.pkg && v.descriptorCarrierFor(named) != ""
	})
}

// namesDirectionBelow reports whether the unnamed type t holds a channel with a direction where a value does not say it: below a slice, an
// array, a map, a pointer or a func.
func namesDirectionBelow(t types.Type) bool {
	return holdsBelow(t, func(inner types.Type) bool {
		channel, isChan := inner.(*types.Chan)
		return isChan && channel.Dir() != types.SendRecv
	})
}

// holdsChanBelow reports whether t holds a channel of any direction there: an assertion to []chan int is no hit for a []<-chan int.
func holdsChanBelow(t types.Type) bool {
	return holdsBelow(t, func(inner types.Type) bool {
		_, isChan := inner.(*types.Chan)
		return isChan
	})
}

// holdsBelow asks is of each type inside t, but for the channels whose element is t's own, chan (<-chan int): a channel's value knows
// their directions too.
func holdsBelow(t types.Type, is func(types.Type) bool) bool {
	for {
		channel, isChan := types.Unalias(t).(*types.Chan)

		if !isChan {
			return holdsInner(t, func(inner types.Type) bool { return is(types.Unalias(inner)) })
		}

		t = channel.Elem()
	}
}

// statedForInterface states the Go type of a value on its way into an empty interface:
// `global::go.golib.DeclaredType.Of(chans, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))`. A no-op for a type that C# names.
func (v *Visitor) statedForInterface(value ast.Expr, rendered string) string {
	t := v.getType(value, false)

	if rendered == "" || !v.needsStatedType(t) {
		return rendered
	}

	typeArg := ""

	// A func literal and a method have no delegate type of their own.
	if _, isFunc := types.Unalias(t).(*types.Signature); isFunc {
		typeArg = "<" + v.getCSharpTypeName(t) + ">"
	}

	return fmt.Sprintf("global::go.golib.DeclaredType.Of%s(%s, typeof(%s))", typeArg, rendered, v.carrierTypeName(t))
}

// namingTypeArg renders a type argument that is read for its Go name alone.
func (v *Visitor) namingTypeArg(t types.Type) string {
	if carrier := v.innerCarrier(t); carrier != "" {
		return carrier
	}

	if isUnnamedComposite(t) {
		return v.carrierTypeName(t)
	}

	return v.getCSharpTypeName(t)
}

// fieldCarrier is the type that names a struct field's Go type, or "" where the field's C# type does, or the record of a channel field
// itself, which has its direction (GoReflect's field cargo).
func (v *Visitor) fieldCarrier(t types.Type) string {
	if carrier := v.descriptorCarrierFor(t); carrier != "" {
		return carrier
	}

	// C# takes no type parameter in an attribute.
	if typeContainsTypeParams(t) {
		return ""
	}

	if v.needsStatedType(t) {
		return v.recordCarrierTypeName(t)
	}

	return ""
}

// definedShapeAttr is the record of a defined type whose underlying type names more than its C# form does, `type Args []Any` or
// `type Done []<-chan int`: `[GoDescriptorType(Self = typeof(slice<Anyᴅ>))]`, trailing-spaced. A generic one has none: C# takes no type
// parameter in an attribute.
func (v *Visitor) definedShapeAttr(identType types.Type) string {
	return v.definedShapeAttrBy(identType, v.recordCarrierTypeName)
}

// delegateShapeAttr is definedShapeAttr for a func type, whose C# delegate has the attribute in the converted file itself, beside that
// file's import aliases.
func (v *Visitor) delegateShapeAttr(identType types.Type) string {
	return v.definedShapeAttrBy(identType, v.carrierTypeName)
}

func (v *Visitor) definedShapeAttrBy(identType types.Type, name func(types.Type) string) string {
	named, isNamed := types.Unalias(identType).(*types.Named)

	if !isNamed || named.TypeParams().Len() > 0 {
		return ""
	}

	underlying := named.Underlying()

	if channel, isChan := underlying.(*types.Chan); !v.needsStatedType(underlying) && (!isChan || v.innerCarrier(channel.Elem()) == "") {
		return ""
	}

	return fmt.Sprintf("[GoDescriptorType(Self = typeof(%s))] ", name(underlying))
}
