// map_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

using isync = go.@internal.sync_package;

// encoding/gob's own maps have the mark, and no program can set it.
[assembly: System.Runtime.CompilerServices.InternalsVisibleTo("go.encoding.gob")]

namespace go;

partial class sync_package {

// keepTypesApart excepts a map of the library from the rule that two reflect.Types share an entry where == calls them equal, though the
// converted program knows that they can differ, []any and []Any: see internal/sync's keepTypesApart.
internal static void keepTypesApart(ж<Map> Ꮡm, bool inLookups) {
    isync.keepTypesApart(Ꮡm.Ꮡm, inLookups);
}

} // end sync_package
