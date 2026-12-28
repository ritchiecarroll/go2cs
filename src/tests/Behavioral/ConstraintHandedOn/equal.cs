namespace go;

using fmt = fmt_package;

partial class main_package {

internal partial interface eqFirst_T<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ :
    eqThird_T
{
    //  Type constraints: ~int | ~int64
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    new @string String();
}

internal static partial @string eqFirst<T>(T a, T b)
    where T : eqFirst_T<T>, new()
{
    return eqSecond(a + b) + a.String();
}

internal static @string eqSecond<T>(T a)
    where T : eqFirst_T<T>, new()
{
    return eqThird(a) + eqThird(a + builtin.ConvertToType<T>(1));
}

internal partial interface eqThird_T /*dyn*/ {
    @string String();
}

internal static partial @string eqThird<T>(T a)
    where T : eqThird_T
{ return "<"u8 + a.String() + ">"u8; }

partial struct eqBox<T>
    where T : eqFirst_T<T>, new()
{
    internal T v;
}

internal static @string show⁔<T>(/*this*/ eqBox<T> b)
    where T : eqFirst_T<T>, new()
{ return eqSecond(b.v); }

partial struct eqNum /*num:nint*/;

internal static @string String(this eqNum n) { return fmt.Sprint("n", (nint)n); }

internal static void equal() { fmt.Println(eqFirst((eqNum)1, (eqNum)2), new eqBox<eqNum>(7).show()); }

} // end main_package
