// chanDirNilPointer.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import "go/types"

// nilChanPtrValue renders the nil pointer to a channel with a direction, `(*chan<- int)(nil)`, so that it carries that
// direction: `ж<channel<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Send))`. It is how a Go program names such a type to
// reflect, `reflect.TypeOf((*chan<- int)(nil)).Elem()`, and what reflect.TypeFor[chan<- int]() stands for
// (typeForChanDir). The plain nil said `chan int`: reflect.New, Convert and a map's key by that type were the two-way
// channel's.
//
// So does one to a func type, `(*func() [4]byte)(nil)`, with the signature's lengths and directions (NilBoxOfFunc).
//
// It answers "" for any other target: a defined pointer type, whose C# type has no such member; a pointer to a defined
// channel type, which names its own direction; and a two-way channel. A nil that a declaration gives a variable keeps the
// plain form.
func nilChanPtrValue(t types.Type, targetCS string) string {
	pointer, ok := types.Unalias(t).(*types.Pointer)

	if !ok || targetCS == "" {
		return ""
	}

	// A pointer to a func type with a length or a direction in its signature carries the signature.
	if signature := pointeeSigDims(pointer); signature != "" {
		return targetCS + ".NilBoxOfFunc(\"" + signature + "\")"
	}

	elem := types.Unalias(pointer.Elem())

	for {
		inner, isPointer := elem.(*types.Pointer)

		if !isPointer {
			break
		}

		elem = types.Unalias(inner.Elem())
	}

	chain := chanDirChain(elem)

	if len(chain) == 0 {
		return ""
	}

	cargo := chanCargoExpr(elem)

	if cargo == "" {
		cargo = "ChanCargo.Of(" + goChanDirMember(chain[0]) + ")"
	}

	return targetCS + ".NilBoxOfChan(" + cargo + ")"
}

// pointeeSigDims is the signature text (paramSigDims) of the unnamed func type an unnamed pointer type points at, or "".
func pointeeSigDims(t types.Type) string {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		return paramSigDims(pointer.Elem())
	}

	return ""
}
