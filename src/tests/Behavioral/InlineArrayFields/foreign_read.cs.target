namespace go;

using fmt = fmt_package;
using mreqn = InlineArrayFields.mreqn_package;
using InlineArrayFields;
using go.arrays;

partial class main_package {

partial struct keyed {
    internal array<byte> a = new(4);
}

partial struct owner {
    internal mreqn.Mreqn req;
    internal mreqn.Rows rows;
    internal @string name;
}

internal static /*[4]*/ array<byte> result(ref owner o) { return o.req.Address.ΔCopy(); }

internal static /*[4]*/ array<byte> /*r*/ named2(ref owner o) {
    array<byte> r = new(4);

    r.Assign(o.req.Address.ΔCopy());
    r[0]++;
    return r;
}

internal static (/*[4]*/ array<byte> r, nint n) tuple(ref owner o) { return (o.req.Address.ΔCopy(), 2); }

internal static /*[4]*/ array<byte> /*r*/ deferred(ref owner o) { array<byte> r = new(4); GoFrame ᒐ = default; try {
    defer([GoFunc("deferred.func1")] () => {
        r[1] = 77;
    }, ref ᒐ);
    r.Assign(o.req.Address.ΔCopy());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }

internal static nint take(/*[4]*/ array<byte> a) {
    a = a.Clone();

    a[0] = 100;
    return (nint)a[0] + (nint)a[1];
}

internal static nint variadic(params variadic<array<byte>> @asʗp) {
    var @as = @asʗp.sslice();

    return len(@as) + (nint)@as[0][0];
}

internal static T generic<T>(T x) {
    x = x.ΔCopy();

    return x;
}

internal static nint /*n*/ sum<E>(/*[4]*/ array<E> a)
    where E : /* ~byte */ IAdditionOperators<E, E, E>, ISubtractionOperators<E, E, E>, IMultiplyOperators<E, E, E>, IDivisionOperators<E, E, E>, IIncrementOperators<E>, IDecrementOperators<E>, IUnaryNegationOperators<E, E>, IModulusOperators<E, E, E>, IBitwiseOperators<E, E, E>, IShiftOperators<E, int, E>, IEqualityOperators<E, E, bool>, IComparisonOperators<E, E, bool>, new()
{
    nint n = default;
    a = a.Clone();

    foreach (var (_, x) in range(a.ΔRangeSnapshot())) {
        n += (nint)builtin.ConvertToUInt64<E>(x);
    }
    return n;
}

internal static partial void foreignReads() { GoFrame ᒐ = default; try {
    ref var o = ref heap<owner>(new owner(name: "x"), out var Ꮡo);
    o.req.Address = new array4<byte>(1, 2, 3, 4);
    o.rows.Cells = new array2<array3<uint16>>(new array3<uint16>(1, 2, 3), new array3<uint16>(4, 5, 6));

    var d = o.req.Address.ΔCopy();
    d[0] = 50;
    array<byte> e = new(4);
    e.Assign(o.req.Address.ΔCopy());
    e[1] = 9;
    array<byte> f = o.req.Address.ΔCopy();
    o.req.Address[3] = 40;
    fmt.Println("variables", d, e, f, o.req.Address.ΔCopy(), len(d));
    fmt.Println("results", result(ref o), named2(ref o), deferred(ref o));
    var (ᴛ1, ᴛ2) = tuple(ref o);
    fmt.Println(ᴛ1, ᴛ2);
    fmt.Println("arguments", take(o.req.Address.ΔCopy()), variadic(o.req.Address.ΔCopy(), d.Clone()), generic(o.req.Address.ΔCopy()), sum(o.req.Address.ΔCopy()), o.req.Address.ΔCopy());

    var (k, k2) = (new keyed(a: o.req.Address.ΔCopy()), new keyed(o.req.Address.ΔCopy()));
    (k.a[0], k2.a[0]) = (8, 9);
    var m = GoReflect.WithMapKeyDims(new map<array<byte>, nint>{[o.req.Address.ΔCopy()] = 5}, 4);
    m[o.req.Address.ΔCopy()]++;
    var l = append(GoReflect.WithElemDims(new array<byte>[]{o.req.Address.ΔCopy(), d.Clone()}.slice(), 4), o.req.Address.ΔCopy());
    l[0][0] = 66;
    var ch = new channel<array<byte>>(1, ChanCargo.Of(null, new nint[] { 4 }));
    ch.ᐸꟷ(o.req.Address.ΔCopy());
    var evalᴛ1 = o.req.Address.ΔCopy();
    var evalᴛ2 = ᐸꟷ(ch);
    var evalᴛ3 = box(o.req.Address.ΔCopy());
    var evalᴛ4 = result(ref o);
    var evalᴛ5 = box(evalᴛ4);
    fmt.Println("elements", k.ΔClone(), k2.ΔClone(), m[evalᴛ1], m.OrTypedNilKeyDims([4L]), l.OrTypedNil(4L), evalᴛ2, AreEqual(evalᴛ3, evalᴛ5));

    var (cells, row) = (o.rows.Cells.ΔSelect(static Δe1 => Δe1.ΔCopy()), o.rows.Cells[1].ΔCopy());
    (cells[1][1], row[0]) = (99, 11);
    fmt.Println("nested", cells, row, o.rows.Cells.ΔSelect(static Δe1 => Δe1.ΔCopy()));

    var arr = array<byte>([1, 2, 3, 40]);
    fmt.Println("compared", o.req.Address.ΔCopy() == arr, arr != o.req.Address.ΔCopy(), o.req.Address == new array4<byte>(1, 2, 3, 40), o.req.Address == o.req.Multiaddr);
    switch (o.req.Address.ΔCopy()) {
    case var ᴛ when ᴛ == array<byte>(4, [1]): {
        fmt.Println("case literal");
        break;
    }
    case var ᴛ when ᴛ == arr: {
        fmt.Println("case variable");
        break;
    }}

    switch (arr) {
    case var ᴛ when ᴛ == o.req.Address.ΔCopy(): {
        fmt.Println("case field");
        break;
    }}

    var cp = new mreqn.Mreqn(Multiaddr: o.req.Address, Ifindex: 1);
    cp.Multiaddr[0] = 5;
    fmt.Println("literal", cp.Multiaddr.ΔCopy(), o.req.Address.ΔCopy());

    var p = Ꮡo.Ꮡreq;
    var (g, n) = (p.Address.ΔCopy(), p.Ifindex);
    g[1]++;
    fmt.Println("pointer", g, n, p.Address.ΔCopy(), /* len(p.Address) */ (nint)4, /* cap(o.rows.Cells[0]) */ (nint)3);

    var q = Ꮡ(new mreqn.Prop(PID: 9));
    var qʗ1 = q;
    [GoFunc("foreignReads.func1")] slice<byte> fill(byte b) {
        qʗ1.Req.Address[0] = b;
        return qʗ1.ᏑReq.ᏑAddress.ΔInlineSlice<byte>()[..2];
    }
    var s = fill(3);
    s[1] = 4;
    ref var v = ref heap(new mreqn.Mreqn(), out var Ꮡv);
    func([GoFunc("foreignReads.func2")] () => {
        var sΔ1 = Ꮡv.ᏑAddress.ΔInlineSlice<byte>()[1..];
        sΔ1[0] = 7;
        fmt.Println("closure", sΔ1, Ꮡv.Value.Address.ΔCopy());
    })();
    fmt.Println("slices", s, q.Req.Address.ΔCopy(), v.Address.ΔCopy());

    defer([GoFunc("foreignReads.func3")] ([GoArrayDims(4)] array<byte> a) => {
        a = a.Clone();
        fmt.Println("deferred", a, Ꮡo.Value.req.Address.ΔCopy());
    }, Ꮡo.Value.req.Address.ΔCopy(), ref ᒐ);
    o.req.Address[0] = 0;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
