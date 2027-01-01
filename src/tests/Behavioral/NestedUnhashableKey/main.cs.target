namespace go;

using fmt = fmt_package;

partial class main_package {

public partial struct holder {
    public any E;
}

partial struct pair {
    public nint N;
    public holder H;
}

partial struct wide {
    public nint A, B, C, D, E, F, G, H;
    public any X;
}

internal partial interface try_type /*dyn*/ {
    void RuntimeError();
}

internal static partial void @try(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            var (_, isRuntime) = r._<try_type>(ᐧ);
            fmt.Printf("%s: panic %v (runtime error: %v)\n"u8, what, r, isRuntime);
        }
    }, ref ᒐ);

    f();
    fmt.Printf("%s: no panic\n"u8, what);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    @try("map[[1]any] key holding a func", [GoFunc("main.func1")] () => {
        var m = GoReflect.WithMapKeyDims(new map<array<any>, nint>{}, 1);
        m[new any[]{[GoFunc("main.func1.1")] () => {
        }}.array()] = 1;
    });
    @try("map[[1]any] key holding a slice", [GoFunc("main.func2")] () => {
        var m = GoReflect.WithMapKeyDims(new map<array<any>, nint>{}, 2);
        m[array<any>([(nint)1, slice<nint>([1])])] = 1;
    });
    @try("map[any] key: struct whose interface field holds a slice", [GoFunc("main.func3")] () => {
        var m = new map<any, nint>{};
        m[new holder(slice<nint>([]))] = 1;
    });
    @try("map[any] key: nested struct, then a map", [GoFunc("main.func4")] () => {
        var m = new map<any, nint>{};
        m[new pair(1, new holder(new map<nint, nint>{}))] = 1;
    });
    @try("map[any] key: [1]any holding a slice", [GoFunc("main.func5")] () => {
        var m = new map<any, nint>{};
        m[array<any>([slice<nint>([])])] = 1;
    });
    @try("map[holder] key: its interface field holds a slice", [GoFunc("main.func6")] () => {
        var m = new map<holder, nint>{};
        m[new holder(slice<nint>([]))] = 1;
    });
    @try("map[wide] key: its interface field holds a slice", [GoFunc("main.func7")] () => {
        var m = new map<wide, nint>{[new(A: 1)] = 1};
        m[new wide(X: slice<nint>([1]))] = 2;
    });
    @try("lookup: map[[1]any] with an entry, key holding a func", [GoFunc("main.func8")] () => {
        var m = GoReflect.WithMapKeyDims(new map<array<any>, nint>{[array<any>([(nint)1])] = 1}, 1);
        _ = m[new any[]{[GoFunc("main.func8.1")] () => {
        }}.array()];
    });
    @try("compare [1]any holding slices", [GoFunc("main.func9")] () => {
        var (a, b) = (array<any>([slice<nint>([1])]), array<any>([slice<nint>([1])]));
        fmt.Println(a == b);
    });
    @try("compare [2]any, second element a map", [GoFunc("main.func10")] () => {
        var (a, b) = (array<any>([(nint)1, new map<nint, nint>{}]), array<any>([(nint)1, new map<nint, nint>{}]));
        fmt.Println(a == b);
    });

    @try("map[[2]any] hashable parts", [GoFunc("main.func11")] () => {
        var m = GoReflect.WithMapKeyDims(new map<array<any>, nint>{}, 2);
        m[array<any>([(nint)1, (@string)"x"])] = 1;
        m[array<any>([(nint)1, (@string)"x"])] = 2;
        fmt.Println(len(m), m[array<any>([(nint)1, (@string)"x"])]);
    });
    @try("map[any] struct with a hashable interface field", [GoFunc("main.func12")] () => {
        var m = new map<any, nint>{};
        m[new holder((nint)42)] = 1;
        m[new pair(1, new holder((@string)"x"))] = 2;
        fmt.Println(len(m), m[new holder((nint)42)]);
    });
    @try("compare [2]any comparable", [GoFunc("main.func13")] () => {
        fmt.Println(array<any>([(nint)1, (@string)"x"]) == array<any>([(nint)1, (@string)"x"]), array<any>([slice<nint>(default)]) == array<any>([(nint)1]));
    });
}

} // end main_package
