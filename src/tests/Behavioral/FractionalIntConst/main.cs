namespace go;

using fmt = fmt_package;
using time = time_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct percent /*num:nint*/;

partial struct sample {
    internal int64 n;
    internal time.Duration d;
    internal uint8 u;
}

internal static UntypedFloat rate => 0.29;
internal static UntypedFloat half => 0.5;

internal static int64 take(int64 n) { return n; }

internal static nint first(params ꓸꓸꓸnint nsʗp) {
    var ns = nsʗp.sslice();

    return ns[0];
}

internal static (int64, error) result() { return (/* 0.5 * 4 */ 2L, default); }

internal static void conversions() {
    fmt.Println((nint)((nint)(/* 0.29 * 100 */ 29L)), (uint8)((uint8)(/* 0.57 * 100 */ 57UL)), (percent)((nint)(/* 1.15 * 100 */ 115L)), (int64)(/* 4.35 * 100 */ 435L));
    fmt.Println((nint)((nint)(/* rate * 100 */ 29L)), (int64)(/* rate * 1e2 */ 29L), (time.Duration)(/* 0.29 * 100 */ 29L), (time.Duration)(29000000000L));
    fmt.Println((nint)((nint)(/* 7.0 / 2 * 2 */ 7L)), (nint)((nint)(/* -(0.29 * 100) */ -29L)), (nint)((nint)(/* 1 - 0.29*100 */ -28L)));
}

internal static void operands(nint x, uint8 y) {
    fmt.Println(x + (nint)(/* 0.29 * 100 */ 29L), x * ((nint)(/* 0.29 * 100 */ 29L)), x - (nint)(/* rate * 100 */ 29L), (uint8)(y * ((uint8)(/* 0.29 * 100 */ 29UL))), x > (nint)(/* 0.29 * 100 */ 29L));
    fmt.Println(x << (int)((nuint)(/* 0.29 * 100 */ 29UL)), (nint)(/* 1 << (0.5 * 4) */ 4L), (x << (int)((nuint)(/* 0.5 * 4 */ 2UL))) >> (int)((nuint)(/* 0.25 * 4 */ 1UL)));

    x <<= (int)((nuint)(/* 0.29 * 100 */ 29UL));
    x += (nint)(/* 0.29 * 100 */ 29L);
    fmt.Println(x);

    x -= (3 << 29);
    switch (x) {
    case var ᴛ when ᴛ == (nint)(/* 0.29 * 100 */ 29L): {
        fmt.Println("twenty-nine");
        break;
    }
    default: {
        fmt.Println("other", x);
        break;
    }}

}

internal static void places() {
    nint a = (nint)(/* 0.5 * 1e3 */ 500L);
    uint8 b = (uint8)(/* 0.29 * 100 */ 29UL);
    percent c = default;
    c = (nint)(/* 2.5 * 2 */ 5L);

    var list = slice<int64>([/* 0.5 * 1e9 */ 500000000L, /* 0.57 * 100 */ 57L]);
    var table = new map<nint, int32>{[(nint)(/* 0.5 * 4 */ 2L)] = (int32)(/* 0.25 * 8 */ 2L)};
    var keyed = new sample(n: /* 0.5 * 4 */ 2L, d: (time.Duration)(/* 0.1 * 1e9 */ 100000000L), u: (uint8)(/* 1.5 * 2 */ 3UL));
    var plain = new sample(/* 0.5 * 4 */ 2L, (time.Duration)(/* 0.1 * 1e9 */ 100000000L), (uint8)(/* 1.5 * 2 */ 3UL));

    fmt.Println(a, b, c, list, table, keyed, plain);
    fmt.Println(take(/* 0.5 * 4 */ 2L), first((nint)(/* 0.5 * 8 */ 4L)), list[(nint)(/* 0.5 * 2 */ 1L)], len(new slice<nint>((nint)(/* 0.5 * 4 */ 2L))));
    var (ᴛ1, ᴛ2) = result();
    fmt.Println(ᴛ1, ᴛ2);

    time.Sleep((time.Duration)(/* 0.001 * 1e9 */ 1000000L));

    var ch = new channel<int64>((nint)(/* 0.5 * 2 */ 1L));
    ch.ᐸꟷ(/* 0.29 * 100 */ 29L);
    fmt.Println(ᐸꟷ(ch));

    const nint typed = /* 0.29 * 100 */ 29;
    fmt.Println((nint)(typed), (nint)(/* 2.0/0.5 + typed */ 33L), (nint)(/* (0.5 * 4) * typed */ 58L));
}

internal static partial void quotients(nint x) {
    nint a = (nint)(/* 6 / 2.0 */ 3L);
    uint8 b = (uint8)(/* 6.0 / 2 */ 3UL);
    percent c = (nint)(/* 8 / 2.0 * 3 */ 12L);
    uint64 d = /* 1 / half */ 2UL;
    var list = slice<nint>([(nint)(/* 9 / 3.0 */ 3L), x + (nint)(/* 6 / 2.0 */ 3L)]);
    var third = [GoFunc("quotients.func1")] nint () => (nint)(/* 6 / 2.0 */ 3L);
    fmt.Println(a, b, c, d, list, take(/* 8 / 2.0 */ 4L), (uint8)(b << (int)(4 / 2.0D)), third());
    fmt.Printf("%T\n"u8, (third).OrTypedNilFunc());

    switch (x) {
    case var ᴛ when ᴛ == (nint)(/* 6 / 2.0 */ 3L): {
        fmt.Println("three");
        break;
    }}

    array<nint> Δarray = new(3); /* 6 / 2.0D */
    fmt.Println(len(Δarray), Δarray[(nint)(/* 4 / 2.0 */ 2L)]);

    percent e = (nint)(/* -(8 / 2.0) */ -4L);
    var signed = slice<nint>([(nint)(/* -(4.0 / 2) */ -2L), (nint)(/* +(9 / 3.0) */ 3L), (nint)(/* -(-(6 / 2.0)) */ 3L)]);
    fmt.Println(take(/* -(8 / 2.0) */ -4L), take(/* -(4.0 / 2) */ -2L), e, signed, x * (nint)(/* -(4.0 / 2) */ -2L));
}

internal static void main() {
    conversions();
    operands(3, 3);
    places();
    quotients(3);
}

} // end main_package
