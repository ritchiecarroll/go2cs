namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct grid {
    internal array<array<nint>> m = new(2, () => new(5));
    internal /*[6]*/ slice<array<nint>> s;
    internal /*[2][4]*/ array<ж<array<byte>>> ps = new(2);
}

internal static ж<grid> self(this ж<grid> Ꮡt) { return Ꮡt; }

internal static @string asked;

internal static nint at(nint i) {
    var evalᴛ1 = fmt.Sprint(i, ";");
    asked += evalᴛ1;
    return i;
}

internal static partial void evaluated(@string name, Func<nint> length) { GoFrame ᒐ = default; try {
    asked = "";
    defer([GoFunc("evaluated.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, r, asked);
        }
    }, ref ᒐ);
    nint n = length();
    fmt.Println(name, n, asked);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void behindCalls() {
    var (t, none) = (Ꮡ(new grid(s: GoReflect.WithElemDims(new slice<array<nint>>(1, () => new(6)), 6))), (ж<grid>)nil);
    var tʗ1 = t;
    evaluated("in range", [GoFunc("behindCalls.func1")] () => {
        var evalᴛ1 = at(1);
        return len(tʗ1.m[evalᴛ1]);
    });
    var tʗ2 = t;
    evaluated("past the end", [GoFunc("behindCalls.func2")] () => {
        var evalᴛ2 = at(2);
        return len(tʗ2.m[evalᴛ2]);
    });
    var tʗ3 = t;
    evaluated("negative", [GoFunc("behindCalls.func3")] () => {
        var evalᴛ3 = at(-1);
        return cap(tʗ3.m[evalᴛ3]);
    });
    var noneʗ1 = none;
    evaluated("nil struct", [GoFunc("behindCalls.func4")] () => {
        var evalᴛ4 = at(1);
        return len(noneʗ1.m[evalᴛ4]);
    });
    var tʗ4 = t;
    evaluated("slice", [GoFunc("behindCalls.func5")] () => {
        var evalᴛ5 = at(3);
        return len(tʗ4.s[evalᴛ5]);
    });
    var tʗ5 = t;
    evaluated("method", [GoFunc("behindCalls.func6")] () => {
        var evalᴛ6 = tʗ5.self();
        var evalᴛ7 = at(4);
        return len(evalᴛ6.m[evalᴛ7]);
    });
    var tʗ6 = t;
    evaluated("pointers", [GoFunc("behindCalls.func7")] () => {
        var evalᴛ8 = at(1);
        var evalᴛ9 = len(tʗ6.ps[evalᴛ8], 4);
        var evalᴛ10 = at(2);
        return evalᴛ9 + len(tʗ6.ps[evalᴛ10], 4);
    });
    var noneʗ2 = none;
    var tʗ7 = t;
    evaluated("two", [GoFunc("behindCalls.func8")] () => {
        var evalᴛ11 = at(1);
        var evalᴛ12 = len(tʗ7.m[evalᴛ11]);
        var evalᴛ13 = at(0);
        nint a = evalᴛ12;
        nint b = len(noneʗ2.m[evalᴛ13]);
        return a + b;
    });
    var tʗ8 = t;
    evaluated("expression", [GoFunc("behindCalls.func9")] () => {
        var evalᴛ14 = at(2);
        return 10 * len(tʗ8.m[evalᴛ14]) + 1;
    });
    var tʗ9 = t;
    evaluated("range", [GoFunc("behindCalls.func10")] () => {
        nint n = default;
        var evalᴛ15 = at(7);
        foreach (var _ᴛ1 in range(len(tʗ9.m[evalᴛ15]))) {
            n++;
        }
        return n;
    });
    var noneʗ3 = none;
    evaluated("no call", [GoFunc("behindCalls.func11")] () => /* len(none.m[1]) */ (nint)5);
}

} // end main_package
