namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct names /*[]@string*/;

partial struct nameArr /*[4]@string*/;

/*[3][2]*/ partial struct gridArr /*[3]array<nint>*/;

partial interface shape {
    nint sides();
}

partial struct polygon /*num:nint*/;

internal static nint sides(this polygon p) { return (nint)p; }

partial struct shapes /*[]shape*/;

internal const nint last = 2;

internal static partial void definedArm() {
    var n = new names(new slice<@string>(2){[1] = "x"});
    n[0] = "w";
    fmt.Println(n, new names(new golib.SparseArray<@string>{[second] = "x"}.slice()), new names(new golib.SparseArray<@string>{[(int)last] = "z", [0] = "y"}.slice()), new nameArr(new golib.SparseArray<@string>{[second] = "x"}.array(4)), new nameArr(new golib.SparseArray<@string>{[(int)last] = "z", [3] = "end"}.array(4)));

    var g = new grid(GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[second] = array<nint>([1, 2])}.slice(() => new(2)), 2));
    g[0][1] = 9;
    var h = new grid(GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[(int)last] = array<nint>([1, 2]), [0] = array<nint>([3, 4])}.slice(() => new(2)), 2));
    h[1][1] = 9;
    var x = new gridArr(new golib.SparseArray<array<nint>>{[second] = array<nint>([1, 2])}.array(3, () => new(2)));
    x[2][0] = 9;
    fmt.Println(g, h, x);

    var p = Ꮡ(new grid(GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[(int)last] = array<nint>([1, 2])}.slice(() => new(2)), 2)));
    var p2 = new map<@string, grid>{["q"] = new golib.SparseArray<array<nint>>{[second] = array<nint>([5, 6])}.slice(() => new(2))};
    p2["q"][0][0] = 4;
    fmt.Println(p.ValueSlot, p2, slice<grid>([new golib.SparseArray<array<nint>>{[second] = array<nint>([5, 6])}.slice(() => new(2)), new golib.SparseArray<array<nint>>{[1] = array<nint>([5, 6])}.slice(() => new(2))]), new grid(GoReflect.WithElemDims(new golib.SparseArray<array<nint>>{[(int)low] = array<nint>([1, 2]), [(int)mid] = array<nint>([3, 4])}.slice(), 2)));

    var s = new shapes(new golib.SparseArray<shape>{[(int)last] = ((polygon)5), [0] = ((polygon)3)}.slice());
    fmt.Println(len(s), s[0].sides(), s[1] == nil, s[last].sides());
}

} // end main_package
