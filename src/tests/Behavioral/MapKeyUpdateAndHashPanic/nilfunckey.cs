namespace go;

using fmt = fmt_package;

partial class main_package {

internal delegate void nkHandler(nint _);

internal delegate void nkGeneric<E>(E _);

internal delegate @string nkNamer();

internal static @string String(this nkNamer _) { return "namer"; }

partial struct nkBox {
    internal any v;
}

internal static partial void nkTry(@string what, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("nkTry.func1")] () => {
        fmt.Println(what + ":", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nilFuncKeys() {
    foreach (var (_, k) in range(new any[]{(default(nkHandler)!).OrTypedNilFunc(), (default(nkGeneric<nint>)!).OrTypedNilFunc(), new nkGeneric<@string>([GoFunc("nilFuncKeys.func1")] (@string _) => {
    }), new nkBox((default(nkHandler)!).OrTypedNilFunc()), array<any>([(nint)1, (default(nkGeneric<nkBox>)!).OrTypedNilFunc()]), (fmt.Stringer)new nkNamerᴠStringer(default(nkNamer)!)}.slice())) {
        fmt.Printf("%T\n"u8, k);
        var m = new map<any, nint>{[(@string)"a"] = 1};
        var kʗ1 = k;
        var mʗ1 = m;
        nkTry("increment", [GoFunc("nilFuncKeys.func2")] () => {
            mʗ1[kʗ1]++;
        });
        var kʗ2 = k;
        var mʗ2 = m;
        nkTry("store", [GoFunc("nilFuncKeys.func3")] () => {
            mʗ2[kʗ2] = 2;
        });
        var kʗ3 = k;
        var mʗ3 = m;
        nkTry("lookup", [GoFunc("nilFuncKeys.func4")] () => {
            fmt.Println(mʗ3[kʗ3]);
        });
        var kʗ4 = k;
        var mʗ4 = m;
        nkTry("delete", [GoFunc("nilFuncKeys.func5")] () => {
            delete(mʗ4, kʗ4);
        });
        var kʗ5 = k;
        nkTry("literal", [GoFunc("nilFuncKeys.func6")] () => {
            fmt.Println(len(new map<any, bool>{[kʗ5] = true}));
        });
        var empty = new map<any, nint>{};
        var emptyʗ1 = empty;
        var kʗ6 = k;
        nkTry("lookup in an empty map", [GoFunc("nilFuncKeys.func7")] () => {
            fmt.Println(emptyʗ1[kʗ6]);
        });
        var emptyʗ2 = empty;
        var kʗ7 = k;
        nkTry("delete from an empty map", [GoFunc("nilFuncKeys.func8")] () => {
            delete(emptyʗ2, kʗ7);
        });
        var emptyʗ3 = empty;
        var kʗ8 = k;
        nkTry("store in an empty map", [GoFunc("nilFuncKeys.func9")] () => {
            emptyʗ3[kʗ8] = 1;
        });
        map<any, nint> none = default;
        var kʗ9 = k;
        var noneʗ1 = none;
        nkTry("lookup in a nil map", [GoFunc("nilFuncKeys.func10")] () => {
            fmt.Println(noneʗ1[kʗ9]);
        });
        fmt.Println(len(m), len(empty));
    }

    var names = new map<fmt.Stringer, nint>{};
    var namesʗ1 = names;
    nkTry("key of another interface", [GoFunc("nilFuncKeys.func11")] () => {
        namesʗ1[new nkNamerᴠStringer(default(nkNamer)!)] = 1;
    });
    var p = @new<nkHandler>();
    var pointers = new map<any, nint>{[p.OrTypedNil()] = 1};
    pointers[p.OrTypedNil()]++;
    fmt.Println(len(names), pointers[p.OrTypedNil()]);
}

} // end main_package
