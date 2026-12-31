// shapeWitnessNilReceiver.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

package main

import (
	"fmt"
	"go/types"
	"strings"
)

// shapeWitnessNilCheckedTarget is target, what a pair witness calls the element's method on, with a nil pointer checked
// where the element itself declares the method with a value receiver: `self.Name()` renders
// `global::go.GoReflect.ValueMethodRecv(self, "Name").Name()`. Go calls such a method through the (*T).M wrapper that it
// generates, whose panic is "value method main.T.M called using nil *T pointer", and the box's own dereference would raise
// the nil-pointer text. A promoted method keeps that text, as in Go, and a pointer method takes the nil pointer as it is.
// go2cs-gen's constraint proxies and pointer adapters have the same rule (ImplementGenerator.ProxyReceiver).
func shapeWitnessNilCheckedTarget(target string, pair shapeWitnessPair, method *types.Func, index []int) string {
	if !pair.pointer || len(index) != 1 || types.IsInterface(pair.elem) {
		return target
	}

	if _, pointerReceiver := types.Unalias(method.Signature().Recv().Type()).(*types.Pointer); pointerReceiver {
		return target
	}

	return fmt.Sprintf("global::go.GoReflect.ValueMethodRecv(%s, %q)", target, strings.TrimPrefix(getMethodName(method, method.Name()), "@"))
}
