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

internal static nint add(this pacc a, nint x, nint y) { return a.n + x + y; }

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

internal static Func<nint, nint, nint> evalᴛ3ʗ = ppick();
internal static (nint, nint) tupleᴛ3ʗ = pg();
internal static nint pkgGroupCallee = evalᴛ3ʗ(tupleᴛ3ʗ.Item1, tupleᴛ3ʗ.Item2);
internal static pacc evalᴛ4ʗ = pmk();
internal static (nint, nint) tupleᴛ4ʗ = pg();
internal static nint pkgGroupReceiver = evalᴛ4ʗ.add(tupleᴛ4ʗ.Item1, tupleᴛ4ʗ.Item2);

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
    fmt.Printf("package level: %s\n"u8, strings.Join(ptrace, ","));
}

} // end main_package
