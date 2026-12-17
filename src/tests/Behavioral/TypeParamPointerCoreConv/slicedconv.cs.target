namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint sliceOther(slice<ж<array<nint>>> ps, ref ж<array<nint>> pp, map<@string, ж<array<nint>>> m)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    var s = ps[0][..];
    s[0] = 41;
    var t = (pp)[1..];
    t[0] = 42;
    var u = reachSame(ps[0])[2..];
    u[0]++;
    var v = m["a"][..2];
    v[1] += 10;
    var q = ps[0];
    var w = q.slice(0, 1, 2);
    w[0]--;
    return len(s) + len(t) + len(u) + len(v) + cap(w);
}

internal static nint sliceOwn(ж<array<nint>> Ꮡp)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var s = p[..];
    s[0] = 43;
    return len(s) + len(p[1..]);
}

internal static nint sliceTildeBoth<P>(P p, slice<P> ps)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    var s = p.Value[..];
    s[0] = 44;
    var t = ps[0].Value[1..];
    t[0] = 45;
    return len(s) + len(t);
}

internal static nint convPlain(ж<array<nint>> Ꮡp)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ((ж<array<nint>>)(p)).Value[1] = 41;
    var q = (ж<array<nint>>)(p);
    q.Value[2] += 5;
    return ((ж<array<nint>>)(p)).Value[1] + 3;
}

internal static nint convOther(slice<ж<array<nint>>> ps)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ((ж<array<nint>>)(ps[0])).Value[0] = 7;
    return ((ж<array<nint>>)(ps[0])).Value[0];
}

internal static nint convSame(ж<array<nint>> p)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    (((ж<array<nint>>)p)).Value[2] = 46;
    return (((ж<array<nint>>)p)).Value[2];
}

internal static nint convTilde<P>(P p)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    ((ж<array<nint>>)(p)).Value[0] = 9;
    return ((ж<array<nint>>)(p)).Value[0];
}

internal static nint viaTaken(ж<array<nint>> Ꮡp, ж<array<nint>> o)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();
    ref var p = ref heap(pʗp, out var Ꮡp);

    var pp = Ꮡp;
    p[1] = 190;
    p[1] += 2;
    (pp.ValueSlot).Value[2]--;
    pp.ValueSlot = o;
    p[0] = 33;
    return p[0] + (pp.ValueSlot).Value[0];
}

internal static nint takenPlain(/*[3]*/ ж<array<nint>> pʗp, /*[3]*/ ж<array<nint>> o) {
    ref var p = ref heap(pʗp, out var Ꮡp);

    var pp = Ꮡp;
    p.Value[1] = 190;
    p.Value[1] += 2;
    (pp.ValueSlot).Value[2]--;
    pp.ValueSlot = o;
    p.Value[0] = 33;
    return p.Value[0] + (pp.ValueSlot).Value[0];
}

internal static nint takenNested(ж<array<array<nint>>> Ꮡp, ж<array<array<nint>>> o)
    /* where P : *[2][3]int (erased: P renders as ж<array<array<nint>>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();
    ref var p = ref heap(pʗp, out var Ꮡp);

    var pp = Ꮡp;
    var q = Ꮡp.at<array<nint>>(1).at<nint>(2);
    q.Value = 5;
    p[0][1] += 2;
    (pp.ValueSlot).Value[0][0]--;
    pp.ValueSlot = o;
    var r = Ꮡp.at<array<nint>>(1).at<nint>(2);
    r.Value = 6;
    return p[1][2] + q.Value;
}

internal static void slicedConv() {
    ref var x = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡx);
    ref var y = ref heap<array<nint>>(array<nint>([4, 5, 6]), out var Ꮡy);
    ref var z = ref heap<array<nint>>(array<nint>([7, 8, 9]), out var Ꮡz);
    ref var px = ref heap<ж<array<nint>>>(Ꮡx, out var Ꮡpx);
    fmt.Println("slice", sliceOther(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡx]), 3), ref px, GoReflect.WithMapElemDims(new map<@string, ж<array<nint>>>{["a"] = Ꮡz}, 3)), x.Clone(), z.Clone());
    fmt.Println("sliceOwn", sliceOwn(Ꮡx), x.Clone());
    fmt.Println("sliceTildeBoth", sliceTildeBoth(Ꮡx, GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡy]), 3)), x.Clone(), y.Clone());
    fmt.Println("convPlain", convPlain(Ꮡx), x.Clone());
    fmt.Println("convOther", convOther(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡy]), 3)), y.Clone());
    fmt.Println("convSame", convSame(Ꮡx), x.Clone());
    fmt.Println("convTilde", convTilde(Ꮡz), z.Clone());
    ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡa);
    ref var b = ref heap<array<nint>>(array<nint>([4, 5, 6]), out var Ꮡb);
    fmt.Println("taken", viaTaken(Ꮡa, Ꮡb), a.Clone(), b.Clone());
    fmt.Println("takenPlain", takenPlain(Ꮡa, Ꮡb), a.Clone(), b.Clone());
    ref var g = ref heap<array<array<nint>>>(new array<nint>[]{array<nint>([1, 2, 3]), array<nint>([4, 5, 6])}.array(), out var Ꮡg);
    ref var h = ref heap<array<array<nint>>>(new array<nint>[]{array<nint>([10, 20, 30]), array<nint>([40, 50, 60])}.array(), out var Ꮡh);
    fmt.Println("takenNested", takenNested(Ꮡg, Ꮡh), g.Clone(), h.Clone());
}

} // end main_package
