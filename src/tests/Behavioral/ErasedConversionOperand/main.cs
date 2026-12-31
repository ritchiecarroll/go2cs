namespace go;

using fmt = fmt_package;
using time = time_package;

partial class main_package {

partial struct N /*num:int64*/;

public static N Half(this N n) { return n / 2; }

partial struct U /*num:uint8*/;

partial struct F /*num:float64*/;

partial struct S /*@string*/;

public static S Up(this S s) { return s + "!"u8; }

internal static N pass(N n) { return n; }

internal static N ret(N n, N o) { return n + o; }

internal static (T, T, T) gen<T>(T a, T b)
    where T : /* ~int64 | ~float64 */ IAdditionOperators<T, T, T>, ISubtractionOperators<T, T, T>, IMultiplyOperators<T, T, T>, IDivisionOperators<T, T, T>, IIncrementOperators<T>, IDecrementOperators<T>, IUnaryNegationOperators<T, T>, IEqualityOperators<T, T, bool>, IComparisonOperators<T, T, bool>, new()
{ return (builtin.ConvertNumeric<T, T>(a + b) * builtin.ConvertToType<T>(2), a - builtin.ConvertNumeric<T, T>(a - b), quo(-builtin.ConvertNumeric<T, T>(a - b), builtin.ConvertNumeric<T, T>(b * builtin.ConvertToType<T>(2)))); }

internal static void under(N n, N o) {
    fmt.Println("operators:", (n + o) * 2, 2 * (n + o), n - (n - o), (n + o) / o, n / (o + 2), n - o - 1);
    fmt.Println("shifts and bits:", (n + o) << 1, (N)(((N)(n | 1)) & ((N)(o | 8))), ~((N)(n | o)), (N)(n & ~(o - 1)), (n >> 1) * 2);
    fmt.Println("signs:", -(n - o), -(-n), (-n) - (-o), o * 2);
    fmt.Println("comparisons:", (n + o) == n + o, (n + o) > (n - o));
    fmt.Println("methods:", (n + o).Half(), (-n).Half(), (~n).Half(), ((N)(n | o)).Half(), (n / o).Half());
    fmt.Println("in a conversion:", (nint)(n % o), (float64)(n / o), (uint8)(n + o), (F)(float64)(n - o), (nint)(n << 1), (uint8)(-n));
    fmt.Println("twice:", ((n + o) * 2) * 2, (n + o) * 2, (n + o) * 2);
}

internal static void constants(N n, N o) {
    UntypedInt c = 5;
    fmt.Println("a constant operand:", (n + (int64)c) * 2, ((int64)c + n) * (int64)c, ((N)(c * 2)) * n);
}

internal static void small(U u) {
    fmt.Println("a small type:", u * (u + 100), (u * 2) / 3, ((U)(uint8)(u << 1)) >> 1, (nint)(u + 100) * 2);
}

internal static void durations(time.Duration d) {
    fmt.Println("durations:", (d + time.Second) * 2, (float64)(d / 7), (int64)(d / 7));
    fmt.Println("their methods:", (d / 7).Seconds(), (d + time.Second).String());
}

internal static void whole(N nʗp, N o) {
    ref var n = ref heap(nʗp, out var Ꮡn);

    var x = n + o;
    x *= (o + 1);
    x = x - o;
    N y = (n + o);
    var arr = slice<nint>([0, 1, 2, 3, 4]);
    var m = new map<N, N>{[(n + 1)] = (o + 1)};
    m[(o + 2)] += (n - 1);
    var evalᴛ1 = arr.slice(1, (nint)(o - 4));
    var evalᴛ2 = pass(n + o);
    var evalᴛ3 = ret(n, o);
    fmt.Println("whole:", x, y, slice<N>([n + o]), m, arr[(nint)((o - 5))], evalᴛ1, evalᴛ2, evalᴛ3);

    switch ((n + 1)) {
    case var ᴛ when ᴛ == (o + 294): {
        fmt.Println("switch:", m[(n + 1)]);
        break;
    }}

    if ((n + 1) > 5 && !((n - o) < (o - n))) {
        var p = Ꮡn;
        var evalᴛ4 = (p.Value * 2).Half();
        fmt.Println("through a pointer:", (p.Value + 1) * 2, evalᴛ4);
    }
}

internal static void main() {
    under(300, 7);
    constants(300, 7);
    small(200);
    durations((time.Duration)(90000000000L));
    whole(300, 7);
    var (ᴛ1, ᴛ2, ᴛ3) = gen<N>(300, 7);
    fmt.Println(ᴛ1, ᴛ2, ᴛ3);
    var (ᴛ4, ᴛ5, ᴛ6) = gen(2.5D, 0.5D);
    fmt.Println(ᴛ4, ᴛ5, ᴛ6);
    var (a, b) = ((F)2.75D, (F)1.5D);
    fmt.Println("floats:", (a * b) - b, a / (a + b), trunc<nint>(a * b) * 2);
    S s = (S)(@string)"ab";
    S t = (S)(@string)"cd";
    fmt.Println("strings:", ((S)(s + t)).Up(), ((S)(s + t)) == s + t, ((S)(s + t))[1..3], len((S)(s + t)));
}

} // end main_package
