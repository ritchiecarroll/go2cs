global using CmpAlias = go.comparable;
global using AnyAlias = object;
global using CmpIfaceAlias = go.main_package.Cmp;
global using Cmp2 = go.main_package.Cmp;
global using NumAlias = go.main_package.Number;
global using Stringish = go.fmt_package.Stringer;
global using NumStringAlias = go.main_package.NumString;

namespace go;

using fmt = fmt_package;
using strconv = strconv_package;
using cmplib = ConstraintAliases.cmplib_package;
using ConstraintAliases;

partial class main_package {

partial interface Cmp {
}

partial interface Number<ΔT> /*operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

partial struct Celsius /*num:nint*/;

public static @string String(this Celsius c) { return strconv.Itoa((nint)c) + "C"u8; }

partial interface NumString<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

partial struct label {
    internal @string s;
}

internal static @string String(this ref label l) { return "<"u8 + l.s + ">"u8; }

internal static bool eqAlias<T>(T a, T b)
    where T : CmpAlias
{ return AreEqual(a, b); }

internal static @string show<T>(T v)
    where T : AnyAlias
{
    v = v.ΔCopy();

    return fmt.Sprint((v).OrTypedNilOf());
}

internal static bool eqWrap<T>(T a, T b)
    where T : /* interface{comparable} */ interface{comparable}, new()
{ return AreEqual(a, b); }

internal static bool eqWrapAlias<T>(T a, T b)
    where T : /* interface{ConstraintAliases.CmpAlias} */ new()
{ return AreEqual(a, b); }

internal static bool eqNamed<T>(T a, T b)
    where T : /* Cmp */ Cmp, new()
{ return AreEqual(a, b); }

internal static bool eqNamedAlias<T>(T a, T b)
    where T : CmpIfaceAlias
{ return AreEqual(a, b); }

internal static bool eqDefined<T>(T a, T b)
    where T : /* Cmp2 */ Cmp2, new()
{ return AreEqual(a, b); }

internal static T sum<T>(T a, T b)
    where T : NumAlias
{ return a + b; }

internal static T sumInline<T>(T a, T b)
    where T : cmplib.Num
{ return a + b; }

internal static @string str<T>(T v)
    where T : Stringish
{ return v.String(); }

internal static @string describe<T>(T v)
    where T : NumStringAlias
{ return (v + builtin.ConvertToType<T>(1)).String(); }

internal static @string describeInline<T>(T v)
    where T : cmplib.NumStr
{ return (v * builtin.ConvertToType<T>(2)).String(); }

partial struct set<K> /*map[K, bool]*/
    where K : CmpAlias;

internal static void add<K>(this set<K> s, K k)
    where K : CmpAlias
{
    k = k.ΔCopy();

    s[k] = true;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string sevenˢ = "seven"u8;

internal static void main() {
    var s = new set<@string>(new map<@string, bool>{});
    s.add((@string)"a");
    s.add((@string)"a");
    var p = Ꮡ(new label("x"));
    fmt.Println(eqAlias<nint>(1, 1), eqAlias((@string)"a", (@string)"b"), show<nint>(7), show(sevenˢ));
    fmt.Println(eqWrap<nint>(1, 2), eqWrapAlias(p, p), eqNamed<nint>(3, 3), eqNamedAlias((@string)"x", (@string)"x"), eqDefined(2.5D, 2.5D));
    fmt.Println(sum<nint>(1, 2), sum(1.5D, (float64)2D), sumInline<nint>(3, 4), len(s));
    fmt.Println(str((Celsius)21), str<labelжStringerᴾ>(p), describe((Celsius)9), describeInline((Celsius)4));
    fmt.Println(cmplib.Has(slice<@string>(["a", "b"]), (@string)"b"), cmplib.Has(slice<ж<label>>([p]), Ꮡ(new label("x"))));
}

} // end main_package
