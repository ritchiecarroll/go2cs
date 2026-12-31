//
// Copyright (c) 2011-2019 Canonical Ltd
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Converted from Go source: "sorter.go" in module go.yaml.in/yaml/v3@v3.0.5.
// Modified from the original by conversion to C# with go2cs 1.26.12.3.

namespace go.go.yaml.@in.yaml.v3;

using reflect = reflect_package;
using unicode = unicode_package;

partial class yaml_package {

partial struct keyList /*[]global::go.reflect_package.Value*/;

internal static nint Len⁔(/*this*/ keyList l) { return len(l); }
internal static void Swap⁔(/*this*/ keyList l, nint i, nint j) { (l[i], l[j]) = (l[j], l[i]); }
internal static bool Less⁔(/*this*/ keyList l, nint i, nint j) {
    var a = l[i];
    var b = l[j];
    reflect.Kind ak = a.Kind();
    reflect.Kind bk = b.Kind();
    while ((ak == reflect.Interface || ak == reflect.Ptr) && !a.IsNil()) {
        a = a.Elem();
        ak = a.Kind();
    }
    while ((bk == reflect.Interface || bk == reflect.Ptr) && !b.IsNil()) {
        b = b.Elem();
        bk = b.Kind();
    }
    var (af, aok) = keyFloat(a);
    var (bf, bok) = keyFloat(b);
    if (aok && bok) {
        if (af != bf) {
            return af < bf;
        }
        if (ak != bk) {
            return ak < bk;
        }
        return numLess(a, b);
    }
    if (ak != reflect.String || bk != reflect.String) {
        return ak < bk;
    }
    var (ar, br) = (slice<rune>(a.String()), slice<rune>(b.String()));
    var digits = false;
    for (nint iΔ1 = 0; iΔ1 < len(ar) && iΔ1 < len(br); iΔ1++) {
        if (ar[iΔ1] == br[iΔ1]) {
            digits = unicode.IsDigit(ar[iΔ1]);
            continue;
        }
        var al = unicode.IsLetter(ar[iΔ1]);
        var bl = unicode.IsLetter(br[iΔ1]);
        if (al && bl) {
            return ar[iΔ1] < br[iΔ1];
        }
        if (al || bl) {
            if (digits) {
                return al;
            } else {
                return bl;
            }
        }
        nint ai = default, bi = default;
        int64 an = default, bn = default;
        if (ar[iΔ1] == '0' || br[iΔ1] == '0') {
            for (nint jΔ1 = iΔ1 - 1; jΔ1 >= 0 && unicode.IsDigit(ar[jΔ1]); jΔ1--) {
                if (ar[jΔ1] != '0') {
                    an = 1;
                    bn = 1;
                    break;
                }
            }
        }
        for (ai = iΔ1; ai < len(ar) && unicode.IsDigit(ar[ai]); ai++) {
            an = an * 10 + (int64)(ar[ai] - '0');
        }
        for (bi = iΔ1; bi < len(br) && unicode.IsDigit(br[bi]); bi++) {
            bn = bn * 10 + (int64)(br[bi] - '0');
        }
        if (an != bn) {
            return an < bn;
        }
        if (ai != bi) {
            return ai < bi;
        }
        return ar[iΔ1] < br[iΔ1];
    }
    return len(ar) < len(br);
}

internal static (float64 f, bool ok) keyFloat(reflect.Value v) {
    switch (v.Kind()) {
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return ((float64)v.Int(), true);
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return (v.Float(), true);
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        return ((float64)v.Uint(), true);
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        if (v.Bool()) {
            return (1D, true);
        }
        return (0D, true);
    }}

    return (0D, false);
}

internal static bool numLess(reflect.Value a, reflect.Value b) {
    switch (a.Kind()) {
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return a.Int() < b.Int();
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        return a.Float() < b.Float();
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        return a.Uint() < b.Uint();
    }
    case var ᴛ when ᴛ == reflect.Bool: {
        return !a.Bool() && b.Bool();
    }}

    throw panic("not a number");
}

} // end yaml_package
