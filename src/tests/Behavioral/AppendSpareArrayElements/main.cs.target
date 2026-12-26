namespace go;

using fmt = fmt_package;
using slices = slices_package;
using iter = iter_package;

partial class main_package {

partial struct pair /*[2]nint*/;

partial struct cell {
    internal array<nint> at = new(2);
    internal @string name;
}

partial struct board {
    /*embed*/ internal cell cell;
    internal array<array<nint>> rows = new(2, () => new(3));
}

internal static void spare() {
    var s = append(GoReflect.WithElemDims(new array<nint>[]{}.slice(), 2), array<nint>([1, 1]), array<nint>([2, 2]), array<nint>([3, 3]));
    s = append(s, array<nint>([4, 4]));
    fmt.Println("spare", len(s), cap(s), (GoReflect.WithElemDims(s.slice(0, cap(s)), 2)).OrTypedNil(2L));
    s = GoReflect.WithElemDims(s.slice(0, cap(s)), 2);
    s[5][1] = 9;
    fmt.Println("write", s.OrTypedNil(2L), /* len(s[4]) */ (nint)2);

    slice<array<nint>> one = default;
    foreach (var i in range(5)) {
        one = append(one, array<nint>(3, [i]));
    }
    fmt.Println("nil slice", cap(one), (GoReflect.WithElemDims(one.slice(0, cap(one)), 3)).OrTypedNil(3L));
}

internal static slice<array<nint>> growByReslice(slice<array<nint>> s) {
    if (len(s) < cap(s)) {
        return GoReflect.WithElemDims(s.slice(0, len(s) + 1), 2);
    }
    return append(s, new nint[]{}.array(2));
}

internal static void reuse() {
    slice<array<nint>> s = default;
    foreach (var i in range(6)) {
        s = growByReslice(s);
        s[len(s) - 1][0] += i + 1;
    }
    fmt.Println("reslice or append", s.OrTypedNil(2L));
}

internal static void intoSpare() {
    var s = append(slice<array<nint>>(default), array<nint>([1, 1]), array<nint>([2, 2]), array<nint>([3, 3]));
    s = append(s, array<nint>([4, 4]));
    var full = GoReflect.WithElemDims(s.slice(0, cap(s)), 2);
    var (view, p) = (full[4][..], Ꮡ(full, 5));
    var t = append(s, array<nint>([5, 50]), array<nint>([6, 60]));
    fmt.Println("into spare", view, p.Value, t.OrTypedNil(2L));
    view[0] = 55;
    p.Value[1] = 66;
    fmt.Println("shared", t[4], t[5], full[4], full[5]);
    var v = array<nint>([7, 7]);
    var u = append(s, v.Clone());
    v[0] = 70;
    fmt.Println("argument kept", u[4], view, v);
    var w = append(GoReflect.WithElemDims(s.slice(0, 4, 4), 2), array<nint>([8, 8]));
    w[0][0] = 80;
    fmt.Println("detached", s[0], view, w[4], GoReflect.WithElemDims(w.slice(0, cap(w)), 2)[5]);
}

internal static void fromMake() {
    var s = GoReflect.WithElemDims(new slice<array<nint>>(2, () => new(2), 3), 2);
    s[1][1] = 5;
    s = append(s, array<nint>([1, 1]), array<nint>([2, 2]));
    s = GoReflect.WithElemDims(s.slice(0, cap(s)), 2);
    s[len(s) - 1][0] = 3;
    fmt.Println("from make", len(s), s.OrTypedNil(2L));
    var e = GoReflect.WithElemDims(new slice<array<nint>>(0, () => new(2), 2), 2);
    e = appendꓸꓸꓸ(e, GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(2)), 2));
    e[2][1] = 1;
    e = GoReflect.WithElemDims(e.slice(0, cap(e)), 2);
    fmt.Println("zeros appended", len(e), e.OrTypedNil(2L));
}

internal static void structs() {
    slice<cell> s = default;
    foreach (var i in range(5)) {
        s = append(s, new cell(array<nint>([i, i]), "c"));
    }
    s = s.slice(0, cap(s));
    s[len(s) - 1].at[1] = 7;
    fmt.Println("struct", len(s), s[4..]);

    var b = append(slice<board>(default), new board(), new board(), new board());
    b = append(b, new board());
    b = b.slice(0, cap(b));
    b[len(b) - 1].rows[1][2] = 4;
    b[len(b) - 1].at[0] = 3;
    fmt.Println("embedded", len(b), b[len(b) - 1]);
}

internal static void nested() {
    var s = append(GoReflect.WithElemDims(new array<array<nint>>[]{}.slice(), 2, 3), new array<nint>[]{array<nint>(3, [1]), array<nint>(3, [2])}.array(), new array<nint>[]{array<nint>(3, [3]), array<nint>(3, [4])}.array(), new array<nint>[]{}.array(2, () => new(3)));
    s = append(s, new array<nint>[]{array<nint>(3, [5])}.array(2, () => new(3)));
    s = GoReflect.WithElemDims(s.slice(0, cap(s)), 2, 3);
    s[len(s) - 1][1][2] = 6;
    fmt.Println("nested", len(s), (GoReflect.WithElemDims(s[3..], 2, 3)).OrTypedNil(2L, 3L));

    var n = append(slice<pair>(default), new pair(new nint[]{1}.array(2)), new pair(new nint[]{2}.array(2)), new pair(new nint[]{3}.array(2)));
    n = append(n, new pair(new nint[]{4}.array(2)));
    n = GoReflect.WithElemDims(n.slice(0, cap(n)), 2);
    n[len(n) - 1][1] = 5;
    fmt.Println("named", len(n), n);

    var z = append(slice<array<nint>>(default), new nint[]{}.array(), new nint[]{}.array());
    fmt.Println("empty", len(z), cap(z), z.OrTypedNil(0L));
}

internal static void library() {
    var s = slices.Grow<slice<array<nint>>, array<nint>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1])}.slice(), 2), 4);
    s = GoReflect.WithElemDims(s.slice(0, cap(s)), 2);
    s[len(s) - 1][0] = 2;
    fmt.Println("grow", len(s), s.OrTypedNil(2L));

    var t = slices.Insert(GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1]), array<nint>([2, 2])}.slice(), 2), 1, array<nint>([8, 8]), array<nint>([9, 9]));
    fmt.Println("insert", len(t), t.OrTypedNil(2L));
    t = GoReflect.WithElemDims(t.slice(0, cap(t)), 2);
    t[len(t) - 1][1] = 7;
    fmt.Println("insert spare", len(t), t.OrTypedNil(2L));

    var r = GoReflect.WithElemDims(new slice<array<nint>>(3, () => new(2), 6), 2);
    (r[0][0], r[2][0]) = (1, 3);
    var tail = GoReflect.WithElemDims(r[..4], 2)[3][..];
    r = slices.Insert(r, 1, array<nint>([5, 5]));
    tail[1] = 4;
    fmt.Println("insert in place", r.OrTypedNil(2L), (GoReflect.WithElemDims(r[..6], 2)).OrTypedNil(2L));

    var d = slices.Delete<slice<array<nint>>, array<nint>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>(2, [1]), array<nint>(2, [2]), array<nint>(2, [3])}.slice(), 2), 0, 2);
    d = GoReflect.WithElemDims(d[..3], 2);
    d[2][1] = 1;
    fmt.Println("delete", d.OrTypedNil(2L));

    var c = slices.Concat<slice<array<nint>>, array<nint>>(GoReflect.WithElemDims(new array<nint>[]{array<nint>(2, [1]), array<nint>(2, [2])}.slice(), 2), GoReflect.WithElemDims(new array<nint>[]{array<nint>(2, [3])}.slice(), 2));
    c = GoReflect.WithElemDims(c.slice(0, cap(c)), 2);
    fmt.Println("concat", len(c), len(c[len(c) - 1]));

    var g = slices.Grow<slice<cell>, cell>(slice<cell>(default), 3)[..3];
    g[2].at[1] = 1;
    fmt.Println("grow nil of struct", g);
}

internal static void spread() {
    var from = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 1]), array<nint>([2, 2]), array<nint>([3, 3])}.slice(), 2);
    var s = appendꓸꓸꓸ(GoReflect.WithElemDims(new array<nint>[]{array<nint>([0, 0]), array<nint>([0, 1])}.slice(), 2), from);
    s = append(s, from[0].Clone());
    s = GoReflect.WithElemDims(s.slice(0, cap(s)), 2);
    s[2][0] = 100;
    s[len(s) - 1][1] = 5;
    fmt.Println("spread", len(s), s.OrTypedNil(2L), from.OrTypedNil(2L));
    var i = slices.Collect(slices.Values<slice<array<nint>>, array<nint>>(from));
    i = GoReflect.WithElemDims(i.slice(0, cap(i)), 2);
    fmt.Println("collect", len(i), i.OrTypedNil(2L));
}

internal static void others() {
    var a = append(slice<nint>(default), (nint)1, (nint)2, (nint)3);
    var b = append(slice<@string>(default), (@string)"a", (@string)"b", (@string)"c");
    var c = append(slice<ж<array<nint>>>(default), (ж<array<nint>>)(nil), (ж<array<nint>>)(nil), (ж<array<nint>>)(nil));
    c = append(c, Ꮡ(array<nint>([1, 2])));
    var d = append(slice<slice<array<nint>>>(default), (slice<array<nint>>)(default), GoReflect.WithElemDims(new array<nint>[]{array<nint>(2, [1])}.slice(), 2), (slice<array<nint>>)(default));
    fmt.Println("others", a.slice(0, cap(a)), len(b.slice(0, cap(b))), (GoReflect.WithElemDims(GoReflect.WithElemDims(c.slice(0, cap(c)), 2)[4..], 2)).OrTypedNil(2L), (GoReflect.WithElemDims(d.slice(0, cap(d)), 2)).OrTypedNil(2L));
}

internal static void main() {
    spare();
    reuse();
    intoSpare();
    fromMake();
    structs();
    nested();
    library();
    spread();
    others();
}

} // end main_package
