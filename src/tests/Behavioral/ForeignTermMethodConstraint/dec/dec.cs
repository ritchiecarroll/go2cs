global using Wide = go.ForeignTermMethodConstraint.num_package.Num;

namespace go.ForeignTermMethodConstraint;

using strconv = strconv_package;
using num = go.ForeignTermMethodConstraint.num_package;
using go.ForeignTermMethodConstraint;

partial class dec_package {

partial struct D32 /*num:int32*/;
partial struct D64 /*num:int64*/;
partial struct Pair {
    public int64 Hi, Lo;
}

partial interface Types<ΔT> {
    //  Type constraints: D32 | D64 | Pair
    // Derived operators: none
}

partial interface Ints<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int32 | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
}

partial interface Num<T> 
    /* where T : Types = D32 | D64 | Pair (not a C# clause) */{
    T Add(T _);
    nint Sign();
}

partial interface Named {
    @string Name();
}

partial interface Scaled<T> {
    T Scale(nint n);
}

partial interface All<T> {
    //  Type constraints: Types
    // Derived operators: none
    T Add(T _);
    nint Sign();
}

partial interface Shown<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: Ints
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Name();
}

public partial interface less<T> {
    //  Type constraints: Ints
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    bool Less(T _);
}

internal static D32 Add⁔(/*this*/ D32 d, D32 o) { return d + o; }
internal static D64 Add⁔(/*this*/ D64 d, D64 o) { return d + o; }
internal static Pair Add⁔(/*this*/ Pair p, Pair o) { return new Pair(p.Hi + o.Hi, p.Lo + o.Lo); }
internal static nint Sign⁔(/*this*/ D32 d) { return (nint)d; }
internal static nint Sign⁔(/*this*/ D64 d) { return (nint)d; }
internal static nint Sign⁔(/*this*/ Pair p) { return (nint)p.Hi; }
internal static @string Name⁔(/*this*/ D32 d) { return "D32:"u8 + strconv.Itoa((nint)d); }
internal static @string Name⁔(/*this*/ D64 d) { return "D64:"u8 + strconv.Itoa((nint)d); }
internal static @string Name⁔(/*this*/ Pair p) { return "Pair"; }
internal static D32 Scale⁔(/*this*/ D32 d, nint n) { return d * ((D32)(int32)n); }
internal static D64 Scale⁔(/*this*/ D64 d, nint n) { return d * ((D64)(int64)n); }
internal static bool Less⁔(/*this*/ D32 d, D32 o) { return d < o; }
internal static bool Less⁔(/*this*/ D64 d, D64 o) { return d < o; }

public static partial T Min<T, TΔless>(T a, T b)
    where T : /* Ints */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔless : struct, lessΔshape<T, T>
{
    if (TΔless.Less(b, a)) {
        return b;
    }
    return a;
}

public partial interface Total_T<T> /*dyn*/ {
    //  Type constraints: Types
    // Derived operators: none
    T Add(T _);
}

public static partial T /*t*/ Total<T, TΔTotal_T>(params variadic<T> vsʗp)
    where T : /* Types = D32 | D64 | Pair */ new()
    where TΔTotal_T : struct, Total_TΔshape<T, T>
{
    T t = builtin.GoZero<T>();
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        t = TΔTotal_T.Add(t, v);
    }
    return t;
}

public partial interface Twice_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: Ints
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string Name();
}

public static partial @string Twice<T, TΔTwice_T>(T v)
    where T : /* Ints */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IModulusOperators<T, T, T>, IBitwiseOperators<T, T, T>, IShiftOperators<T, int, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
    where TΔTwice_T : struct, Twice_TΔshape<T>
{
    return TΔTwice_T.Name((v + v));
}

public partial interface Join_T<T> /*dyn*/ :
    Num<T>,
    Named
{
    //  Type constraints: Types
    // Derived operators: none
}

public static partial @string Join<T, TΔJoin_T>(slice<T> vs)
    where T : /* Types = D32 | D64 | Pair */ new()
    where TΔJoin_T : struct, Join_TΔshape<T, T>
{
    @string s = "";
    foreach (var (_, v) in range(vs)) {
        s += TΔJoin_T.Name(v) + ";"u8;
    }
    return s;
}

partial interface Wides<ΔT> {
    //  Type constraints: D32 | Wide
    // Derived operators: none
}

partial interface Number<T> 
    /* where T : Wides = D32 | Wide (not a C# clause) */{
    T Add(T _);
    bool Less(T _);
    @string ΔToString(int32 _);
}

internal static @string ΔToString⁔(/*this*/ D32 d, int32 s) { return strconv.Itoa((nint)d) + "e-"u8 + strconv.Itoa((nint)s); }

public partial interface Max_T<T> /*dyn*/ :
    Number<T>
{
    //  Type constraints: Wides
    // Derived operators: none
}

public static partial T Max<T, TΔMax_T>(T a, T b)
    where T : /* Wides = D32 | Wide */ new()
    where TΔMax_T : struct, Max_TΔshape<T, T>
{
    a = a.ΔCopy();
    b = b.ΔCopy();

    if (TΔMax_T.Less(a, b)) {
        return b;
    }
    return a;
}

partial interface Printed<ΔT> {
    //  Type constraints: Wides
    // Derived operators: none
    @string ΔToString(int32 _);
}

public static partial @string Print<T, TΔPrinted>(T v)
    where T : /* Wides = D32 | Wide */ new()
    where TΔPrinted : struct, PrintedΔshape<T>
{ return "<"u8 + TΔPrinted.ΔToString(v, 1) + ">"u8; }

internal static partial @string both<T, TΔPrinted>(T v)
    where T : /* Wides = D32 | Wide */ new()
    where TΔPrinted : struct, PrintedΔshape<T>
{
    v = v.ΔCopy();

    return Print<T, TΔPrinted>(v) + TΔPrinted.ΔToString(v, 2);
}

public static partial @string PrintTwice<T, TΔPrinted>(T v)
    where T : /* Wides = D32 | Wide */ new()
    where TΔPrinted : struct, PrintedΔshape<T>
{ return both<T, TΔPrinted>(v); }

public static T Keep<T>(T v)
    where T : /* Wides = D32 | Wide */ new()
{
    v = v.ΔCopy();

    return v;
}

} // end dec_package
