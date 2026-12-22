// typestring_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.
//
// This file is derived from Go, whose notice it carries (license of record: LICENSES/BSD-3-Clause.txt):
//
// Copyright 2009 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
//
// PROVENANCE:
// - rtype.string: DERIVED FROM src/runtime/type.go, Go 1.26.11, method rtype.string. Go's body, after one added arm
//   that names a descriptor synthesized from a managed type.

// rtype.string (type.go) for descriptors synthesized from managed types.
//
// Go's body reads the type's name through nameOff, an offset into the linker's name blob. A descriptor
// built by abi.synthType has no blob and a zero Str, so the converted body answered "" for it. The
// descriptors golib hands the runtime are all of that kind: RuntimeErrorPanic.TypeAssertion builds a
// *TypeAssertionError out of three of them, whose Error() prints each through this method and read
// "interface conversion:  is , not ". A managed-backed descriptor answers with its Go spelling
// (GoReflect.GoTypeName, the renderer golib's own panic texts and maps' typeString use), with the array lengths and
// the channel directions the descriptor carries beside its managed type, as reflect's String does; every other
// descriptor keeps Go's body.
[module: go.GoManualConversion]

namespace go;

using go.golib;
using abi = @internal.abi_package;
using @internal;
using static runtime_package;

partial class runtime_package
{

} partial class runtimeᴛrtype {

    internal static @string @string(this rtype t)
    {
        ref abi.Type type = ref t.Type.Value;

        if (type.sysType is { } managed)
            return GoReflect.GoTypeName(managed, type.arrayDims, type.chanDirChain, type.keyDims, type.funcInChanDirs, type.funcOutChanDirs,
                type.funcParamDims, type.funcSig);

        @string s = t.nameOff(t.Str).Name();

        if ((abi.TFlag)(t.TFlag & abi.TFlagExtraStar) != 0)
            return s[1..];

        return s;
    }

} partial class runtime_package {

}
