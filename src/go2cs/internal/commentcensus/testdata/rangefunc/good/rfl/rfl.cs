// rfl.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).
namespace go;

using strings = strings_package;
using iter = iter_package;

partial class rfl_package {

internal static slice<@string> names(@string text) {
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);
    var lines = strings.SplitSeq(text, "\n");
    // keep each line without its spaces
    // for l := range lines
    var rangeᴛ1 = new golib.RangeFuncState();
    lines([GoFunc("names-range1")] (@string l) => {
        rangeᴛ1.Enter();
        var evalᴛ1 = strings.TrimSpace(l);
        Ꮡout.ValueSlot = append(Ꮡout.ValueSlot, evalᴛ1);
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return @out;
}

internal static nint count(@string text, map<@string, bool> skip) {
    nint n = 0;
    if (text == ""u8) {
        return n;
    }

    // for line := range strings.SplitSeq(text, "\n")
    var seqᴛ1 = strings.SplitSeq(text, "\n");
    var rangeᴛ1 = new golib.RangeFuncState();
    var skipʗ1 = skip;
    seqᴛ1([GoFunc("count-range1")] (@string line) => {
        rangeᴛ1.Enter();
        if (skipʗ1[line]) {
            return rangeᴛ1.Continue();
        }
        n++;
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return n;
}

internal static @string /*opt*/ first(@string env) {
    @string opt = default;

    // for o := range strings.SplitSeq(env, ",")
    var seqᴛ1 = strings.SplitSeq(env, ",");
    var rangeᴛ1 = new golib.RangeFuncState();
    seqᴛ1([GoFunc("first-range1")] (@string o) => {
        rangeᴛ1.Enter();
        if (o != ""u8) {
            opt = o;
            return rangeᴛ1.Break();
        }
        return rangeᴛ1.Continue();
    });
    rangeᴛ1.Exit();
    return opt;
}

} // end rfl_package
