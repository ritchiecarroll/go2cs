namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct A /*num:nint*/;

public static @string String(this A a) { return fmt.Sprintf("A(%d)"u8, (nint)a); }

partial struct F /*num:float64*/;
partial struct C /*num:complex128*/;
partial struct P /*num:uintptr*/;

internal static P k => 9;

partial interface num<ΔT> /*operators = Sum, Arithmetic, Comparable*/ {
    //  Type constraints: ~int | ~float64 | ~uint8 | ~complex128
    // Derived operators: +, -, *, /, ==, !=
}

internal static T plus<T>(T x)
    where T : /* num */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, new()
{ return x; }

internal static @string kind(any x) { return fmt.Sprintf("%T"u8, x); }

internal static void main() {
    A a = 1;
    F f = 1.5D;
    C c = 1D + 2D.i();
    P p = +5;
    var d = 2 * time.Second;

    fmt.Println(a, f, c, p, d, k);
    fmt.Println(kind(a), kind(f), kind(c), kind(p), kind(d), kind(k));
    A x = a;
    var y = d;
    fmt.Println(x, y, x == a, y == d);
    var (_, ok) = ((any)(a))._<fmt.Stringer>(ᐧ); if (!ok) {
        fmt.Println("+a lost its String method");
    }
    fmt.Println(new map<any, @string>{[((A)1)] = "found"}[a], slice<any>([a, f]));

    uint8 u8 = 200;
    int8 i8 = -128;
    uintptr u = 3;
    complex128 c128 = 2D.i();
    complex64 c64 = 1F;
    fmt.Println((uint8)(+u8), (int8)(+i8), u, c128, c64);
    fmt.Println(kind((uint8)(+u8)), kind((int8)(+i8)), kind(u), kind(c128), kind(c64));
    fmt.Println(kind((nint)(+5)), kind(+1.5D), kind(+(rune)'a'), kind(+2D.i()));

    fmt.Println(plus<nint>(3), plus(a), plus(u8), plus(f), plus(c));
    fmt.Println(-(a), (-a), - -a, ((P)0 - (p)) == ((P)0 - p), a + a);
}

} // end main_package
