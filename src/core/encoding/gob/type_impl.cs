// type_impl.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: BSD-3-Clause
// Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file.

namespace go.encoding;

partial class gob_package {

// gob panics where one type is registered under two names, and compares the names. []any and []Any (type Any interface{}) are two types with a name
// each, and == calls their reflect.Types equal, since generic code cannot tell which of them it has. So what gob keeps for a type is kept
// for that type alone: its cache of user types wholly, and its registry of names in what it stores. A lookup in the registry takes an equal type
// too: a value that generic code converted to an interface finds the name that its type was registered under.
[GoInit] internal static void initKeepTypesApart() {
    sync_package.keepTypesApart(ᏑuserTypeCache, inLookups: true);
    sync_package.keepTypesApart(ᏑconcreteTypeToName, inLookups: false);
}

} // end gob_package
