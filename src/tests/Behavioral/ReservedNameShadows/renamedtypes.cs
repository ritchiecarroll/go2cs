namespace go;

using fmt = fmt_package;

partial class main_package {

internal static nint Len(this ref Δrecord r) { return r.a; }

partial struct Δextension {
    internal nint n;
}

internal static nint Len(this ref Δextension e) { return e.n; }

internal static bool Eq(this ref Δextension e, ж<Δextension> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return e.n == o.n;
}

partial struct ΔMain {
    internal nint n;
}

public static nint Len(this ref ΔMain m) { return m.n; }

public static bool Eq(this ref ΔMain m, ж<ΔMain> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return m.n == o.n;
}

partial struct Δclosed<T> {
    internal slice<T> v;
}

internal static nint Len<T>(this ref Δclosed<T> c) { return len(c.v); }

internal static bool Eq<T>(this ж<Δclosed<T>> Ꮡc, ж<Δclosed<T>> o) { return Ꮡc == o; }

partial struct @lock {
    internal nint n;
}

internal static nint Len(this ref @lock l) { return l.n; }

internal static bool Eq(this ref @lock l, ж<@lock> Ꮡo) {
    ref var o = ref Ꮡo.DerefOrNull();

    return l.n == o.n;
}

partial interface measured {
    nint Len();
}

partial interface Δunion {
    nint Len();
}

partial interface Δnot<T> {
    bool Eq(T _);
}

internal static (T, bool) find<T>(any v) {
    var (found, ok) = v._<T>(ᐧ);
    return (found.ΔCopy(), ok);
}

internal static partial (nint, bool) lengthOf<T, TΔunion>(any v)
    where TΔunion : struct, ΔunionΔshape<T>
{
    var (found, ok) = v._<T>(ᐧ); if (ok) {
        return (TΔunion.Len(found), true);
    }

    return (0, false);
}

internal static T firstOf<T>(params variadic<T> listʗp) {
    var list = listʗp.sslice();

    return list[0].ΔCopy();
}

partial interface counted {
    nint Len();
}

partial interface Δsafe {
    nint Len();
}

internal static partial nint countOf<T>(T v)
    where T : counted
{ return v.Len(); }

internal static partial nint safeCount<T>(T v)
    where T : Δsafe
{ return v.Len(); }

internal static partial bool equal<T>(T a, T b)
    where T : Δnot<T>
{ return a.Eq(b); }

partial struct @internal {
    internal nint n;
}

internal static UntypedInt measure => 100;
internal static UntypedInt grow => 10;

internal static nint measure⁔(/*this*/ main_package.@internal i, nint k) { return i.n * k + (nint)measure; }

internal static void grow⁔(/*this*/ ref main_package.@internal i) { i.n += grow; }

partial interface growing {
    nint measure(nint k);
    void grow();
}

internal static partial nint grown<T>(T v)
    where T : growing
{
    v = v.ΔCopy();

    v.grow();
    return v.measure(1);
}

internal static partial void renamedTypes() {
    var (e, ok) = find<ж<Δextension>>(Ꮡ(new Δextension(1)));
    fmt.Println("extension:", e.Len(), ok);
    (var r, ok) = find<ж<Δrecord>>(Ꮡ(new Δrecord(2)));
    fmt.Println("record:", r.Len(), ok);
    (var m, ok) = find<ж<ΔMain>>(Ꮡ(new ΔMain(3)));
    fmt.Println("Main:", m.Len(), ok);
    (var c, ok) = find<ж<Δclosed<nint>>>(Ꮡ(new Δclosed<nint>([1, 2, 3, 4])));
    fmt.Println("closed:", c.Len(), ok);
    (var none, ok) = find<ж<ΔMain>>(Ꮡ(new Δextension(3)));
    fmt.Println("none:", none == nil, ok);

    var (ᴛ1, ᴛ2) = lengthOf<ж<Δextension>, ΔextensionжunionΔshape>(Ꮡ(new Δextension(5)));
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = lengthOf<ж<Δrecord>, ΔrecordжunionΔshape>(Ꮡ(new Δrecord(6)));
    fmt.Println(ᴛ3, ᴛ4);
    var (ᴛ5, ᴛ6) = lengthOf<ж<ΔMain>, ΔMainжunionΔshape>(Ꮡ(new ΔMain(7)));
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = lengthOf<ж<Δclosed<@string>>, ΔclosedжunionΔshape<@string>>(Ꮡ(new Δclosed<@string>()));
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = lengthOf<ж<@lock>, @lockжunionΔshape>(Ꮡ(new @lock(8)));
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = lengthOf<ж<@lock>, @lockжunionΔshape>(Ꮡ(new ΔMain(8)));
    fmt.Println(ᴛ11, ᴛ12);
    fmt.Println(firstOf(Ꮡ(new Δextension(9))).Len(), firstOf(Ꮡ(new ΔMain(10)), (ж<ΔMain>)(nil)).Len(), firstOf(Ꮡ(new @lock(11))).Len());

    fmt.Println(countOf<Δextensionжcountedᴾ>(Ꮡ(new Δextension(12))), countOf<Δrecordжcountedᴾ>(Ꮡ(new Δrecord(13))), countOf<ΔMainжcountedᴾ>(Ꮡ(new ΔMain(14))), countOf<Δclosedжcountedᴾ<nint>>(c), countOf<lockжcountedᴾ>(Ꮡ(new @lock(15))));
    fmt.Println(safeCount<ΔextensionжΔsafeᴾ>(Ꮡ(new Δextension(12))), safeCount<ΔrecordжΔsafeᴾ>(Ꮡ(new Δrecord(13))), safeCount<ΔMainжΔsafeᴾ>(Ꮡ(new ΔMain(14))), safeCount<ΔclosedжΔsafeᴾ<nint>>(c), safeCount<lockжΔsafeᴾ>(Ꮡ(new @lock(15))));

    fmt.Println(equal<ΔextensionжΔnot>(Ꮡ(new Δextension(1)), Ꮡ(new Δextension(1))), equal<ΔMainжΔnot>(Ꮡ(new ΔMain(1)), Ꮡ(new ΔMain(2))), equal<ΔclosedжΔnot<nint>>(c, c), equal<ΔclosedжΔnot<nint>>(c, Ꮡ(new Δclosed<nint>())),
        equal<lockжΔnot>(Ꮡ(new @lock(1)), Ꮡ(new @lock(1))));

    ref var i = ref heap<@internal>(new @internal(1), out var Ꮡi);
    i.grow();
    (Ꮡi).grow();
    fmt.Println("internal:", i.measure(2), ((Func<@internal, nint, nint>)(main_package.measure⁔))(i, 3), grown<internalжgrowingᴾ>(Ꮡi), i.n);
    var iʗ1 = i;
    var recvʗ1 = i;
    var f = [GoWrapper("internal.measure-fm")] (nint p1) => recvʗ1.measure(p1);
    fmt.Println("internal, method value:", f(1), ((growing)new internalжgrowing(Ꮡi)).measure(0));
}

} // end main_package
