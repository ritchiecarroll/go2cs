namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static slice<@string> ptrace;

internal static void pnote(@string s) { ptrace = append(ptrace, s); }

internal static (nint, nint) pg() {
    pnote("pg");
    return (1, 2);
}

internal static Func<nint, nint, nint> ppick() {
    pnote("ppick");
    return [GoFunc("ppick.func1")] (nint a, nint b) => a + b;
}

partial struct pacc {
    internal nint n;
}

internal static nint add⁔(/*this*/ pacc a, nint x, nint y) { return a.n + x + y; }

internal static pacc pmk() {
    pnote("pmk");
    return new pacc(n: 30);
}

internal static Func<nint, nint, nint> evalᴛ1ʗ = ppick();
internal static (nint, nint) tupleᴛ1ʗ = pg();
internal static nint pkgCallee = evalᴛ1ʗ(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);

internal static pacc evalᴛ2ʗ = pmk();
internal static (nint, nint) tupleᴛ2ʗ = pg();
internal static nint pkgReceiver = evalᴛ2ʗ.add(tupleᴛ2ʗ.Item1, tupleᴛ2ʗ.Item2);

internal static (nint, nint) pswap(nint a, nint b) {
    pnote("pswap");
    return (b, a);
}

internal static (@string, nint) ptext(@string s) { return (s, len(s)); }

internal static (nint, @string) ptextSwap(@string s, nint n) { return (n, s); }

internal static (nint, nint) tupleᴛ3ʗ = pg();
internal static (nint, nint) tupleᴛ4ʗ = pswap(tupleᴛ3ʗ.Item1, tupleᴛ3ʗ.Item2);
internal static (nint, nint) tupleᴛ5ʗ = pswap(tupleᴛ4ʗ.Item1, tupleᴛ4ʗ.Item2);
internal static nint pkgPair1 = tupleᴛ5ʗ.Item1;
internal static nint pkgPair2 = tupleᴛ5ʗ.Item2;

internal static pacc evalᴛ3ʗ = pmk();
internal static (nint, nint) tupleᴛ6ʗ = pg();
internal static (nint, nint) tupleᴛ7ʗ = pswap(tupleᴛ6ʗ.Item1, tupleᴛ6ʗ.Item2);
internal static nint pkgSecond = evalᴛ3ʗ.swap(tupleᴛ7ʗ.Item1, tupleᴛ7ʗ.Item2).Item2;

internal static (nint, nint) swap⁔(/*this*/ pacc a, nint x, nint y) { return (y + a.n, x + a.n); }

internal static (@string, nint) tupleᴛ8ʗ = ptext("""
line one
	line two
"""u8.Raw());
internal static (nint, @string) tupleᴛ9ʗ = ptextSwap(tupleᴛ8ʗ.Item1, tupleᴛ8ʗ.Item2);
internal static nint pkgTextLen = tupleᴛ9ʗ.Item1;
internal static @string pkgText = tupleᴛ9ʗ.Item2;

internal static Func<nint, nint, nint> evalᴛ4ʗ = ppick();
internal static (nint, nint) tupleᴛ10ʗ = pg();
internal static nint pkgGroupCallee = evalᴛ4ʗ(tupleᴛ10ʗ.Item1, tupleᴛ10ʗ.Item2);
internal static pacc evalᴛ5ʗ = pmk();
internal static (nint, nint) tupleᴛ11ʗ = pg();
internal static nint pkgGroupReceiver = evalᴛ5ʗ.add(tupleᴛ11ʗ.Item1, tupleᴛ11ʗ.Item2);

internal static nint pkgRelocated;
internal static void initᴛpkgRelocated() {
    var evalᴛ1 = ppick();
    var (ᴛ1, ᴛ2) = pgLater();
    pkgRelocated = evalᴛ1(ᴛ1, ᴛ2);
}

internal static (nint, nint) pgLater() {
    pnote("pgLater");
    return (pkgLater, pkgLater + 1);
}

internal static nint pkgLater = 5;

internal static void printPackageLevel() {
    fmt.Println(pkgCallee, pkgReceiver, pkgGroupCallee, pkgGroupReceiver, pkgRelocated);
    fmt.Printf("%d %d %d %d %q\n"u8, pkgPair1, pkgPair2, pkgSecond, pkgTextLen, pkgText);
    fmt.Printf("package level: %s\n"u8, strings.Join(ptrace, ","));
}

} // end main_package
