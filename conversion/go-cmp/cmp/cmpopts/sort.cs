// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp;

using fmt = fmt_package;
using reflect = reflect_package;
using sort = sort_package;
using cmp = go.github.com.google.go_cmp.cmp_package;
using function = go.github.com.google.go_cmp.cmp.@internal.function_package;
using go.github.com.google.go_cmp;
using go.github.com.google.go_cmp.cmp.@internal;

partial class cmpopts_package {

public static partial cmp.Option SortSlices(any lessOrCompareFunc) {
    var vf = reflect.ValueOf(lessOrCompareFunc);
    if ((!function.IsType(vf.Type(), function.Less) && !function.IsType(vf.Type(), function.Compare)) || vf.IsNil()) {
        throw panic(fmt.Sprintf("invalid less or compare function: %T"u8, lessOrCompareFunc));
    }
    var ss = new sliceSorter(vf.Type().In(0), vf);
    var ssʗ1 = ss;
    var ssʗ2 = ss;
    return cmp.FilterValues([GoWrapper("sliceSorter.filter-fm")] (any p1, any p2) => ssʗ1.filter(p1, p2), cmp.Transformer("cmpopts.SortSlices", [GoWrapper("sliceSorter.sort-fm")] (any p1) => ssʗ2.sort(p1)));
}

partial struct sliceSorter {
    internal reflect.Type @in;
    internal reflect.Value fnc;
}

internal static bool filter⁔(/*this*/ sliceSorter ss, any x, any y) {
    ref var vx = ref heap<reflect.Value>(out var Ꮡvx);
    vx = reflect.ValueOf(x);
    ref var vy = ref heap<reflect.Value>(out var Ꮡvy);
    vy = reflect.ValueOf(y);
    if (!(x != nil && y != nil && AreEqual(vx.Type(), vy.Type())) || !(vx.Kind() == reflect.Slice && vx.Type().Elem().AssignableTo(ss.@in)) || (vx.Len() <= 1 && vy.Len() <= 1)) {
        return false;
    }
    var ssʗ1 = ss;
    var vxʗ1 = vx;
    var ok1 = sort.SliceIsSorted(x, [GoFunc("sliceSorter.filter.func1")] (nint i, nint j) => ssʗ1.less(vxʗ1, i, j));
    var ssʗ2 = ss;
    var vyʗ1 = vy;
    var ok2 = sort.SliceIsSorted(y, [GoFunc("sliceSorter.filter.func2")] (nint i, nint j) => ssʗ2.less(vyʗ1, i, j));
    return !ok1 || !ok2;
}
internal static any sort⁔(/*this*/ sliceSorter ss, any x) {
    var src = reflect.ValueOf(x);
    ref var dst = ref heap<reflect.Value>(reflect.MakeSlice(src.Type(), src.Len(), src.Len()), out var Ꮡdst);
    for (nint i = 0; i < src.Len(); i++) {
        dst.Index(i).Set(src.Index(i));
    }
    var dstʗ1 = dst;
    var ssʗ1 = ss;
    sort.SliceStable(dst.Interface(), [GoFunc("sliceSorter.sort.func1")] (nint i, nint j) => ssʗ1.less(dstʗ1, i, j));
    ss.checkSort(dst);
    return dst.Interface();
}
internal static void checkSort⁔(/*this*/ sliceSorter ss, reflect.Value v) {
    nint start = -1;
    for (nint i = 1; i < v.Len(); i++) {
        if (ss.less(v, i - 1, i)) {
            if (start >= 0 && (ss.less(v, start, i - 1) || ss.less(v, i - 1, start))) {
                throw panic(fmt.Sprintf("incomparable values detected: want equal elements: %v"u8, v.Slice(start, i)));
            }
            start = -1;
        } else if (start == -1) {
            start = i;
        }
    }
}
internal static bool less⁔(/*this*/ sliceSorter ss, reflect.Value v, nint i, nint j) {
    var (vx, vy) = (v.Index(i), v.Index(j));
    var vo = ss.fnc.Call([vx, vy])[0];
    if (vo.Kind() == reflect.Bool) {
        return vo.Bool();
    } else {
        return vo.Int() < 0;
    }
}

public static partial cmp.Option SortMaps(any lessOrCompareFunc) {
    var vf = reflect.ValueOf(lessOrCompareFunc);
    if ((!function.IsType(vf.Type(), function.Less) && !function.IsType(vf.Type(), function.Compare)) || vf.IsNil()) {
        throw panic(fmt.Sprintf("invalid less or compare function: %T"u8, lessOrCompareFunc));
    }
    var ms = new mapSorter(vf.Type().In(0), vf);
    var msʗ1 = ms;
    var msʗ2 = ms;
    return cmp.FilterValues([GoWrapper("mapSorter.filter-fm")] (any p1, any p2) => msʗ1.filter(p1, p2), cmp.Transformer("cmpopts.SortMaps", [GoWrapper("mapSorter.sort-fm")] (any p1) => msʗ2.sort(p1)));
}

partial struct mapSorter {
    internal reflect.Type @in;
    internal reflect.Value fnc;
}

internal static partial bool filter⁔(/*this*/ mapSorter ms, any x, any y) {
    var (vx, vy) = (reflect.ValueOf(x), reflect.ValueOf(y));
    return (x != nil && y != nil && AreEqual(vx.Type(), vy.Type())) && (vx.Kind() == reflect.Map && vx.Type().Key().AssignableTo(ms.@in)) && (vx.Len() != 0 || vy.Len() != 0);
}
internal static any sort⁔(/*this*/ mapSorter ms, any x) {
    var src = reflect.ValueOf(x);
    var outType = reflect.StructOf(slice<reflect.StructField>([
        new(Name: "K", Type: src.Type().Key()),
        new(Name: "V", Type: src.Type().Elem())
    ]));
    ref var dst = ref heap<reflect.Value>(reflect.MakeSlice(reflect.SliceOf(outType), src.Len(), src.Len()), out var Ꮡdst);
    foreach (var (i, k) in range(src.MapKeys())) {
        var v = reflect.New(outType).Elem();
        v.Field(0).Set(k);
        v.Field(1).Set(src.MapIndex(k));
        dst.Index(i).Set(v);
    }
    var dstʗ1 = dst;
    var msʗ1 = ms;
    sort.Slice(dst.Interface(), [GoFunc("mapSorter.sort.func1")] (nint i, nint j) => msʗ1.less(dstʗ1, i, j));
    ms.checkSort(dst);
    return dst.Interface();
}
internal static void checkSort⁔(/*this*/ mapSorter ms, reflect.Value v) {
    for (nint i = 1; i < v.Len(); i++) {
        if (!ms.less(v, i - 1, i)) {
            throw panic(fmt.Sprintf("partial order detected: want %v < %v"u8, v.Index(i - 1), v.Index(i)));
        }
    }
}
internal static bool less⁔(/*this*/ mapSorter ms, reflect.Value v, nint i, nint j) {
    var (vx, vy) = (v.Index(i).Field(0), v.Index(j).Field(0));
    var vo = ms.fnc.Call([vx, vy])[0];
    if (vo.Kind() == reflect.Bool) {
        return vo.Bool();
    } else {
        return vo.Int() < 0;
    }
}

} // end cmpopts_package
