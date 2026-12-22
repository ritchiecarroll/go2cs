namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct nestCell {
    internal array<nint> @in = new(2);
}

internal static void nestAddr<P>(P p)
    where P : /* ~*[2][3]int */ ICorePointer<P, array<array<nint>>>
{
    var q = (p?.Box).at<array<nint>>(1).at<nint>(2);
    q.Value = 7;
}

internal static void nestAddrExact(ж<array<array<nint>>> p)
    /* where P : *[2][3]int (erased: P renders as ж<array<array<nint>>>) */
{
    var q = p.at<array<nint>>(1).at<nint>(2);
    q.Value = 8;
    var r = p.at<array<nint>>(0).at<nint>(1);
    r.Value += 1;
}

internal static void nestField<P>(P p)
    where P : /* ~*[2]go2cs/TypeParamPointerCoreConv.nestCell */ ICorePointer<P, array<nestCell>>
{
    var q = (p?.Box).at<nestCell>(1).at(nestCell.Ꮡin, 0);
    q.Value = 5;
}

internal static void nestFieldExact(ж<array<nestCell>> p)
    /* where P : *[2]nestCell (erased: P renders as ж<array<nestCell>>) */
{
    var q = p.at<nestCell>(1).at(nestCell.Ꮡin, 1);
    q.Value = 6;
}

internal static void nestThree(ж<array<array<array<nint>>>> p)
    /* where P : *[2][2][2]int (erased: P renders as ж<array<array<array<nint>>>>) */
{
    var q = p.at<array<array<nint>>>(1).at<array<nint>>(0).at<nint>(1);
    q.Value = 3;
}

internal static void nestThreeTilde<P>(P p)
    where P : /* ~*[2][2][2]int */ ICorePointer<P, array<array<array<nint>>>>
{
    var q = (p?.Box).at<array<array<nint>>>(0).at<array<nint>>(1).at<nint>(1);
    q.Value = 4;
}

internal static (nint, nint) reachIndex(slice<ж<array<nint>>> ps, ref ж<array<nint>> pp)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ps[0].Value[1] = 50;
    (pp).Value[2] = 9;
    ps[0].Value[1] += 2;
    (pp).Value[0]--;
    var r = ps[0].at<nint>(1);
    r.Value *= 10;
    return (ps[0].Value[1] + (pp).Value[1] + (pp).Value[2], /* len(ps[0]) */ 3 + /* len(*pp) */ 3);
}

internal static ж<array<nint>> reachSame(ж<array<nint>> p)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{ return p; }

internal static nint reachCall(ж<array<nint>> p, map<@string, ж<array<nint>>> m)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    m["a"].Value[0] = 3;
    return reachSame(p).Value[1] + m["a"].Value[2] + m["a"].Value[0];
}

internal static nint reachLocal(ж<array<nint>> Ꮡp)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    var q = Ꮡp;
    q.Value[0] = 4;
    return q.Value[0] + p[0];
}

partial struct reachHolder<P>
    where P : /* *[3]int */ ICorePointer<P, array<nint>>
{
    internal P p;
}

internal static nint reachField(reachHolder<ж<array<nint>>> h)
    /* where P : *[3]int (erased: P renders as ж<array<nint>>) */
{
    h.p.Value[1] = 77;
    return h.p.Value[1];
}

internal static nint reachFieldElem(slice<ж<array<nestCell>>> ps)
    /* where P : *[2]nestCell (erased: P renders as ж<array<nestCell>>) */
{
    ps[0].Value[1].@in[0] = 9;
    var q = ps[0].at<nestCell>(1).at(nestCell.Ꮡin, 1);
    q.Value = 10;
    return ps[0].Value[1].@in[0] + ps[0].Value[1].@in[1];
}

internal static nint reachTilde<P>(slice<P> ps, ref P pp)
    where P : /* ~*[3]int */ ICorePointer<P, array<nint>>
{
    var q = ps[0];
    q.Value[0] = 70;
    (pp).Value[2] = 11;
    return q.Value[0] + ps[0].Value[0] + (pp).Value[2];
}

internal static void nestedIndex() {
    ref var a = ref heap(new array<array<nint>>(2, () => new(3)), out var Ꮡa);
    nestAddr(Ꮡa);
    nestAddrExact(Ꮡa);
    ref var c = ref heap(new array<nestCell>(2, () => new()), out var Ꮡc);
    nestField(Ꮡc);
    nestFieldExact(Ꮡc);
    ref var t = ref heap(new array<array<array<nint>>>(2, () => new(2, () => new(2))), out var Ꮡt);
    nestThree(Ꮡt);
    nestThreeTilde(Ꮡt);
    fmt.Println(a, c, t);

    ref var x = ref heap<array<nint>>(array<nint>([1, 2, 3]), out var Ꮡx);
    ref var y = ref heap<array<nint>>(array<nint>([4, 5, 6]), out var Ꮡy);
    ref var py = ref heap<ж<array<nint>>>(Ꮡy, out var Ꮡpy);
    var (s, n) = reachIndex(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡx]), 3), ref py);
    fmt.Println(s, n, x, y);
    fmt.Println(reachCall(Ꮡx, GoReflect.WithMapElemDims(new map<@string, ж<array<nint>>>{["a"] = Ꮡy}, 3)), y.Clone());
    fmt.Println(reachLocal(Ꮡx), x.Clone());
    fmt.Println(reachField(new reachHolder<ж<array<nint>>>(Ꮡx)), x.Clone());
    ref var d = ref heap(new array<nestCell>(2, () => new()), out var Ꮡd);
    fmt.Println(reachFieldElem(GoReflect.WithElemDims(slice<ж<array<nestCell>>>([Ꮡd]), 2)), d.Clone());
    fmt.Println(reachTilde(GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡx]), 3), ref py), x.Clone(), y.Clone());
}

} // end main_package
