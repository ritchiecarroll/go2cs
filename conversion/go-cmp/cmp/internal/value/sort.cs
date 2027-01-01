// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

using fmt = fmt_package;
using math = math_package;
using reflect = reflect_package;
using sort = sort_package;

partial class value_package {

public static slice<reflect.Value> SortKeys(slice<reflect.Value> vs) {
    if (len(vs) == 0) {
        return vs;
    }

    var vsʗ1 = vs;
    sort.SliceStable(vs, [GoFunc("SortKeys.func1")] (nint i, nint j) => isLess(vsʗ1[i], vsʗ1[j]));

    var vs2 = vs[..1];
    foreach (var (_, v) in range(vs[1..])) {
        if (isLess(vs2[len(vs2) - 1], v)) {
            vs2 = append(vs2, v);
        }
    }
    return vs2;
}

internal static bool isLess(reflect.Value x, reflect.Value y) {
    switch (x.Type().Kind()) {
    case var ᴛ when ᴛ == reflect.Bool: {
        return !x.Bool() && y.Bool();
    }
    case var ᴛ when ᴛ == reflect.Int || ᴛ == reflect.Int8 || ᴛ == reflect.Int16 || ᴛ == reflect.Int32 || ᴛ == reflect.Int64: {
        return x.Int() < y.Int();
    }
    case var ᴛ when ᴛ == reflect.Uint || ᴛ == reflect.Uint8 || ᴛ == reflect.Uint16 || ᴛ == reflect.Uint32 || ᴛ == reflect.Uint64 || ᴛ == reflect.Uintptr: {
        return x.Uint() < y.Uint();
    }
    case var ᴛ when ᴛ == reflect.Float32 || ᴛ == reflect.Float64: {
        var (fx, fy) = (x.Float(), y.Float());
        return fx < fy || math.IsNaN(fx) && !math.IsNaN(fy);
    }
    case var ᴛ when ᴛ == reflect.Complex64 || ᴛ == reflect.Complex128: {
        var (cx, cy) = (x.Complex(), y.Complex());
        var (rx, ix, ry, iy) = (real(cx), imag(cx), real(cy), imag(cy));
        if (rx == ry || (math.IsNaN(rx) && math.IsNaN(ry))) {
            return ix < iy || math.IsNaN(ix) && !math.IsNaN(iy);
        }
        return rx < ry || math.IsNaN(rx) && !math.IsNaN(ry);
    }
    case var ᴛ when ᴛ == reflect.Ptr || ᴛ == reflect.UnsafePointer || ᴛ == reflect.Chan: {
        return x.Pointer() < y.Pointer();
    }
    case var ᴛ when ᴛ == reflect.String: {
        return x.String() < y.String();
    }
    case var ᴛ when ᴛ == reflect.Array: {
        for (nint i = 0; i < x.Len(); i++) {
            if (isLess(x.Index(i), y.Index(i))) {
                return true;
            }
            if (isLess(y.Index(i), x.Index(i))) {
                return false;
            }
        }
        return false;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        for (nint i = 0; i < x.NumField(); i++) {
            if (isLess(x.Field(i), y.Field(i))) {
                return true;
            }
            if (isLess(y.Field(i), x.Field(i))) {
                return false;
            }
        }
        return false;
    }
    case var ᴛ when ᴛ == reflect.Interface: {
        var (vx, vy) = (x.Elem(), y.Elem());
        if (!vx.IsValid() || !vy.IsValid()) {
            return !vx.IsValid() && vy.IsValid();
        }
        var (tx, ty) = (vx.Type(), vy.Type());
        if (AreEqual(tx, ty)) {
            return isLess(x.Elem(), y.Elem());
        }
        if (tx.Kind() != ty.Kind()) {
            return vx.Kind() < vy.Kind();
        }
        if (tx.String() != ty.String()) {
            return tx.String() < ty.String();
        }
        if (tx.PkgPath() != ty.PkgPath()) {
            return tx.PkgPath() < ty.PkgPath();
        }
        return reflect.ValueOf(vx.Type()).Pointer() < reflect.ValueOf(vy.Type()).Pointer();
    }
    default: {
        throw panic(fmt.Sprintf("%T is not comparable"u8, x.Type()));
        break;
    }}

}

} // end value_package
