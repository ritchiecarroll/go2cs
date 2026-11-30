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
}

} // end main_package
