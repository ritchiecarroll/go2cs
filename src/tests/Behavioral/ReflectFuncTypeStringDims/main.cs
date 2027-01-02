namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial struct S {
}

public static /*[3]*/ array<nint> M(this S _, /*[2]*/ array<nint> a) {
    a = a.Clone();

    return new nint[]{}.array(3);
}

internal static void param(/*[2]*/ array<nint> _) { }
internal static /*[2]*/ array<nint> result() { return new nint[]{}.array(2); }
internal static (/*[2]*/ array<nint>, bool, error) results(float64 _) { return (new nint[]{}.array(2), false, default); }
internal static /*[4][5]*/ array<array<uint8>> multi(/*[2][3]*/ array<array<nint>> _) { return new array<uint8>[]{}.array(4, () => new(5)); }
internal static /*[4]*/ ж<array<nint>> pointer(/*[3]*/ ж<array<nint>> _) { return ж<array<nint>>.NilBoxOfDims(4L); }
internal static void nested(/*func([5])([6])*/ Func<array<nint>, array<int8>> _) { }
internal static /*func([7])([8])*/ Func<array<byte>, array<int16>> nestedResult() { return default; }
internal static (/*[3]*/ array<nint>, error) mixed(@string _Δp0, /*[2]*/ array<nint> _Δp1, params ꓸꓸꓸnint ʗp) { return (new nint[]{}.array(3), default); }

internal static void elems(slice<array<nint>> _Δp0, map<@string, array<nint>> _Δp1, channel<array<nint>> _Δp2) { }
internal static void varArr(params variadic<array<nint>> ʗp) { }
internal static void mapKey(map<array<nint>, bool> _) { }

internal static partial void show(@string name, reflect.Type t) {
    fmt.Println(name + ":", t.String());
}

internal static partial void lenOrRefusal(@string name, nint want, Func<nint> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("lenOrRefusal.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            if (strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known")) {
                fmt.Printf("%-40s ok\n"u8, name);
                return;
            }
            fmt.Printf("%-40s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    nint n = f(); if (n != want) {
        fmt.Printf("%-40s WRONG: len %d, want %d\n"u8, name, n, want);
        return;
    }
    fmt.Printf("%-40s ok\n"u8, name);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    show("param", reflect.TypeOf(param));
    show("result", reflect.TypeOf(result));
    show("results", reflect.TypeOf(results));
    show("multi-dim", reflect.TypeOf(multi));
    show("pointer", reflect.TypeOf(pointer));
    show("nested param", reflect.TypeOf(nested));
    show("nested param In(0)", reflect.TypeOf(nested).In(0));
    show("nested result", reflect.TypeOf(nestedResult));
    show("nested result Out(0)", reflect.TypeOf(nestedResult).Out(0));
    show("variadic tail", reflect.TypeOf(((Funcꓸꓸꓸ<@string, array<nint>, nint, (array<nint>, error)>)(mixed))));
    show("func literal", reflect.TypeOf([GoFunc("main.func1")] [return: GoSigDims("func()([8])")] array<nint> ([GoArrayDims(7)] array<uint8> a) => {
        a = a.Clone();
        return new nint[]{}.array(8);
    }));
    show("method expr", reflect.TypeOf(((Func<S, array<nint>, array<nint>>)(main_package.M))));
    show("Method(0).Type", reflect.TypeOf(new S()).Method(0).Type);

    var a2 = reflect.TypeOf(new nint[]{}.array(2));
    var errT = reflect.TypeOf((ж<error>)nil).Elem();
    var f = reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(0.0D)]), slice<reflect.Type>([a2, reflect.TypeOf(true), errT]), false);
    show("FuncOf", f);
    fmt.Println("FuncOf is the declared type:", AreEqual(f, reflect.TypeOf(results)));
    show("FuncOf nested", reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(nested).In(0)]), [a2], false));

    fmt.Printf("%%T: %T\n"u8, results);
    fmt.Printf("%%v of a Type: %v\n"u8, reflect.TypeOf(param));
    fmt.Println("Value.Type:", reflect.ValueOf(multi).Type());
    fmt.Println("lengths:", reflect.TypeOf(results).Out(0).Len(), reflect.TypeOf(nested).In(0).Out(0).Len());

    fmt.Println("Positions whose length is not carried (refuse by name, KnownIssues):");
    ref var s = ref heap(new S(), out var Ꮡs);
    var sʗ1 = s;
    lenOrRefusal("method value In(0)", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        var sʗ2 = sʗ1;
        return reflect.TypeOf([GoWrapper("S.M-fm")] (array<nint> p1) => sʗ2.M(p1)).In(0).Len();
    });
    var sʗ3 = s;
    lenOrRefusal("method value Out(0)", 3, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
        var sʗ4 = sʗ3;
        return reflect.TypeOf([GoWrapper("S.M-fm")] (array<nint> p1) => sʗ4.M(p1)).Out(0).Len();
    });
    lenOrRefusal("slice position Elem()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => reflect.TypeOf(elems).In(0).Elem().Len());
    lenOrRefusal("map position Elem()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => reflect.TypeOf(elems).In(1).Elem().Len());
    lenOrRefusal("chan position Elem()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => reflect.TypeOf(elems).In(2).Elem().Len());
    var fo = reflect.FuncOf(slice<reflect.Type>([reflect.SliceOf(a2), reflect.MapOf(reflect.TypeOf(""), a2)]), slice<reflect.Type>([reflect.ChanOf(reflect.BothDir, a2)]), false);
    var foʗ1 = fo;
    lenOrRefusal("FuncOf slice position Elem()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => foʗ1.In(0).Elem().Len());
    var foʗ2 = fo;
    lenOrRefusal("FuncOf map position Elem()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => foʗ2.In(1).Elem().Len());
    var foʗ3 = fo;
    lenOrRefusal("FuncOf chan position Elem()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => foʗ3.Out(0).Elem().Len());
    lenOrRefusal("variadic element", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => reflect.TypeOf(((Actionꓸꓸꓸ<array<nint>>)(varArr))).In(0).Elem().Len());
    lenOrRefusal("map key position Key()", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => reflect.TypeOf(mapKey).In(0).Key().Len());
    Action<array<nint>> nf = default;
    var nfʗ1 = nf;
    lenOrRefusal("nil func value In(0)", 2, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => reflect.TypeOf((nfʗ1).OrTypedNilFunc()).In(0).Len());
}

} // end main_package
