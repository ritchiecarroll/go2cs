namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct T {
    internal nint n;
    internal array<nint> arr = new(4);
}

partial struct O {
    internal T @in;
    internal @string s;
}

internal static T mk(nint v) { return new T(v, array<nint>([v, v, v, v])); }

internal static void stores() {
    ref var x = ref heap<T>(mk(1), out var Ꮡx);
    var p = Ꮡx.at(T.Ꮡarr, 1);
    @unsafe.Pointer u = @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr);
    x.AssignFrom(mk(2));
    fmt.Println("var", p.Value, p == Ꮡx.at(T.Ꮡarr, 1), u == @unsafe.Pointer.FromPinnedBox(Ꮡx.Ꮡarr), @unsafe.Pointer.LoadArray<nint>(u, 4));

    var h = Ꮡ(new T());
    p = h.at(T.Ꮡarr, 1);
    h.Value.AssignFrom(mk(3));
    fmt.Println("deref", p.Value, p == h.at(T.Ꮡarr, 1));

    var st = new slice<T>(2, () => new());
    p = Ꮡ(st, 1).at(T.Ꮡarr, 1);
    st[1].AssignFrom(mk(4));
    fmt.Println("elem", p.Value, p == Ꮡ(st, 1).at(T.Ꮡarr, 1));
    copy(st, slice<T>([mk(5), mk(6)]));
    fmt.Println("copy", p.Value, p == Ꮡ(st, 1).at(T.Ꮡarr, 1));
    st = append(st[..1], mk(7));
    fmt.Println("append", p.Value, p == Ꮡ(st, 1).at(T.Ꮡarr, 1));
    clear(st);
    fmt.Println("clear", p.Value, p == Ꮡ(st, 1).at(T.Ꮡarr, 1));

    ref var o = ref heap(new O(), out var Ꮡo);
    p = Ꮡo.Ꮡin.at(T.Ꮡarr, 1);
    o.@in.AssignFrom(mk(8));
    fmt.Println("nested", p.Value, p == Ꮡo.Ꮡin.at(T.Ꮡarr, 1));
    o.AssignFrom(new O(@in: mk(9)));
    fmt.Println("outer", p.Value, p == Ꮡo.Ꮡin.at(T.Ꮡarr, 1));
    var y = new O(@in: mk(10));
    (var oᴛ1, var yᴛ1) = (y.ΔClone(), o.ΔClone());
    o.AssignFrom(oᴛ1);
    y.AssignFrom(yᴛ1);
    fmt.Println("swap", p.Value, p == Ꮡo.Ꮡin.at(T.Ꮡarr, 1));

    var xs = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(3)), 3);
    p = Ꮡ(xs, 1).at<nint>(1);
    xs[1].Assign(array<nint>([1, 11, 1]));
    fmt.Println("row", p.Value, p == Ꮡ(xs, 1).at<nint>(1));
    copy(xs, GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2, 3]), array<nint>([4, 12, 6])}.slice(), 3));
    fmt.Println("rows", p.Value, p == Ꮡ(xs, 1).at<nint>(1));
    foreach (var i in range(len(xs))) {
        xs[i].Assign(array<nint>([0, 13, 0]));
    }
    fmt.Println("loop", p.Value, p == Ꮡ(xs, 1).at<nint>(1));

    var ch = new channel<T>(1);
    ch.ᐸꟷ(mk(14));
    p = Ꮡx.at(T.Ꮡarr, 1);
    x.AssignFrom(ᐸꟷ(ch));
    fmt.Println("chan", p.Value, p == Ꮡx.at(T.Ꮡarr, 1));
    ref var z = ref heap(new T(), out var Ꮡz);
    p = Ꮡz.at(T.Ꮡarr, 1);
    (var zᴛ1, _) = (mk(15), 0);
    z.AssignFrom(zᴛ1);
    fmt.Println("tuple", p.Value, p == Ꮡz.at(T.Ꮡarr, 1));
    var hʗ1 = h;
    func([GoFunc("stores.func1")] (ж<T> q) => {
        q.Value.AssignFrom(hʗ1.Value);
    })(Ꮡz);
    fmt.Println("param", p.Value, p == Ꮡz.at(T.Ꮡarr, 1));
    z.arr.Assign(array<nint>([1, 16, 1, 1]));
    fmt.Println("array", p.Value, p == Ꮡz.at(T.Ꮡarr, 1));
}

} // end main_package
