namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct M {
}

partial struct R {
}

public static void Meth(this R _, /*func([6])*/ Action<array<byte>> f) { }

partial struct S {
    public Action<array<byte>> F;
}

partial interface IR {
    [return: GoSigDims("func()([4])")] array<int32> Get();
}

internal static partial /*[2]*/ array<uintptr> nestedDecl(/*func([2],)([2])*/ Func<array<uintptr>, M, array<uintptr>> f, /*[2]*/ array<uintptr> a0) {
    a0 = a0.Clone();

    return f(a0, new M());
}

internal static partial (nint, /*[1]*/ array<uint32>, float64) mixed(/*func(,[1],,)(,[1],)*/ Func<nint, array<uint32>, float64, M, (nint, array<uint32>, float64)> f, nint a0, /*[1]*/ array<uint32> a1, float64 a2) {
    a1 = a1.Clone();

    return f(a0, a1, a2, new M());
}

internal static void deeper(/*func(func([3])([4]))*/ Action<Func<array<int32>, array<int8>>> g) { }

internal static void ptrNested(/*func([48])*/ Action<ж<array<byte>>> load) { }

internal static void multiDim(/*func([2][3])*/ Action<array<array<uint16>>> f) { }

internal static /*[4]*/ array<int32> retArr() { return new int32[]{}.array(4); }

internal static /*[2]*/ array<uintptr> takesArr(/*[3]*/ array<uint8> a, /*[5]*/ ж<array<int16>> p) {
    a = a.Clone();

    return new uintptr[]{}.array(2);
}

internal static partial void show(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%-48s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    fmt.Printf("%-48s %v\n"u8, name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void lenOrRefusal(@string name, nint want, Func<nint> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("lenOrRefusal.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            if (strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known")) {
                fmt.Printf("%-48s ok\n"u8, name);
                return;
            }
            fmt.Printf("%-48s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    nint n = f(); if (n != want) {
        fmt.Printf("%-48s WRONG: len %d, want %d\n"u8, name, n, want);
        return;
    }
    fmt.Printf("%-48s ok\n"u8, name);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void flow(@string name, any callFn) {
    show(name, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("flow.func1")] () => {
        var fnTyp = reflect.TypeOf(callFn).In(0);
        var fn = reflect.MakeFunc(fnTyp, [GoFunc("flow.func1.1")] (slice<reflect.Value> argsΔ1) => argsΔ1.slice(0, len(argsΔ1) - 1));
        var args = slice<reflect.Value>([fn]);
        for (nint i = 0; i < fnTyp.NumIn() - 1; i++) {
            var v = reflect.New(fnTyp.In(i)).Elem();
            switch (v.Kind()) {
            case var ᴛ when ᴛ == reflect.Array: {
                for (nint j = 0; j < v.Len(); j++) {
                    v.Index(j).SetUint((uint64)(7 + j));
                }
                break;
            }
            case var ᴛ when ᴛ == reflect.Int: {
                v.SetInt(-3);
                break;
            }
            case var ᴛ when ᴛ == reflect.Float64: {
                v.SetFloat(1.5D);
                break;
            }}

            args = append(args, v);
        }
        var results = reflect.ValueOf(callFn).Call(args);
        slice<@string> parts = default;
        foreach (var i in range(len(results))) {
            var (x, y) = (args[i + 1].Interface(), results[i].Interface());
            if (!reflect.DeepEqual(x, y)) {
                return fmt.Sprintf("differ at %d: got %v, want %v"u8, i, y, x);
            }
            parts = append(parts, fmt.Sprint(y));
        }
        return "equal " + strings.Join(parts, " ");
    });
}

internal static partial void main() {
    var nested = reflect.TypeOf(nestedDecl).In(0);

    fmt.Println("A func-typed parameter's own signature:");
    var nestedʗ1 = nested;
    show("nested In(0).In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => nestedʗ1.In(0).Len());
    var nestedʗ2 = nested;
    show("nested In(0).In(0).String", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => nestedʗ2.In(0).String());
    var nestedʗ3 = nested;
    show("nested In(0).Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => nestedʗ3.Out(0).Len());
    var nestedʗ4 = nested;
    show("nested Zero(In(0).In(0)).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => reflect.Zero(nestedʗ4.In(0)).Len());
    var nestedʗ5 = nested;
    show("nested New(In(0).Out(0)).Elem().Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => reflect.New(nestedʗ5.Out(0)).Elem().Len());
    var nestedʗ6 = nested;
    show("nested In(0).In(1).Kind", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => nestedʗ6.In(1).Kind());
    show("top-level In(1).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => reflect.TypeOf(nestedDecl).In(1).Len());
    show("mixed In(0).In(1).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => reflect.TypeOf(mixed).In(0).In(1).Len());
    show("mixed In(0).Out(1).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => reflect.TypeOf(mixed).In(0).Out(1).Len());
    show("deeper In(0).In(0).In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => reflect.TypeOf(deeper).In(0).In(0).In(0).Len());
    show("deeper In(0).In(0).Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => reflect.TypeOf(deeper).In(0).In(0).Out(0).Len());
    show("ptrNested In(0).In(0).Elem().Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => reflect.TypeOf(ptrNested).In(0).In(0).Elem().Len());
    show("multiDim In(0).In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => reflect.TypeOf(multiDim).In(0).In(0).Len());
    show("multiDim In(0).In(0).Elem().Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => reflect.TypeOf(multiDim).In(0).In(0).Elem().Len());
    show("lambda In(0).In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => reflect.TypeOf([GoFunc("main.func15.1")] ([GoSigDims("func([5])")] Action<array<byte>> f) => {
        }).In(0).In(0).Len());
    show("method Method(0).Type.In(1).In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => reflect.TypeOf(new R()).Method(0).Type.In(1).In(0).Len());

    fmt.Println("reflect_test's flow over a nested func type:");
    flow("flow nestedDecl", nestedDecl);
    flow("flow mixed", mixed);

    fmt.Println("A signature's own results:");
    show("decl result Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => reflect.TypeOf(retArr).Out(0).Len());
    show("decl result Zero(Out(0)).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => reflect.Zero(reflect.TypeOf(retArr).Out(0)).Len());
    show("nestedDecl own Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => reflect.TypeOf(nestedDecl).Out(0).Len());
    show("mixed own Out(1).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => reflect.TypeOf(mixed).Out(1).Len());
    show("lambda result Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => reflect.TypeOf([GoFunc("main.func21.1")] [return: GoSigDims("func()([3])")] array<nint> () => new nint[]{}.array(3)).Out(0).Len());
    show("iface method Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => reflect.TypeOf((ж<IR>)nil).Elem().Method(0).Type.Out(0).Len());

    fmt.Println("FuncOf over arrays is the matching declaration's type:");
    var u2 = reflect.TypeOf(new uintptr[]{}.array(2));
    var fRet = reflect.FuncOf(default, slice<reflect.Type>([reflect.TypeOf(new int32[]{}.array(4))]), false);
    var fRetʗ1 = fRet;
    show("FuncOf(retArr) == TypeOf(retArr)", [GoFunc("main.func23")] () => AreEqual(fRetʗ1, reflect.TypeOf(retArr)));
    var fRetʗ2 = fRet;
    show("FuncOf(retArr) Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func24")] () => fRetʗ2.Out(0).Len());
    var fTakes = reflect.FuncOf(slice<reflect.Type>([reflect.TypeOf(new uint8[]{}.array(3)), reflect.TypeOf(Ꮡ(new int16[]{}.array(5)))]), [u2], false);
    var fTakesʗ1 = fTakes;
    show("FuncOf(takesArr) == TypeOf(takesArr)", [GoFunc("main.func25")] () => AreEqual(fTakesʗ1, reflect.TypeOf(takesArr)));
    var fTakesʗ2 = fTakes;
    show("FuncOf(takesArr) In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func26")] () => fTakesʗ2.In(0).Len());
    show("TypeOf(takesArr) In(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func27")] () => reflect.TypeOf(takesArr).In(0).Len());
    var fTakesʗ3 = fTakes;
    show("FuncOf(takesArr) In(1).Elem().Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func28")] () => fTakesʗ3.In(1).Elem().Len());
    show("TypeOf(takesArr) In(1).Elem().Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func29")] () => reflect.TypeOf(takesArr).In(1).Elem().Len());
    var fTakesʗ4 = fTakes;
    show("FuncOf(takesArr) Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func30")] () => fTakesʗ4.Out(0).Len());
    show("TypeOf(takesArr) Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func31")] () => reflect.TypeOf(takesArr).Out(0).Len());
    var fNested = reflect.FuncOf([nested, u2], [u2], false);
    var fNestedʗ1 = fNested;
    show("FuncOf(nestedDecl) == TypeOf(nestedDecl)", [GoFunc("main.func32")] () => AreEqual(fNestedʗ1, reflect.TypeOf(nestedDecl)));
    var fNestedʗ2 = fNested;
    show("FuncOf(nestedDecl) In(0).Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func33")] () => fNestedʗ2.In(0).Out(0).Len());
    var fNestedʗ3 = fNested;
    show("FuncOf(nestedDecl) Out(0).Len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func34")] () => fNestedʗ3.Out(0).Len());

    fmt.Println("Positions not carried yet (refuse by name):");
    lenOrRefusal("field Field(0).Type.In(0).Len", 7, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func35")] () => reflect.TypeOf(new S()).Field(0).Type.In(0).Len());
    ref var g = ref heap<Action<array<byte>>>(out var Ꮡg);
    lenOrRefusal("var TypeOf(&g).Elem().In(0).Len", 8, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func36")] () => reflect.TypeOf(Ꮡg).Elem().In(0).Len());
}

} // end main_package
