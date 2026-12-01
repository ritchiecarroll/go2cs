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
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return t.String() + "/"u8 + t.ToGoString(); }

internal static T join<T>(T a, T b)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return a + b; }

internal static bool less<T>(T a, T b)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return a < b; }

internal static (nint, byte, T) first<T>(T t)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return (len(t), t[0], t[1..]); }

internal static slice<byte> bytesOf<T>(T t)
    where T : Stringer<T>, IByteSeq<T, byte>, new()
{ return t.ToSlice(); }

partial struct Level /*num:nint*/;

public static @string String(this Level l) { return fmt.Sprintf("level-%d"u8, (nint)l); }

partial interface Leveler<ΔT> /*operators = Sum, Arithmetic, Integer, Comparable, Ordered*/ {
    //  Type constraints: ~int
    // Derived operators: +, -, *, /, %, &, |, ^, <<, >>, ==, !=, <, <=, >, >=
    @string String();
}

internal static @string describe<T>(T t)
    where T : Leveler<T>, new()
{ return t.String() + fmt.Sprint((nint)builtin.ConvertToUInt64<T>(t) + 1); }

internal static T next<T>(T t)
    where T : Leveler<T>, new()
{ return t + builtin.ConvertToType<T>(1); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string xyzˢ = "xyz"u8;

internal static void main() {
    fmt.Println(show((Mode)(@string)"on"));
    fmt.Println(join((Mode)(@string)"a", (Mode)(@string)"b"), less((Mode)(@string)"a", (Mode)(@string)"b"), less((Mode)(@string)"b", (Mode)(@string)"a"));
    var (n, b, rest) = first((Mode)(@string)xyzˢ);
    fmt.Println(n, b, rest, bytesOf((Mode)(@string)"hi"));
    fmt.Println(describe((Level)2), next((Level)4), next((Level)4).String());
}

} // end main_package
