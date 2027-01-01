namespace go;

using fmt = fmt_package;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct Δany {
    internal nint x;
}

partial struct Δrune {
    internal nint r;
}

partial struct Δnint {
    internal nint d;
}

partial struct Δbuiltin {
    internal nint z;
}

partial struct Δsstring {
    internal nint n;
}

partial struct @required {
    internal nint c;
}

partial struct @scoped {
    internal nint b;
}

partial struct Δrecord {
    internal nint a;
}

partial struct ΔGoFrame {
    internal nint k;
}

internal static nint deferInShadowedPackage() { GoFrame ᒐ = default; try {
    ref var f = ref heap<ΔGoFrame>(new ΔGoFrame(k: 1), out var Ꮡf);
    defer([GoFunc("deferInShadowedPackage.func1")] () => {
        Ꮡf.Value.k++;
    }, ref ᒐ);
    return f.k;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct box {
    internal slice<nint> items;
}

internal static nint len⁔(/*this*/ ref box b) { return len(b.items) + 1; }

internal static nint freeLen() {
    var s = slice<nint>([1, 2, 3]);
    return len(s);
}

internal static nint nilShadow() {
    nint Δnil = 5;
    return Δnil + 1;
}

internal static nint keywordLocals() {
    nint @__arglist = 5;
    nint Δrecord = 1;
    nint @scoped = 2;
    nint @required = 3;
    nint nuint = 4;
    return @__arglist + Δrecord + @scoped + @required + nuint;
}

internal static (nint, @string) predeclLocals() {
    nint iota = 6;
    @string error = "boom";
    nint comparable = 8;
    nint uintptr = 11;
    nint complex64 = 12;
    return (iota + comparable + uintptr + complex64, error);
}

internal static nint viewLen(slice<byte> b) {
    nint Δsstring = 3;
    sstring s = (sstring)b;
    if (s == "ok"u8) {
        return Δsstring;
    }
    return len(s) + Δsstring;
}

public delegate bool ΔEquals(nint a, nint b);

internal static partial nint /*n*/ count(ΔEquals eq, params ꓸꓸꓸnint valuesʗp) {
    nint n = default;
    var values = valuesʗp.sslice();

    foreach (var (_, v) in range(values)) {
        if (eq(v, values[0])) {
            n++;
        }
    }
    return n;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object twoˢ = (@string)"two"u8;

internal static partial void main() {
    var a = new Δany(x: 1);
    var vals = slice<any>([(nint)1, twoˢ, 3.5D]);
    var c = (rune)'x';
    c++;
    var r = new Δrune(r: 2);
    var n = new Δnint(d: 4);
    var bi = new Δbuiltin(z: 9);
    var sv = new Δsstring(n: 7);
    var rq = new @required(c: 3);
    var sc = new @scoped(b: 2);
    var rc = new Δrecord(a: 1);
    var bx = new box(items: [4, 5]);
    fmt.Println(a.x, len(vals), vals[1], (nint)c, r.r, n.d, bi.z, sv.n, rq.c, sc.b, rc.a);
    fmt.Println(count([GoFunc("main.func1")] (nint aΔ1, nint b) => aΔ1 == b, 1, 2, 1), new ΔEquals([GoFunc("main.func2")] (nint aΔ2, nint b) => aΔ2 > b)(2, 1));
    var (pd, es) = predeclLocals();
    fmt.Println(freeLen(), bx.len(), nilShadow(), keywordLocals(), pd, es, viewLen(slice<byte>("xyz"u8)), deferInShadowedPackage());
    pointerMembers();
    renamedTypes();
}

} // end main_package
