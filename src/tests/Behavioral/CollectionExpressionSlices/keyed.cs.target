global using flags = go.slice<go.map<go.array<nint>, bool>>;

namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct keyed {
    internal slice<map</*[2]*/ array<nint>, bool>> flags;
    internal slice<slice<map</*[3]*/ array<byte>, @string>>> deep;
    internal slice<ж<map</*[4]*/ array<nint>, nint>>> ptrs;
    internal slice<channel<map</*[5]*/ array<nint>, nint>>> chans;
    internal /*[2]*/ slice<slice<array<map</*[6]*/ array<nint>, nint>>>> arrs;
}

internal static slice<map<array<nint>, bool>> pkgKeyed = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2);
internal static flags pkgAlias = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2);

internal static slice<map<array<nint>, bool>> none() { return GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2); }

internal static flags some() { return GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([1, 2])] = true}, 2), default, GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 2)]), 2); }

internal static nint number(slice<map<array<nint>, bool>> xs) { return len(xs); }

internal static @string keyLen(any v) {
    var t = reflect.TypeOf(v);
    while (t.Kind() != reflect.Map) {
        t = t.Elem();
    }
    return fmt.Sprint(t.Key(), " ", t.Key().Len());
}

internal static partial void keyedLiterals() {
    var k = new keyed(
        flags: GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2),
        deep: GoReflect.WithElemKeyDims(slice<slice<map<array<byte>, @string>>>([GoReflect.WithElemKeyDims(slice<map<array<byte>, @string>>([]), 3), default, GoReflect.WithElemKeyDims(slice<map<array<byte>, @string>>([GoReflect.WithMapKeyDims(new map<array<byte>, @string>{[array<byte>(3, [1])] = "a"}, 3)]), 3)]), 3),
        ptrs: GoReflect.WithElemKeyDims(slice<ж<map<array<nint>, nint>>>([default]), 4),
        chans: GoReflect.WithElemKeyDims(slice<channel<map<array<nint>, nint>>>([]), 5),
        arrs: GoReflect.WithElemKeyDims(GoReflect.WithElemDims(slice<slice<array<map<array<nint>, nint>>>>([]), 2), 6)
    );
    fmt.Println("keyed:", len(k.flags), k.flags != nil, len(k.deep), k.deep[1] == nil, k.deep[2][0][array<byte>(3, [1])], len(k.ptrs), len(k.chans), len(k.arrs));
    fmt.Println(keyLen(k.flags.OrTypedNilKeyDims([2L])), keyLen(k.deep.OrTypedNilKeyDims([3L])), keyLen(k.ptrs.OrTypedNilKeyDims([4L])), keyLen(k.chans.OrTypedNilKeyDims([5L])), keyLen(k.arrs.OrTypedNilKeyDims([6L], 2L)));

    var u = new keyed(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 2)]), 2), default, default, default, default);
    fmt.Println("unkeyed:", len(u.flags), len(u.flags[0]));

    k.flags = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([3, 4])] = true}, 2)]), 2);
    fmt.Println("assigned:", k.flags.OrTypedNilKeyDims([2L]), number(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2)), number(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([default, default]), 2)));

    fmt.Println("results:", none() != nil, len(none()), (some()).OrTypedNilKeyDims([2L]), keyLen((none()).OrTypedNilKeyDims([2L])), keyLen((some()).OrTypedNilKeyDims([2L])));
    fmt.Println("package:", pkgKeyed != nil, pkgAlias != nil, keyLen(pkgKeyed.OrTypedNilKeyDims([2L])), keyLen(pkgAlias.OrTypedNilKeyDims([2L])));

    var m = new map<@string, slice<map<array<nint>, bool>>>{["a"] = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2), ["b"] = GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{[array<nint>([5, 6])] = true}, 2)]), 2)};
    var l = GoReflect.WithElemKeyDims(slice<slice<map<array<nint>, bool>>>([GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2), GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2), GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([default]), 2)]), 2);
    var a = array<slice<map<array<nint>, bool>>>([GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2), GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([GoReflect.WithMapKeyDims(new map<array<nint>, bool>{}, 2)]), 2)]);
    fmt.Println("elements:", m, len(l), l[0] != nil, l[1] != nil, len(l[2]), a[0] != nil, len(a[1]));

    fmt.Println("types:", AreEqual(reflect.TypeOf(k).Field(0).Type, reflect.TypeOf(GoReflect.WithElemKeyDims(slice<map<array<nint>, bool>>([]), 2))), AreEqual(reflect.TypeOf(k.flags.OrTypedNilKeyDims([2L])), reflect.TypeOf(k).Field(0).Type));
}

} // end main_package
