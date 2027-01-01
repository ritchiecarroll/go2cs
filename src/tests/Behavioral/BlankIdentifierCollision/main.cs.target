namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct Code /*num:nint*/;

public static Code A => /* iota */ 0;
internal static Code _ᴛ1ʗ => 1;
public static Code B => 2;
internal static Code _ᴛ2ʗ => 3;
public static Code C => 4;

internal static void _ᴛ3() {
    if (A + B + C < 0) {
        throw panic("unreachable");
    }
    Code x = A;
    _ = x;
}

internal static void multiBlank() {
    nint a = 1;
    nint b = 2;
    nint c = 3;
    nint d = 4;
    _ = a;
    _ = b;
    _ = c;
    _ = d;
    fmt.Println("multiBlank ok");
}

internal delegate stateFn stateFn(nint _);

internal static stateFn lexText(nint i) { return lexNumber; }

internal static stateFn lexNumber(nint i) { return default; }

internal static (@string, error) pair(@string a, nint b) { return (a, default); }

internal static void sink(nint a) { }

internal static nint count() { return 7; }

internal static nint total(params ꓸꓸꓸnint aʗp) {
    var a = aʗp.sslice();

    nint n = 0;
    foreach (var (_, v) in range(a)) {
        n += v;
    }
    return n;
}

partial struct counter {
    internal nint n;
}

internal static nint bump(this ref counter c, nint d) {
    c.n += d;
    return c.n;
}

internal static partial void blankFuncValues() {
    _ = (Func<@string, nint, (@string, error)>)(pair);
    _ = (Action<nint>)(sink);
    _ = (Func<nint>)(count);
    _ = (stateFn)(lexText);
    _ = (stateFn)(lexNumber);
    _ = (Funcꓸꓸꓸ<nint, nint>)(total);
    _ = (Funcꓸꓸꓸ<@string, any, @string>)(fmt.Sprintfᶠ);

    var c = Ꮡ(new counter());
    
    var cʗ1 = c;
    _ = (Func<nint, nint>)([GoWrapper("(*counter).bump-fm")] (nint p1) => cʗ1.bump(p1));
    _ = (Func<@string, nint>)([GoFunc("blankFuncValues.func1")] (@string sΔ1) => len(sΔ1));

    var f = pair;
    _ = f;

    stateFn state = lexText;
    state = lexNumber;
    _ = state;

    var (s, _) = f("pair", 1);
    fmt.Println(s, count(), total(1, 2, 3), c.bump(5));
}

internal static void main() {
    fmt.Println(A, B, C);
    multiBlank();
    blankFuncValues();
}

} // end main_package
