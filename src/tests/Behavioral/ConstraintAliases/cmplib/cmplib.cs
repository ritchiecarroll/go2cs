global using Key = go.comparable;
global using Num = go.ConstraintAliases.cmplib_package.Numᴛ1;
global using NumStr = go.ConstraintAliases.cmplib_package.NumStrᴛ1;

namespace go.ConstraintAliases;

partial class cmplib_package {

partial interface Numᴛ1<ΔT> /*dyn; operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}

public static bool Has<K>(slice<K> s, K k)
    where K : Key
{
    foreach (var (_, v) in range(s)) {
        if (AreEqual(v, k)) {
            return true;
        }
    }
    return false;
}

partial interface NumStrᴛ1<ΔT> /*dyn; operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

} // end cmplib_package
