namespace go;

using fmt = fmt_package;

partial class main_package {

internal static bool c, python, java;

internal static nint i = 1, j = 2;

internal static @string first = "a", last = "z";

internal static nint mixed = 1;
internal static @string other = "one";

internal static nint counted = 3;
internal static readonly ж<nint> Ꮡboxed = new StaticBox<nint>(4);
internal static ref nint boxed => ref ((StaticBox<nint>)Ꮡboxed).ValueSlot;

internal static ж<nint> addr = Ꮡboxed;

internal static @string sep = "x; // y", term = "end";

internal static nint next() {
    i++;
    return i;
}

internal static partial void main() {
    nint x = default, y = default;
    ref var k = ref heap(new nint(), out var Ꮡk);
    k = 3;
    nint l = 4;
    float64 m = 1.5D, n = 2.5D;
    nint s = 1;
    @string t = "x";
    nint u = next(), w = next();
    nint captured = 5, plain = 6;
    [GoFunc("main.func1")] void inc() {
        captured++;
    }
    inc();
    nint _ᴛ1 = next(), kept = 7;
    ж<nint> p = default, q = Ꮡk, r = default;
    @string lit = "p; // q", after = "z";

    fmt.Println(c, python, java);
    fmt.Println(i, j, first, last, mixed, other, counted, addr.Value);
    fmt.Println(x, y, k, l, m, n, s, t, u, w, captured, plain, kept);
    fmt.Println(p == nil, q.Value, r == nil);
    fmt.Println(sep, term, lit, after);
}

} // end main_package
