namespace go;

using cmp = cmp_package;
using fmt = fmt_package;

partial class main_package {

partial struct Mode /*@string*/;

public static @string String(this Mode m) { return "mode:"u8 + ((@string)m); }

internal static readonly @string c = "on"u8;

internal static bool eqConst<T>(T t)
    where T : /* ~string */ ISlice<byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(t, c); }

internal static nint length<T>(T t)
    where T : /* ~string */ ISlice<byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return len(t); }

internal static byte first<T>(T t)
    where T : /* ~string | ~[]byte */ IByteSeq<T, byte>, new()
{ return t[0]; }

partial interface Str<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
}

internal static bool eqNamed<T>(T a, T b)
    where T : /* Str */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return AreEqual(a, b); }

internal static bool less<T>(T a, T b)
    where T : /* cmp.Ordered */ IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a < b; }

partial interface Stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

internal static @string show<T>(T t)
    where T : Stringer<T>, new()
{ return t.String() + "/"u8 + new @string(t); }

internal static T concat<T>(T a, T b)
    where T : /* ~string */ ISlice<byte>, IAdditionOperators<T, T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return a + b; }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string offˢ = "off"u8;
private static readonly @string abcˢ = "abc"u8;

internal static void main() {
    Mode m = (Mode)(@string)"on";
    fmt.Println(eqConst(m), eqConst<Mode>(offˢ), eqConst((@string)"on"));
    fmt.Println(length(m), length(abcˢ));
    fmt.Println(first(m), first(slice<byte>("z"u8)));
    fmt.Println(eqNamed(m, (Mode)(@string)"on"), eqNamed((@string)"a", (@string)"b"));
    fmt.Println(less(m, (Mode)(@string)"zz"), less((@string)"b", (@string)"a"), less<nint>(1, 2));
    fmt.Println(show(m));
    fmt.Println(concat(m, (Mode)(@string)"!"), concat((@string)"a", (@string)"b"));
}

} // end main_package
