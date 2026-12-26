global using rows = go.slice<go.array<nint>>;

namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct pair /*[2]nint*/;

partial struct holder {
    internal @string name;
    internal array<nint> at = new(2);
}

/*[2]*/ partial struct grid /*[]array<nint>*/;

partial struct level /*num:nint*/;

internal static level low => /* iota */ 0;
internal static level mid => 1;
internal static level high => 2;

internal static UntypedInt first => iota;
internal static UntypedInt second => 1;
internal static UntypedInt third => 2;
internal static UntypedInt fourth => 3;

internal static slice<array<nint>> limits = GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{
    [(int)low] = array<nint>([1, 2]),
    [(int)high] = array<nint>([5, 6])
}.slice(() => new(2)), 2);

internal static slice<array<@string>> words = GoReflect.WithElemDims(new slice<array<@string>>(2, () => new(2)){[1] = array<@string>(["a", "b"])}, 2);

internal partial struct main_u /*dyn*/ {
    internal array<nint> at = new(2);
}

internal static void main() {
    ref var a = ref heap<array<nint>>(array<nint>([1, 2]), out var Ꮡa);

    var s = GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(2)){[2] = a.Clone()}, 2);
    fmt.Println(s.OrTypedNil(2L), /* len(s[0]) */ (nint)2, /* len(s[1]) */ (nint)2, s[0] == new nint[]{}.array(2));
    s[0][1] = 7;
    s[1][0] = 8;
    fmt.Println(s.OrTypedNil(2L), a);

    var m = GoReflect.WithElemDims(new slice<array<nint>>(5, () => new(2)){[0] = a.Clone(), [3] = array<nint>([3, 4]), [4] = array<nint>([5, 6])}, 2);
    m[1][1]++;
    m[2][0]--;
    fmt.Println(m.OrTypedNil(2L), len(m));

    var c = GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[second] = a.Clone(), [fourth] = a.Clone()}.slice(() => new(2)), 2);
    (c[first][0], c[third][1]) = (1, 2);
    fmt.Println(c.OrTypedNil(2L));
    limits[mid][0] = 3;
    limits[mid][1] = 4;
    fmt.Println(limits.OrTypedNil(2L));
    fmt.Printf("%q %d\n"u8, words.OrTypedNil(2L), /* len(words[0]) */ (nint)2);

    var g = new grid(GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)){[1] = a.Clone()}, 2));
    g[0][0] = 9;
    var r = GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[second] = a.Clone()}.slice(() => new(2)), 2);
    r[0][1] = 9;
    var p = Ꮡ(GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)){[1] = a.Clone()}, 2));
    (p.ValueSlot)[0][1] = 9;
    fmt.Println(g, r.OrTypedNil(2L), p.ValueSlot.OrTypedNil(2L));

    var n = GoReflect.WithElemDims(new slice<array<array<nint>>>(2, () => new(2, () => new(3))){[1] = new golib.SparseArray<array<nint>>{[1] = array<nint>([1, 2, 3])}.array(2, () => new(3))}, 2, 3);
    n[0][1][2] = 5;
    n[1][0][0] = 6;
    fmt.Println(n.OrTypedNil(2L, 3L));
    var h = new slice<holder>(4, () => new()){[1] = new("x", a.Clone()), [3] = new()};
    h[0].at[1] = 4;
    h[2].name = "y";
    h[2].at[0] = 5;
    fmt.Println(h);
    var d = GoReflect.WithElemDims(new slice<pair>(3){[2] = new nint[]{1, 2}.array()}, 2);
    d[0][1] = 3;
    fmt.Println(d, d[1] == new pair(new nint[2].array()));
    var u = new golib.SparseArray<main_u>{[first] = new(a.Clone()), [third] = new(a.Clone())}.slice(() => new());
    u[second].at[1] = 6;
    fmt.Println(u);

    var e = GoReflect.WithElemDims(slice<slice<array<nint>>>([GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[1] = array<nint>([1, 2])}.slice(() => new(2)), 2), GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[second] = array<nint>([3, 4])}.slice(() => new(2)), 2)]), 2);
    e[0][0][0] = 7;
    e[1][0][1] = 8;
    fmt.Println(e.OrTypedNil(2L));
    var k = GoReflect.WithMapElemDims(new map<@string, slice<array<nint>>>{["k"] = GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[second] = a.Clone()}.slice(() => new(2)), 2)}, 2);
    k["k"][0][1] = 9;
    fmt.Println(k.OrTypedNil(2L));

    foreach (var (i, vᴛ1) in range(GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2)){[1] = a.Clone()}, 2))) {
        var v = vᴛ1.Clone();

        v[1] += 10;
        fmt.Println(i, v, len(v));
    }
    var t = append(GoReflect.WithElemDims(GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(2)){[2] = a.Clone()}, 2)[..2], 2), a.Clone());
    copy(t[1][..], a[..]);
    fmt.Println(t.OrTypedNil(2L), cap(t));

    fmt.Println(GoReflect.WithElemDims(new slice<array<nint>>(2){[0] = a.Clone(), [1] = array<nint>([3, 4])}, 2), GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[second] = a.Clone(), [first] = array<nint>([3, 4])}.slice(), 2));

    var x = new array<array<nint>>(3, () => new(2)){[2] = a.Clone()};
    x[0][0] = 1;
    fmt.Println(x);
    fmt.Println(new slice<nint>(3){[2] = 1}, new slice<slice<nint>>(2){[1] = [1]}[0] == nil, GoReflect.WithElemDims(new slice<ж<array<nint>>>(2){[1] = Ꮡa}, 2)[0] == nil, new slice<map<@string, nint>>(2){[1] = new map<@string, nint>{}}[0] == nil);

    definedArm();
}

} // end main_package
