namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct thing {
    internal nint n;
    internal @string s;
}

internal static ж<T> clone<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static T getThrough<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    return p.ΔCopy();
}

internal static void setThrough<T>(ж<T> Ꮡp, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    global::go.golib.GoValueAssign.CopyInto(ref p, v);
}

internal static ж<T> cloneRev<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static ж<T> pick<T>(ж<T> a, ж<T> b, bool useA)
    /* where P : *T (erased: P renders as ж<T>) */
{
    if (useA) {
        return a;
    }
    return b;
}

internal static ж<T> cloneChain<T>(ж<T> Ꮡp, nint depth)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    if (depth > 0) {
        return cloneChain<T>(clone<T>(Ꮡp), depth - 1);
    }
    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static void aliasWrite<T>(ж<T> p, T v)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    global::go.golib.GoValueAssign.CopyInto(ref q.ValueSlot, v);
}

internal static T orZero<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        T z = builtin.GoZero<T>();
        return z;
    }
    return p.ΔCopy();
}

partial interface PtrOf<T> {
    //  Type constraints: *T
    // Derived operators: none
}

internal static ж<T> cloneNamed<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

internal static ж<T> cloneEmbedded<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    ref var c = ref heap<T>(p.ΔCopy(), out var Ꮡc);
    return Ꮡc;
}

partial struct ev {
    internal nint n;
}

internal static @string String(this ref ev p) { return fmt.Sprint("ev", p.n); }

internal static @string typeOf(any x) { return fmt.Sprintf("%T"u8, x); }

internal static bool same(any x, any y) { return AreEqual(x, y); }

internal static @string anyType<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(p.OrTypedNil()); }
internal static @string anyTypeBare<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(p.OrTypedNil()); }
internal static bool anySame<T>(ж<T> p, any w)
    /* where P : *T (erased: P renders as ж<T>) */
{ return same(p.OrTypedNil(), w); }
internal static @string viaVariadic<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return fmt.Sprint(p.OrTypedNil()); }
internal static any viaReturn<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return p.OrTypedNil(); }

internal static @string viaAssign<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    any x = p.OrTypedNil();
    return typeOf(x);
}

internal static @string viaAssign2<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    any x = default;
    x = p.OrTypedNil();
    return typeOf(x);
}

internal static @string viaConv<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf((any)p.OrTypedNil()); }
internal static bool viaCmp<T>(ж<T> p, any w)
    /* where P : *T (erased: P renders as ж<T>) */
{ return AreEqual(p.OrTypedNil(), w); }
internal static @string viaElt<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(slice<any>([p.OrTypedNil()])[0]); }
internal partial struct viaField_type /*dyn*/ {
    internal any v;
}

internal static @string viaField<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(new viaField_type(p.OrTypedNil()).v); }
internal static @string viaMapVal<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(new map<nint, any>{[1] = p.OrTypedNil()}[1]); }
internal static nint viaKey<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return new map<any, nint>{[p.OrTypedNil()] = 1}[p.OrTypedNil()]; }
internal static @string viaSend<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var c = new channel<any>(1);
    c.ᐸꟷ(p.OrTypedNil());
    return typeOf(ᐸꟷ(c));
}

internal static @string viaDeref<T>(ж<T> Ꮡp)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ref var p = ref Ꮡp.DerefOrNull();

    _ = p;
    return typeOf(Ꮡp.OrTypedNil());
}

internal static ж<T> idP<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return p; }

internal static @string viaLocalCopy<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    return typeOf(q.OrTypedNil()) + " "u8 + typeOf(idP<T>(q).OrTypedNil());
}

internal static @string viaConvT(ж<ev> p) { return typeOf((any)p.OrTypedNil()); }

internal static U byValU<U>(U u) {
    u = u.ΔCopy();

    return u;
}

internal static ж<T> tpAssign<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    ж<T> z = builtin.GoZero<ж<T>>();
    z = q;
    return z;
}

internal static ж<T> tpAssignParam<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    ж<T> z = builtin.GoZero<ж<T>>();
    z = p;
    return z;
}

internal static slice<ж<T>> tpAppend<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    slice<ж<T>> rp = default;
    rp = append(rp, p, q);
    return rp;
}

internal static ж<T> tpByVal<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var q = p;
    return byValU(q);
}

internal static ж<T> tpByValParam<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return byValU(p); }
internal static @string anyAppend<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return typeOf(append(slice<any>([]), (any)(p.OrTypedNil()))[0]); }

internal static partial void main() {
    ref var t1 = ref heap<thing>(new thing(n: 1, s: "one"), out var Ꮡt1);
    var p1 = clone<thing>(Ꮡt1);
    t1.n = 42;
    fmt.Println(p1.n, p1.s, t1.n);

    ref var n = ref heap<nint>(7, out var Ꮡn);
    var pn = clone<nint>(Ꮡn);
    n = 100;
    fmt.Println(pn.Value, n);

    var g = getThrough<thing>(Ꮡt1);
    fmt.Println(g.n, g.s);

    setThrough(Ꮡn, 55);
    fmt.Println(n);

    var pr = cloneRev<thing>(Ꮡt1);
    pr.n = 9;
    fmt.Println(pr.n, t1.n);

    var pa = pick<thing>(Ꮡt1, p1, true);
    fmt.Println(pa == Ꮡt1, pick<thing>(Ꮡt1, p1, false) == p1);

    var pc = cloneChain<nint>(Ꮡn, 3);
    n = 1000;
    fmt.Println(pc.Value, n);

    aliasWrite(Ꮡn, 77);
    fmt.Println(n);

    fmt.Println(orZero<nint>(nil), orZero<nint>(Ꮡn));

    setThrough<nint>(Ꮡn, 8);
    fmt.Println(n);
    var pf = clone<thing>(Ꮡt1);
    fmt.Println(pf.s);

    var fv = clone<thing>;
    var pv = fv(Ꮡt1);
    t1.s = "changed";
    fmt.Println(pv.s, t1.s);

    var pn1 = cloneNamed<thing>(Ꮡt1);
    var pn2 = cloneEmbedded<thing>(Ꮡt1);
    fmt.Println(pn1.s, pn2.s);

    erasedValues();
    erasedTypeArgs();
    erasedLiterals();
    erasedLocals();
    foldLocals();
    foldRecv();

    var v = Ꮡ(new ev(n: 1));
    fmt.Println("erased into interface", anyType<ev>(v), anyTypeBare<ev>(v), anySame<ev>(v, (any)v.OrTypedNil()), viaVariadic<ev>(v));
    fmt.Println("erased return and assign", typeOf(viaReturn<ev>(v)), viaAssign<ev>(v), viaAssign2<ev>(v), viaConv<ev>(v));
    fmt.Println("erased compare and element", viaCmp<ev>(v, (any)v.OrTypedNil()), viaElt<ev>(v), viaField<ev>(v), viaMapVal<ev>(v), viaKey<ev>(v));
    fmt.Println("erased channel, deref and local", viaSend<ev>(v), viaDeref<ev>(v), viaLocalCopy<ev>(v), viaConvT(v));
    fmt.Println("erased nil into interface", anyType<ev>(nil), anyTypeBare<ev>(nil), typeOf(viaReturn<ev>(nil)));
    fmt.Println("erased nil compared", viaCmp<ev>(nil, default));

    var ap = tpAppend<ev>(v);
    fmt.Println("erased into a type-parameter slot", tpAssign<ev>(v) == v, tpAssignParam<ev>(v) == v, ap[0] == v, ap[1] == v);
    fmt.Println("erased into a type-parameter argument", tpByVal<ev>(v) == v, tpByValParam<ev>(v) == v, anyAppend<ev>(v));
    ж<ev> nv = default;
    var np = tpAppend<ev>(nv);
    fmt.Println("erased nil, type-param slot", tpAssign<ev>(nv) == nil, tpAssignParam<ev>(nv) == nil, np[0] == nil, np[1] == nil);
    fmt.Println("erased nil into a type-parameter argument", tpByVal<ev>(nv) == nil, tpByValParam<ev>(nv) == nil, anyAppend<ev>(nv));
    fmt.Println("erased nil through a type-parameter slot", typeOf(tpByVal<ev>(nv).OrTypedNil()), typeOf(tpAssign<ev>(nv).OrTypedNil()), ((any)np[0].OrTypedNil()) == nil);
}

} // end main_package
