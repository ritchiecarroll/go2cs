global using sizeList = go.slice<go.map<go.@string, go.array<nint>>>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct sizes {
    internal /*[2]*/ slice<map<@string, array<nint>>> list;
    internal /*[3]*/ slice<map</*[2]*/ array<nint>, array<@string>>> both;
    internal named name;
    internal slice<counts> defs;
}

/*key[2]*/ partial struct named /*[]map<array<nint>, bool>*/;

/*key[2]*/ partial struct counts /*map[array<nint>, nint]*/;

internal static slice<map<@string, array<nint>>> pkgSizes = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([GoReflect.WithMapElemDims(new map<@string, array<nint>>{["p"] = array<nint>([1, 2])}, 2)]), 2);

internal static nint add(this sizes s, slice<map<array<nint>, array<@string>>> xs) { return len(s.both) + len(xs); }

internal static nint spread(params variadic<slice<map<array<nint>, bool>>> xsʗp) {
    var xs = xsʗp.sslice();

    return len(xs);
}

internal static slice<map<@string, array<nint>>> noSizes() { return GoReflect.WithElemDims(slice<map<@string, array<nint>>>([]), 2); }

internal static named named1() { return new named(new map<array<nint>, bool>[]{GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 1])] = true}, 2)}.slice()); }

internal static partial @string elemLen(any v) {
    var m = reflect.TypeOf(v).Elem();
    return fmt.Sprint(m, " ", m.Elem().Len());
}

internal static void keyedNamed() {
    var s = new sizes(
        list: GoReflect.WithElemDims(slice<map<@string, array<nint>>>([]), 2),
        both: GoReflect.WithElemKeyDims(GoReflect.WithElemDims(slice<map<array<nint>, array<@string>>>([GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, array<@string>>{[array<nint>([1, 2])] = array<@string>(3, ["a"])}, 3), 2)]), 3), 2),
        name: new named(new map<array<nint>, bool>[]{}.slice()),
        defs: [new map<array<nint>, nint>{[array<nint>(2, [7])] = 7}, default]
    );
    fmt.Println("sizes:", s.list != nil, len(s.list), s.both.OrTypedNilKeyDims([2L], 3L), s.name != nil, s.defs);
    fmt.Println(elemLen(s.list.OrTypedNil(2L)), keyLen(s.both.OrTypedNilKeyDims([2L], 3L)), keyLen(s.name), keyLen(s.defs));

    s.list = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([GoReflect.WithMapElemDims(new map<@string, array<nint>>{["x"] = array<nint>([3, 4])}, 2), default, GoReflect.WithMapElemDims(new map<@string, array<nint>>{}, 2)]), 2);
    s.name = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([default]), 2);
    s.defs = [];
    fmt.Println("assigned:", s.list.OrTypedNil(2L), s.name, s.defs, s.add(GoReflect.WithElemKeyDims(GoReflect.WithElemDims(slice<map<array<nint>, array<@string>>>([]), 3), 2)), spread(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2), new named(new map<array<nint>, bool>[]{}.slice()), (slice<map<array<nint>, bool>>)(default)));

    var local = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2);
    slice<map<@string, array<nint>>> typed = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([]), 2);
    var alias = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([GoReflect.WithMapElemDims(new map<@string, array<nint>>{["y"] = array<nint>(2, [5])}, 2)]), 2);
    [GoFunc("keyedNamed.func1")] slice<map<array<nint>, bool>> result() => GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 2)]), 2);
    fmt.Println("locals:", local != nil, typed != nil, alias.OrTypedNil(2L), (result()).OrTypedNilKeyDims([2L]), keyLen(local.OrTypedNilKeyDims([2L])), elemLen(typed.OrTypedNil(2L)), elemLen(alias.OrTypedNil(2L)));
    fmt.Println("results:", noSizes() != nil, elemLen((noSizes()).OrTypedNil(2L)), named1(), pkgSizes.OrTypedNil(2L));

    var m = GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<nint>, slice<map<@string, array<nint>>>>{[array<nint>(2, [1])] = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([]), 2), [array<nint>(2, [2])] = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([GoReflect.WithMapElemDims(new map<@string, array<nint>>{["z"] = array<nint>(2, [6])}, 2)]), 2), [array<nint>(2, [3])] = GoReflect.WithElemDims(slice<map<@string, array<nint>>>([]), 2)}, 2), 2);
    var n = GoReflect.WithElemKeyDims(slice<slice<slice<map<array<nint>, bool>>>>([GoReflect.WithElemKeyDims(slice<slice<map<array<nint>, bool>>>([GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2), GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([default]), 2)]), 2), GoReflect.WithElemKeyDims(slice<slice<map<array<nint>, bool>>>([]), 2), GoReflect.WithElemKeyDims(slice<slice<map<array<nint>, bool>>>([GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2)]), 2)]), 2);
    fmt.Println("nested:", len(m), m[array<nint>(2, [1])] != nil, (m[array<nint>(2, [2])]).OrTypedNil(2L), m[array<nint>(2, [3])] != nil, len(n), len(n[0][1]), n[2][0] != nil);
}

} // end main_package
