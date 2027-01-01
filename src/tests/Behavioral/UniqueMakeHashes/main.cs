namespace go;

using fmt = fmt_package;
using Δmath = math_package;
using unique = unique_package;

partial class main_package {

partial struct box {
    internal @string name;
    internal any v;
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var e = recover(); if (e != nil) {
            fmt.Println(name, "panic:", e);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    many();
    @try("any slice", [GoFunc("main.func1")] () => unique.Make<any>(slice<nint>([1])).Value());
    @try("any map", [GoFunc("main.func2")] () => unique.Make<any>(new map<@string, nint>{["a"] = 1}).Value());
    @try("struct with a slice", [GoFunc("main.func3")] () => unique.Make<box>(new box("b", slice<nint>([2]))).Value());
    @try("array with a func", [GoFunc("main.func4")] () => unique.Make<array<any>, ᴀ1>(new any[]{[GoFunc("main.func4.1")] () => {
        }}.array()) == unique.Make<array<any>, ᴀ1>(array<any>([(nint)1])));
    @try("map key", [GoFunc("main.func5")] () => {
        var m = new map<any, nint>{};
        m[slice<nint>([1])] = 2;
        return len(m);
    });
    @try("any int", [GoFunc("main.func6")] () => unique.Make<any>((nint)1) == unique.Make<any>((nint)1));
    @try("any kinds", [GoFunc("main.func7")] () => unique.Make<any>((nint)1) == unique.Make<any>((int64)1));
    @try("zeros", [GoFunc("main.func8")] () => unique.Make<float64>(0.0D) == unique.Make<float64>(Δmath.Copysign(0D, -1D)));
    @try("nan", [GoFunc("main.func9")] () => unique.Make<float64>(Δmath.NaN()) == unique.Make<float64>(Δmath.NaN()));
    @try("structs", [GoFunc("main.func10")] () => unique.Make<box>(new box("x", 1.5D)) == unique.Make<box>(new box("x", 1.5D)));
    @try("nil any", [GoFunc("main.func11")] () => unique.Make<any>(default) == unique.Make<any>(default) && unique.Make<any>(default).Value() == nil);
    @try("nil any and zero", [GoFunc("main.func12")] () => unique.Make<any>(default) == unique.Make<any>((nint)0));
    @try("nil error", [GoFunc("main.func13")] () => unique.Make<error>(default).Value() == nil);
    @try("nil in a struct", [GoFunc("main.func14")] () => unique.Make<box>(new box("n", default)) == unique.Make<box>(new box(name: "n")));
    @try("nil in an array", [GoFunc("main.func15")] () => unique.Make<array<any>, ᴀ2>(new array<any>(2){[1] = (nint)1}).Value());
}

private sealed class ᴀ1 : IGoArrayDims { public static nint[] Dims { get; } = [1]; }
private sealed class ᴀ2 : IGoArrayDims { public static nint[] Dims { get; } = [2]; }

internal partial struct many_pair /*dyn*/ {
    internal nint a;
    internal @string b;
}

internal static void many() {
    var (ints, pairs) = (new slice<unique.Handle<nint>>(20000), new map<unique.Handle<many_pair>, nint>{});
    foreach (var i in range(len(ints))) {
        ints[i] = unique.Make<nint>(i);
    }
    nint wrong = 0;
    foreach (var (i, h) in range(ints)) {
        if (unique.Make<nint>(i) != h || h.Value() != i) {
            wrong++;
        }
        pairs[unique.Make<many_pair>(new many_pair(i % 1000, fmt.Sprint(i % 10)))]++;
    }
    var evalᴛ1 = len(pairs);
    var evalᴛ2 = unique.Make<many_pair>(new many_pair(7, "7"));
    var evalᴛ3 = fmt.Sprint((nint)1);
    var evalᴛ4 = unique.Make<@string>("a" + evalᴛ3);
    var evalᴛ5 = unique.Make<@string>((@string)"a1");
    fmt.Println(wrong, evalᴛ1, pairs[evalᴛ2], evalᴛ4 == evalᴛ5);
}

} // end main_package
