namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;

partial class main_package {

internal static (bool, bool, bool) eqAny<T>(any s, T v) {
    return (AreEqual(s, (v).OrTypedNilOf()), AreEqual((v).OrTypedNilOf(), s), !AreEqual(s, (v).OrTypedNilOf()));
}

internal static @string swGen<T>(any s, T v) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, (v).OrTypedNilOf()): {
        return "v";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil";
    }}

    return "none";
}

internal static @string tagGen<T>(T v, any s) {
    switch (v) {
    case var ᴛ when AreEqual((ᴛ).OrTypedNilOf(), s): {
        return "s";
    }}

    return "none";
}

partial struct set<T, P>
    where P : /* interface{*T; comparable} */ ICorePointer<P, T>
{
    internal P p;
}

internal static (bool, bool) eq<T, P>(this set<T, P> x, any s, P p)
    where P : /* interface{*T; comparable} */ ICorePointer<P, T>
{ return (AreEqual(s, (p).OrTypedNilOf()), AreEqual((p).OrTypedNilOf(), s)); }

internal static @string has<T, P>(this set<T, P> x, any s, P p)
    where P : /* interface{*T; comparable} */ ICorePointer<P, T>
{
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, (p).OrTypedNilOf()) || AreEqual(ᴛ, (x.p).OrTypedNilOf()): {
        return "p";
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return "nil";
    }}

    return "none";
}

internal static (bool, @string) eqStar<T>(any s, ж<T> p) {
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, p.OrTypedNil()): {
        return (AreEqual(s, p.OrTypedNil()), "p");
    }
    case var ᴛ when AreEqual(ᴛ, default): {
        return (AreEqual(s, p.OrTypedNil()), "nil");
    }}

    return (AreEqual(s, p.OrTypedNil()), "none");
}

partial interface num<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

internal static (bool, @string) eqNum<T>(any s, T v)
    where T : /* num */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (s) {
    case var ᴛ when AreEqual(ᴛ, v): {
        return (AreEqual(s, v), "v");
    }}

    return (AreEqual(v, s), "none");
}

internal static (bool, @string) two<T>(T v, T w) {
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, w): {
        return (AreEqual(v, w), "w");
    }}

    return (AreEqual(v, w), "none");
}

internal static Func<any, bool> eqInFunc<T>(T v) {
    v = v.ΔCopy();

    return [GoFunc("eqInFunc[...].func1")] (any s) => AreEqual((v).OrTypedNilOf(), s);
}

internal static partial (bool, @string) eqCalls<T>(Func<T> get, any s) {
    switch (get()) {
    case var ᴛ when AreEqual((ᴛ).OrTypedNilOf(), s): {
        return (AreEqual((get()).OrTypedNilOf(), s), "s");
    }}

    switch (s) {
    case var ᴛ when AreEqual(ᴛ, (get()).OrTypedNilOf()): {
        return (AreEqual(s, (get()).OrTypedNilOf()), "get");
    }}

    return (AreEqual(s, (get()).OrTypedNilOf()), "none");
}

internal static partial void typeParameters() {
    ref var x = ref heap<nint>(1, out var Ꮡx);
    ж<nint> ip = default;
    @unsafe.Pointer np = default;
    ж<sq> none = default;
    channel<nint> nc = default;
    var (ᴛ1, ᴛ2, ᴛ3) = eqAny(ip.OrTypedNil(), ip);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = eqAny(default, ip);
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8, ᴛ9) = eqAny(Ꮡx, ip);
    fmt.Println(ᴛ7, ᴛ8, ᴛ9);
    var (ᴛ10, ᴛ11, ᴛ12) = eqAny(@unsafe.Pointer.OrTypedNil(np), np);
    fmt.Println(ᴛ10, ᴛ11, ᴛ12);
    var (ᴛ13, ᴛ14, ᴛ15) = eqAny(nc, nc);
    fmt.Println(ᴛ13, ᴛ14, ᴛ15);
    var (ᴛ16, ᴛ17, ᴛ18) = eqAny(none.OrTypedNil(), ip);
    fmt.Println(ᴛ16, ᴛ17, ᴛ18);
    var (ᴛ19, ᴛ20, ᴛ21) = eqAny<any>(default, default);
    fmt.Println(ᴛ19, ᴛ20, ᴛ21);
    var (ᴛ22, ᴛ23, ᴛ24) = eqAny<any>(ip.OrTypedNil(), ip.OrTypedNil());
    fmt.Println(ᴛ22, ᴛ23, ᴛ24);
    fmt.Println(swGen(ip.OrTypedNil(), ip), swGen(default, ip), swGen(Ꮡx, Ꮡx), swGen(Ꮡx, ip), swGen<nint>((nint)1, 1), swGen<nint>(default, 1));
    fmt.Println(swGen(@unsafe.Pointer.OrTypedNil(np), np), swGen(nc, nc), swGen(none.OrTypedNil(), none), swGen(none.OrTypedNil(), ip), swGen<any>(default, default), swGen<any>(none.OrTypedNil(), none.OrTypedNil()));
    fmt.Println(tagGen(ip, ip.OrTypedNil()), tagGen(ip, default), tagGen(Ꮡx, Ꮡx), tagGen<nint>(1, (nint)1), tagGen(np, @unsafe.Pointer.OrTypedNil(np)), tagGen(nc, nc), tagGen<any>(default, default));
    var s = new set<nint, ж<nint>>();
    var (ᴛ25, ᴛ26) = s.eq(ip.OrTypedNil(), ip);
    fmt.Println(ᴛ25, ᴛ26);
    var (ᴛ27, ᴛ28) = s.eq(default, ip);
    fmt.Println(ᴛ27, ᴛ28);
    fmt.Println(s.has(ip.OrTypedNil(), ip), s.has(default, ip), s.has(Ꮡx, Ꮡx), s.has(Ꮡx, ip));
    var one = Ꮡ(new sq(1));
    var (ᴛ29, ᴛ30) = eqStar((any)ip.OrTypedNil(), ip);
    fmt.Println(ᴛ29, ᴛ30);
    var (ᴛ31, ᴛ32) = eqStar(default, ip);
    fmt.Println(ᴛ31, ᴛ32);
    var (ᴛ33, ᴛ34) = eqStar(none.OrTypedNil(), ip);
    fmt.Println(ᴛ33, ᴛ34);
    var (ᴛ35, ᴛ36) = eqNum<nint>((nint)1, 1);
    fmt.Println(ᴛ35, ᴛ36);
    var (ᴛ37, ᴛ38) = eqNum((@string)"a", (@string)"a");
    fmt.Println(ᴛ37, ᴛ38);
    var (ᴛ39, ᴛ40) = eqNum<nint>(default, 0);
    fmt.Println(ᴛ39, ᴛ40);
    var (ᴛ41, ᴛ42) = two(ip, ip);
    fmt.Println(ᴛ41, ᴛ42);
    var (ᴛ43, ᴛ44) = two(none, one);
    fmt.Println(ᴛ43, ᴛ44);
    var (ᴛ45, ᴛ46) = two<any>(none.OrTypedNil(), none.OrTypedNil());
    fmt.Println(ᴛ45, ᴛ46);
    var (ᴛ47, ᴛ48) = two<any>(none.OrTypedNil(), ip.OrTypedNil());
    fmt.Println(ᴛ47, ᴛ48);
    var (ᴛ49, ᴛ50) = two<any>(default, ip.OrTypedNil());
    fmt.Println(ᴛ49, ᴛ50);
    var (ᴛ51, ᴛ52) = two<shape>(new sqжshape(none), default);
    fmt.Println(ᴛ51, ᴛ52);
    fmt.Println(eqInFunc(ip)(ip.OrTypedNil()), eqInFunc(ip)(default), eqInFunc(none)(ip.OrTypedNil()), eqInFunc<any>(default)(default));
    var (ᴛ53, ᴛ54) = eqCalls([GoFunc("typeParameters.func1")] ж<nint> () => default, ip.OrTypedNil());
    fmt.Println(ᴛ53, ᴛ54);
    var (ᴛ55, ᴛ56) = eqCalls([GoFunc("typeParameters.func2")] ж<nint> () => default, default);
    fmt.Println(ᴛ55, ᴛ56);
    var (ᴛ57, ᴛ58) = eqCalls([GoFunc("typeParameters.func3")] sq () => new sq(), new sq());
    fmt.Println(ᴛ57, ᴛ58);
    /*<-*/channel<nint> ro = /*<-*/channel<nint>.RecvOnly;
    var (ᴛ59, ᴛ60, ᴛ61) = eqAny(ro.AsRecvOnly(), ro);
    fmt.Println(ᴛ59, ᴛ60, ᴛ61);
    var (ᴛ62, ᴛ63, ᴛ64) = eqAny(nc, ro);
    fmt.Println(ᴛ62, ᴛ63, ᴛ64);
}

} // end main_package
