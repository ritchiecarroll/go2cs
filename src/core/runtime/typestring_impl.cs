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
// - rtype.pkgpath: DERIVED FROM src/runtime/type.go, Go 1.26.12, method rtype.pkgpath. Go's body, after the same arm.

// rtype.string (type.go) for descriptors synthesized from managed types.
//
// Go's body reads the type's name through nameOff, an offset into the linker's name blob. A descriptor
// built by abi.synthType has no blob and a zero Str, so the converted body answered "" for it. The
// descriptors golib hands the runtime are all of that kind: RuntimeErrorPanic.TypeAssertion builds a
// *TypeAssertionError out of three of them, whose Error() prints each through this method and read
// "interface conversion:  is , not ". A managed-backed descriptor answers with its Go spelling
// (GoReflect.GoTypeName, the renderer golib's own panic texts and maps' typeString use), with the array lengths
// and channel directions it carries, as reflect's own name reads them; every other descriptor keeps Go's body.
//
// rtype.pkgpath, for the same descriptors: Error() reads it when the two types of a failed assertion print alike, to say
// whether they come from different packages or different scopes. A synthesized descriptor has no uncommon data, so Go's
// body took a named struct for an unnamed one and viewed its descriptor as the linker's structtype, which panicked.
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
            return GoReflect.GoTypeName(managed, type.arrayDims, type.chanDirChain, type.keyDims,
                type.funcInChanDirs, type.funcOutChanDirs, type.funcParamDims, type.funcSig);

        @string s = t.nameOff(t.Str).Name();

        if ((abi.TFlag)(t.TFlag & abi.TFlagExtraStar) != 0)
            return s[1..];

        return s;
    }

    // pkgpath returns the path of the package where t was defined, if
    // available. This is not the same as the reflect package's PkgPath
    // method, in that it returns the package path for struct and interface
    // types, not just named types.
    internal static @string pkgpath(this rtype t)
    {
        if (t.Type.Value.sysType is { } managed)
            return GoReflect.GoPackagePath(managed);

        ж<@internal.abi_package.UncommonType> u = t.uncommon();

        if (u != nil)
            return t.nameOff(u.Value.PkgPath).Name();

        nint kind = (nint)t.Type.Value.Kind();

        if (kind == GoReflect.Struct)
            return t.Type.Reinterpret<abi.Type, structtype>().Value.PkgPath.Name();

        if (kind == GoReflect.Interface)
            return t.Type.Reinterpret<abi.Type, interfacetype>().Value.PkgPath.Name();

        return ""u8;
    }

} partial class runtime_package {

}
