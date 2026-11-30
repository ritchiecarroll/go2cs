namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Mode /*@string*/;

public static @string String(this Mode m) { return "mode:"u8 + ((@string)m); }

partial interface Stringer<ΔT> /*operators = Sum, Comparable, Ordered*/ {
    //  Type constraints: ~string
    // Derived operators: +, ==, !=, <, <=, >, >=
    @string String();
}

internal static @string show<T>(T t)
    where T : Stringer<T>, new()
{ return t.String() + "/"u8 + new @string(t); }

internal static void main() {
    fmt.Println(show((Mode)(@string)"on"));
}

} // end main_package
