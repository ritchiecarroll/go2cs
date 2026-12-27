namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Slice /*[]nint*/;
partial struct Int4 /*[4]nint*/;
/*[4]*/ partial struct Ptr /*ж<array<nint>>*/;
/*[4]*/ partial struct NamedPtr /*ж<Int4>*/;
/*[2]*/ partial struct Bytes /*ж<array<byte>>*/;
/*[0]*/ partial struct Empty /*ж<array<nint>>*/;

partial struct holder {
    internal Ptr p;
    internal slice<Ptr> ps;
}

internal static void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name + ":", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static T core<T>(slice<nint> s)
    where T : /* interface{~*[4]int} */ ICorePointer<T, array<nint>>
{ return T.FromBox(Ꮡ(array<nint>.Alias(s, 4))); }
internal static ж<array<nint>> exact(slice<nint> s)
    /* where T : *[4]int (erased: T renders as ж<array<nint>>) */
{ return Ꮡ(array<nint>.Alias(s, 4)); }
internal static void set<T>(T p)
    where T : /* interface{~*[4]int} */ ICorePointer<T, array<nint>>
{ p.Value.Assign(array<nint>(4, [6, 6, 6])); }

internal static void setExact(ж<array<nint>> Ꮡp)
    /* where T : *[4]int (erased: T renders as ж<array<nint>>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    p.Assign(array<nint>(4, [7, 7]));
}

internal static bool isSecond<T>(T p, slice<nint> s)
    where T : /* ~*[4]int */ ICorePointer<T, array<nint>>
{ return (p?.Box).at<nint>(1) == Ꮡ(s, 1); }

internal static T /*t*/ take<T>(Slice s)
    where T : /* interface{~*go2cs/DefinedArrayPointer.Int4} */ ICorePointer<T, Int4>
{
    T t = builtin.GoZero<T>();

    if (len(s) >= /* len(t) */ 4) {
        t = T.FromBox(Ꮡ((Int4)array<nint>.Alias(s.slice(0, /* len(t) */ 4), 4)));
    }
    return t;
}

internal static Ptr give(slice<nint> s) { return new Ptr(Ꮡ(array<nint>.Alias(s, 4))); }

internal static nint /*n*/ indexes(Ptr p) {
    nint n = default;

    foreach (var i in range(/* p */ 4)) {
        n += i;
    }
    return n;
}

internal static nint /*n*/ products(Ptr p) {
    nint n = default;

    foreach (var (i, v) in range(p.Value)) {
        n += i * v;
    }
    return n;
}

internal static nint /*n*/ coreIndexes<T>(T p, Func<T> f)
    where T : /* interface{~*[4]int} */ ICorePointer<T, array<nint>>
{
    nint n = default;

    foreach (var i in range(/* p */ 4)) {
        n += i;
    }
    foreach (var i in range((f()?.Box), 4)) {
        n += 10 * i;
    }
    return n + 100 * (/* len(p) */ (nint)4);
}

internal static void conversions() {
    var s = new Slice(new nint[]{1, 2, 3, 4, 5}.slice());
    var p = new Ptr(Ꮡ(array<nint>.Alias(s, 4)));
    p.Value[0] = 10;
    fmt.Println(s, p.at<nint>(0) == Ꮡ(s, 0), p.at<nint>(1) != Ꮡ(s, 1), /* len(p) */ (nint)4, /* cap(p) */ (nint)4, p.Value[3]);
    var q = new NamedPtr(Ꮡ((Int4)array<nint>.Alias(s[1..], 4)));
    q.Value[1]++;
    fmt.Println(s, q.Value, q.Value[1..3], p.Value[..2]);
    var b = new Bytes(Ꮡ(array<byte>.Alias(slice<byte>("hey"u8), 2)));
    fmt.Println(b.Value, /* len(b) */ (nint)2);
    var evalᴛ1 = give(s);
    fmt.Println((new Ptr(Ꮡ(array<nint>.Alias(s, 4)))).Value[1], (new Ptr(Ꮡ(array<nint>.Alias(s, 4)))).Value[2], evalᴛ1.Value.Clone());

    slice<nint> none = default;
    fmt.Println(new Empty(array<nint>.AliasPointer(none, 0)) == nil, new Empty(array<nint>.AliasPointer(s[..0], 0)) == nil);
    var noneʗ1 = none;
    @try("nil", [GoFunc("conversions.func1")] () => {
        fmt.Println(new Ptr(Ꮡ(array<nint>.Alias(noneʗ1, 4))));
    });
    var sʗ1 = s;
    @try("short", [GoFunc("conversions.func2")] () => {
        fmt.Println(new Ptr(Ꮡ(array<nint>.Alias(sʗ1[..2], 4))));
    });

    any v = p;
    var (_, isPtr) = v._<Ptr>(ᐧ);
    var (_, isPlain) = v._<ж<array<nint>>>(ᐧ, 4);
    fmt.Println(isPtr, isPlain);
}

internal static void assignments() {
    ref var a = ref heap<array<nint>>(array<nint>(4, [7, 8]), out var Ꮡa);
    var alias = a[..];
    var p = new Ptr(Ꮡa);
    p.Value.Assign(array<nint>(4, [1]));
    fmt.Println(a, alias);

    var t = slice<nint>([1, 2, 3, 4, 5, 6]);
    var h = new holder(p: new Ptr(Ꮡ(array<nint>.Alias(t[1..], 4))), ps: [new Ptr(Ꮡ(array<nint>.Alias(t, 4))), new Ptr(Ꮡ(array<nint>.Alias(t[2..], 4)))]);
    h.p.Value.Assign(array<nint>([3, 1, 4, 1]));
    h.ps[1].Value.Assign(array<nint>([5, 9, 2, 6]));
    fmt.Println(t, h.p.Value, h.ps[0].Value, h.p.at<nint>(1) == Ꮡ(t, 2), h.ps[1].at<nint>(0) != Ꮡ(t, 2));
    var x = h.p.Value.Clone();
    nint y = 1;
    ref var hᴛ1 = ref h.p.Value;
    (var hᴛ2, nint yᴛ1) = (new nint[]{}.array(4), 2);
    hᴛ1.Assign(hᴛ2);
    y = yᴛ1;
    fmt.Println(t, x, y);
    foreach (var (_, vᴛ1) in range(GoReflect.WithElemDims(new array<nint>[]{array<nint>(4, [1]), array<nint>(4, [2])}.slice(), 4))) {
        h.p.Value.Assign(vᴛ1);

    }
    fmt.Println(t);
    var ch = new channel<array<nint>>(1, ChanCargo.Of(null, new nint[] { 4 }));
    ch.ᐸꟷ(array<nint>(4, [8]));
    var chᴛ1 = ch;
    switch (select(ᐸꟷ(chᴛ1, ꓸꓸꓸ))) {
    case 0 when chᴛ1.ꟷᐳ(out var hᴛ3): {
        h.p.Value.Assign(hᴛ3);
        break;
    }}
    fmt.Println(t);
}

internal static void typeParameters() {
    var t = slice<nint>([1, 2, 3, 4, 5, 6]);
    var c = core<Ptr>(t);
    c.Value[1] = 20;
    var d = core<ж<array<nint>>>(t);
    d.Value[2] = 30;
    var e = take<NamedPtr>(t);
    e.Value[3] = 40;
    var f = exact(t);
    f.Value[0] = 50;
    var evalᴛ1 = isSecond(c, t);
    var evalᴛ2 = t[1..];
    var evalᴛ3 = isSecond(d, evalᴛ2);
    fmt.Println(t, c.Value.Clone(), d.Value.Clone(), e.Value.Clone(), f.Value.Clone(), evalᴛ1, evalᴛ3);
    set(c);
    fmt.Println(t);
    setExact(d);
    fmt.Println(t);
    var tʗ1 = t;
    @try("short", [GoFunc("typeParameters.func1")] () => {
        fmt.Println(core<Ptr>(tʗ1[..3]));
    });
    var tʗ2 = t;

    fmt.Println(coreIndexes(c, [GoFunc("typeParameters.func2")] Ptr () => give(tʗ2)), coreIndexes(d, [GoFunc("typeParameters.func3")] [return: GoSigDims("func()([4])")] ж<array<nint>> () => ж<array<nint>>.NilBoxOfDims(4L)));
}

internal static void ranges() {
    var t = slice<nint>([3, 1, 4, 1, 5]);
    Ptr none = default;
    nint n = 0;
    foreach (var i in range(/* none */ 4)) {
        n += i;
    }
    foreach (var i in range(/* Ptr(t[:1]) */ 4)) {
        n += i;
    }
    foreach (var _ᴛ1 in range<array<nint>>(give(t), 4)) {
        n++;
    }
    var tʗ1 = t;
    foreach (var i in range<Int4>(func([GoFunc("ranges.func1")] NamedPtr () => {
        fmt.Println("called");
        return new NamedPtr(Ꮡ((Int4)array<nint>.Alias(tʗ1, 4)));
    })(), 4)) {
        n += i;
    }
    fmt.Println(n, /* len(Ptr(t[:1])) */ (nint)4, indexes(none), indexes(give(t)), products(give(t)));
    var noneʗ1 = none;
    @try("range", [GoFunc("ranges.func2")] () => {
        fmt.Println(products(noneʗ1));
    });
}

internal static void main() {
    conversions();
    assignments();
    typeParameters();
    ranges();
}

} // end main_package
