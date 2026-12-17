namespace go.ConstraintAliases;

partial class cmplib_package {
// type Key = comparable

partial interface Numᴛ1<ΔT> /*dyn; operators = Sum, Arithmetic, Comparable, Ordered*/ {
    //  Type constraints: ~int | ~float64
    // Derived operators: +, -, *, /, ==, !=, <, <=, >, >=
}
// type Num = interface{ ~int | ~float64 }

public static bool Has<K>(slice<K> s, K k) {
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
// type NumStr = interface { ~int; String() string }

} // end cmplib_package
