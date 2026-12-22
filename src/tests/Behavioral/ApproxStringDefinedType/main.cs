namespace go;

using cmp = cmp_package;
using fmt = fmt_package;

partial class main_package {

partial struct Mode /*@string*/;

public static @string String(this Mode m) { return "mode:"u8 + ((@string)m); }

internal static readonly @string c = "on"u8;

internal static bool eqConst<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(t, builtin.StringToType<T>(c)); }

internal static nint length<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(t); }

internal static byte first<T>(T t)
    where T : /* ~string | ~[]byte */ IByteSeq<T, byte>, new()
{ return t[0]; }

partial interface Str<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

internal static bool eqNamed<T>(T a, T b)
    where T : /* Str */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(a, b); }

internal static bool less<T>(T a, T b)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a < b; }

internal static T concat<T>(T a, T b)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

internal static nint runes<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    nint n = 0;
    foreach ((_, _) in t.ToGoString()) {
        n++;
    }
    return n;
}

internal static (byte, T) middle<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (t[1], t[1..3]); }

internal static T fromVar<T>(@string s)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.StringToType<T>(s); }

internal static T konst<T>()
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return builtin.StringToType<T>((@string)"k"u8); }

internal static bool before<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t < builtin.StringToType<T>("m"); }

internal static @string toStr<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t.ToGoString(); }

internal static bool neqConst<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return !AreEqual(t, builtin.StringToType<T>(c)); }

internal static bool neq<T>(T a, T b)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return !AreEqual(a, b); }

internal static T bang<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return t + builtin.StringToType<T>("!"); }

internal static (nint, nint) runeSum<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    nint sum = 0;
    nint last = -1;
    foreach (var (i, r) in t.ToGoString()) {
        sum += (nint)r;
        last = i;
    }
    return (sum, last);
}

internal static @string kind<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (t) {
    case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>(c)): {
        return "const";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>("off"u8)): {
        return "literal";
    }
    default: {
        return "other";
    }}

}

internal static (nint, nint) count<T>(params variadic<T> tsʗp)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var ts = tsʗp.sslice();

    var m = new map<T, nint>{};
    foreach (var (_, t) in range(ts)) {
        m[t]++;
    }
    return (m[builtin.StringToType<T>("on"u8)], len(m));
}

internal static readonly Mode tc = "on"u8;

internal static readonly @string ts = "on";

internal static (bool, bool) typedConst<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (AreEqual(t, builtin.StringToType<T>(tc)), AreEqual(t, builtin.StringToType<T>(ts))); }

internal static nint word<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (t) {
    case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>("on"u8)): {
        return 1;
    }
    case var ᴛ when AreEqual(ᴛ, builtin.StringToType<T>("off"u8)): {
        return 0;
    }}

    return -1;
}

internal static @string num<T>(T v)
    where T : /* ~int | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (v) {
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(5)): {
        return "five";
    }
    case var ᴛ when AreEqual(ᴛ, builtin.ConvertToType<T>(7)): {
        return "seven";
    }}

    return "other";
}

partial interface Str2<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: Str
    // Derived operators: +, ==, !=, <, <=, >, >=
}

partial interface StrCmp<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

internal static bool viaNamed<T>(T t)
    where T : /* Str2 */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(t, builtin.StringToType<T>("on")); }

internal static bool withCmp<T>(T t)
    where T : /* StrCmp */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return !AreEqual(t, builtin.StringToType<T>("on")); }

internal static @string @class<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (ᐧ) {
    case {} when AreEqual(t, builtin.StringToType<T>("a")): {
        return "a";
    }
    case {} when t > builtin.StringToType<T>("m"): {
        return "late";
    }}

    return "early";
}

internal static @string nclass<T>(T v)
    where T : /* ~int | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (ᐧ) {
    case {} when AreEqual(v, builtin.ConvertToType<T>(5)): {
        return "five";
    }
    case {} when v > builtin.ConvertToType<T>(6): {
        return "big";
    }}

    return "small";
}

internal static nint outBytes<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(t.ToSlice()); }

internal static nint outRunes<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(slice<rune>(t.ToGoString())); }

internal static @string outMode<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return ((Mode)t.ToGoString()).String(); }

internal static (nint, byte) outCopy<T>(T t)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    var b = new slice<byte>(3);
    nint n = copy(b, t.ToGoString());
    return (n, b[0]);
}

internal static T lo3<T>(T a, T b)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return min(min(a, b), builtin.StringToType<T>("m"u8)); }

internal static T hi3<T>(T a, T b)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return max(max(a, builtin.StringToType<T>("m"u8)), b); }

internal static T nlo3<T>(T a, T b)
    where T : /* ~int | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return min(min(a, b), builtin.ConvertToType<T>(3)); }

internal static T nhi3<T>(T a, T b)
    where T : /* ~int | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return max(max(a, builtin.ConvertToType<T>(3)), b); }

internal static @string order<T>(T t, nint n)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{
    switch (ᐧ) {
    case {} when AreEqual(builtin.StringToType<T>("c"), t): {
        return "c";
    }
    case {} when (AreEqual(t, builtin.StringToType<T>("d"))) || (n == 1): {
        return "d-or-one";
    }}

    return "none";
}

internal static partial @string show<T>(T t, Func<T, @string> str)
    where T : /* ~string */ IByteSeq<T, byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return str(t) + "/"u8 + t.ToGoString(); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string offˢ = "off"u8;
private static readonly @string abcˢ = "abc"u8;
private static readonly @string hLloˢ = "héllo"u8;
private static readonly @string helloˢ = "hello"u8;

internal static void main() {
    Mode m = (Mode)(@string)"on";
    fmt.Println(eqConst(m), eqConst<Mode>(offˢ), eqConst((@string)"on"));
    fmt.Println(length(m), length(abcˢ));
    fmt.Println(first(m), first(slice<byte>("z"u8)));
    fmt.Println(eqNamed(m, (Mode)(@string)"on"), eqNamed((@string)"a", (@string)"b"));
    fmt.Println(less(m, (Mode)(@string)"zz"), less((@string)"b", (@string)"a"), less<nint>(1, 2));
    fmt.Println(concat(m, (Mode)(@string)"!"), concat((@string)"a", (@string)"b"));
    fmt.Println(runes((Mode)(@string)hLloˢ), runes((@string)"日本"));
    var (b, mid) = middle((Mode)(@string)helloˢ);
    fmt.Println(b, mid, fromVar<Mode>("x"), konst<Mode>(), konst<@string>());
    fmt.Println(before((Mode)(@string)"a"), before((Mode)(@string)"z"), toStr(m));
    fmt.Println(neqConst(m), neqConst(offˢ), neq(m, (Mode)(@string)"on"), neq((@string)"a", (@string)"b"));
    fmt.Println(bang(m), bang((@string)"hi"), before((@string)"a"), toStr((@string)"s"), fromVar<@string>("y"));
    var (ᴛ1, ᴛ2) = runeSum((Mode)(@string)hLloˢ);
    fmt.Println(ᴛ1, ᴛ2);
    var (ᴛ3, ᴛ4) = runeSum((@string)"日本");
    fmt.Println(ᴛ3, ᴛ4);
    fmt.Println(kind(m), kind((Mode)(@string)offˢ), kind((@string)"x"), kind((@string)"on"));
    var (ᴛ5, ᴛ6) = count(m, (Mode)(@string)"on", (Mode)(@string)"x");
    fmt.Println(ᴛ5, ᴛ6);
    var (ᴛ7, ᴛ8) = count((@string)"on", (@string)"y");
    fmt.Println(ᴛ7, ᴛ8);
    var (ᴛ9, ᴛ10) = typedConst(m);
    fmt.Println(ᴛ9, ᴛ10);
    var (ᴛ11, ᴛ12) = typedConst(offˢ);
    fmt.Println(ᴛ11, ᴛ12);
    fmt.Println(eqConst(tc), length(tc), toStr(tc));
    fmt.Println(show<Mode>(m, ((Func<Mode, @string>)(main_package.String))));
    fmt.Println(word(m), word((Mode)(@string)offˢ), word((@string)"x"), num<nint>(5), num(7.0D), num<nint>(2));
    fmt.Println(viaNamed(m), viaNamed((@string)"on"), viaNamed((Mode)(@string)"x"), withCmp(m), withCmp((@string)"x"));
    fmt.Println(@class((Mode)(@string)"a"), @class((@string)"z"), @class(m), nclass<nint>(5), nclass(7.5D), nclass<nint>(1));
    fmt.Println(outBytes((Mode)(@string)hLloˢ), outRunes((Mode)(@string)hLloˢ), outBytes((@string)"ab"), outRunes((@string)"日本"));
    fmt.Println(outMode(m), outMode((@string)"x"));
    var (ᴛ13, ᴛ14) = outCopy((Mode)(@string)helloˢ);
    fmt.Println(ᴛ13, ᴛ14);
    var (ᴛ15, ᴛ16) = outCopy((@string)"z");
    fmt.Println(ᴛ15, ᴛ16);
    fmt.Println(lo3((Mode)(@string)"x", (Mode)(@string)"z"), lo3((@string)"a", (@string)"q"), hi3((Mode)(@string)"a", (Mode)(@string)"b"), hi3((@string)"x", (@string)"c"));
    fmt.Println(nlo3<nint>(5, 9), nlo3(1.5D, 7.0D), nhi3<nint>(1, 2), nhi3(2.5D, 9.0D));
    fmt.Println(order((Mode)(@string)"c", 0), order((@string)"d", 0), order((@string)"x", 1), order((Mode)(@string)"x", 0));
}

} // end main_package
