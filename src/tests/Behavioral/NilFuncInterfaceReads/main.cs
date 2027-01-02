namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using typelib = NilFuncInterfaceReads.typelib_package;
using NilFuncInterfaceReads;
using System.Runtime.CompilerServices;

partial class main_package {

partial interface namer {
    @string Name();
}

internal delegate nint localStep(nint _);

internal static @string Name(this localStep s) { return "local"; }

internal delegate nint localStepE(nint _);

internal static @string Name(this localStepE s) { return "locale"; }

internal static @string Error(this localStepE s) { return "locale error"; }

partial struct probe {
    internal @string name;
    internal Func<any, @string> run;
}

internal static namer viaAny(any a) {
    return a._<namer>();
}

internal static slice<@string> kinds = ["step", "stepe", "local", "locale", "bare", "livestep", "nilptr"];

internal static slice<@string> armsFor(@string kind) {
    switch (ᐧ) {
    case {} when kind == "bare"u8: {
        return ["direct"];
    }
    case {} when kind == "stepe"u8 || kind == "locale"u8: {
        return ["direct", "va", "sh", "er"];
    }}

    return ["direct", "va", "sh"];
}

internal static any concrete(@string kind) {
    switch (ᐧ) {
    case {} when kind == "step"u8: {
        return (default(typelib.Step)!).OrTypedNilFunc();
    }
    case {} when kind == "stepe"u8: {
        return (default(typelib.StepE)!).OrTypedNilFunc();
    }
    case {} when kind == "local"u8: {
        return (default(localStep)!).OrTypedNilFunc();
    }
    case {} when kind == "locale"u8: {
        return (default(localStepE)!).OrTypedNilFunc();
    }
    case {} when kind == "bare"u8: {
        return ((Func<nint, nint>)(default)).OrTypedNilFunc();
    }
    case {} when kind == "livestep"u8: {
        return (typelib.NewStep()).OrTypedNilFunc();
    }
    case {} when kind == "nilptr"u8: {
        return (ж<typelib.Box>)nil;
    }}

    return default;
}

internal static namer @static(@string kind) {
    namer n = default;
    switch (ᐧ) {
    case {} when kind == "step"u8: {
        n = new typelib_Stepᴠnamer(default(typelib.Step)!);
        break;
    }
    case {} when kind == "stepe"u8: {
        n = new typelib_StepEᴠnamer(default(typelib.StepE)!);
        break;
    }
    case {} when kind == "local"u8: {
        n = new localStepᴠnamer(default(localStep)!);
        break;
    }
    case {} when kind == "locale"u8: {
        n = new localStepEᴠnamer(default(localStepE)!);
        break;
    }
    case {} when kind == "livestep"u8: {
        n = new typelib_Stepᴠnamer(typelib.NewStep());
        break;
    }
    case {} when kind == "nilptr"u8: {
        n = new typelib_Boxжnamer(((ж<typelib.Box>)nil));
        break;
    }}

    return n;
}

internal static error asError(@string kind) {
    error e = default;
    switch (ᐧ) {
    case {} when kind == "stepe"u8: {
        e = new typelib_StepEᴠerror(default(typelib.StepE)!);
        break;
    }
    case {} when kind == "locale"u8: {
        e = new localStepEᴠerror(default(localStepE)!);
        break;
    }}

    return e;
}

internal static any build(@string arm, @string kind) {
    switch (ᐧ) {
    case {} when arm == "direct"u8: {
        return concrete(kind);
    }
    case {} when arm == "va"u8: {
        any a = @static(kind);
        return a;
    }
    case {} when arm == "sh"u8: {
        any a = viaAny(concrete(kind));
        return a;
    }
    case {} when arm == "er"u8: {
        any a = asError(kind);
        return a;
    }}

    return default;
}

internal static reflect.Type namerType = reflect.TypeOf((ж<namer>)nil).Elem();

[GoLazy] partial class lazyᴛprobes { internal static slice<probe> probes = new probe[]{
    new("l-isnil", [GoFunc("init.func1")] (any a) => fmt.Sprint(a == nil)),
    new("l-namer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] (any a) => {
        var (n, ok) = a._<namer>(ᐧ);
        if (!ok) {
            return "miss";
        }
        return n.Name();
    }),
    new("l-reassert", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func3")] (any a) => {
        any b = a._<namer>();
        var (n, ok) = b._<namer>(ᐧ);
        if (!ok) {
            return "miss";
        }
        return n.Name();
    }),
    new("l-namernil", [GoFunc("init.func4")] (any a) => fmt.Sprint(a._<namer>() == nil)),
    new("l-error", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func5")] (any a) => {
        var (e, ok) = a._<error>(ᐧ);
        if (!ok) {
            return "miss";
        }
        return e.Error();
    }),
    new("l-errnamer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func6")] (any a) => {
        any b = a._<error>();
        var (n, ok) = b._<namer>(ᐧ);
        if (!ok) {
            return "miss";
        }
        return n.Name();
    }),
    new("l-eqself", [GoFunc("init.func7")] (any a) => fmt.Sprint(AreEqual(a, a))),
    new("l-fmtT", [GoFunc("init.func8")] (any a) => fmt.Sprintf("%T"u8, a)),
    new("l-fmtv", [GoFunc("init.func9")] (any a) => fmt.Sprintf("%v"u8, a)),
    new("kind", [GoFunc("init.func10")] (any a) => reflect.ValueOf(a).Kind().String()),
    new("type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func11")] (any a) => reflect.ValueOf(a).Type().String()),
    new("typeof", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func12")] (any a) => reflect.TypeOf(a).String()),
    new("implements", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func13")] (any a) => fmt.Sprint(reflect.TypeOf(a).Implements(namerType))),
    new("zero", [GoFunc("init.func14")] (any a) => fmt.Sprint(reflect.Zero(reflect.TypeOf(a)).IsNil())),
    new("isnil", [GoFunc("init.func15")] (any a) => fmt.Sprint(reflect.ValueOf(a).IsNil())),
    new("iszero", [GoFunc("init.func16")] (any a) => fmt.Sprint(reflect.ValueOf(a).IsZero())),
    new("pointer", [GoFunc("init.func17")] (any a) => fmt.Sprint(reflect.ValueOf(a).Pointer() == 0)),
    new("nummethod", [GoFunc("init.func18")] (any a) => fmt.Sprint(reflect.ValueOf(a).NumMethod())),
    new("iface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func19")] (any a) => reflect.ValueOf(a).Interface()._<namer>().Name()),
    new("ifacenil", [GoFunc("init.func20")] (any a) => fmt.Sprint(reflect.ValueOf(a).Interface() == nil)),
    new("ifaceT", [GoFunc("init.func21")] (any a) => fmt.Sprintf("%T"u8, reflect.ValueOf(a).Interface())),
    new("method", [GoFunc("init.func22")] (any a) => reflect.ValueOf(a).MethodByName("Name").Call(default)[0].String()),
    new("method0", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func23")] (any a) => {
        var v = reflect.ValueOf(a);
        return reflect.TypeOf(a).Method(0).Name + " "u8 + v.Method(0).Call(default)[0].String();
    }),
    new("call", [GoFunc("init.func24")] (any a) => {
        var @out = reflect.ValueOf(a).Call(slice<reflect.Value>([reflect.ValueOf((nint)1)]));
        return fmt.Sprint(@out[0].Int());
    }),
    new("same", [GoFunc("init.func25")] (any a) => fmt.Sprint(reflect.ValueOf(a) == reflect.ValueOf(a))),
    new("deep", [GoFunc("init.func26")] (any a) => fmt.Sprint(reflect.DeepEqual(a, a))),
    new("setslot", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func27")] (any a) => {
        ref var slot = ref heap<namer>(out var Ꮡslot);
        reflect.ValueOf(Ꮡslot).Elem().Set(reflect.ValueOf(a));
        return Ꮡslot.ValueSlot.Name();
    }),
    new("setany", [GoFunc("init.func28")] (any a) => {
        ref var slot = ref heap<any>(out var Ꮡslot);
        reflect.ValueOf(Ꮡslot).Elem().Set(reflect.ValueOf(a));
        return fmt.Sprintf("%T"u8, Ꮡslot.ValueSlot) + " "u8 + fmt.Sprint(Ꮡslot.ValueSlot == nil);
    }),
    new("setself", [GoFunc("init.func29")] (any a) => {
        var v = reflect.ValueOf(a);
        var s = reflect.New(v.Type()).Elem();
        s.Set(v);
        return fmt.Sprint(s.IsNil());
    }),
    new("convert", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func30")] (any a) => reflect.ValueOf(a).Convert(namerType).Interface()._<namer>().Name()),
    new("fmtvalue", [GoFunc("init.func31")] (any a) => fmt.Sprintf("%v"u8, reflect.ValueOf(a)))
}.slice(); }

internal static partial void runOne(@string arm, @string kind, probe p) { GoFrame ᒐ = default; try {
    var pʗ1 = p;
    defer([GoFunc("runOne.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(arm, kind, pʗ1.name, "= PANIC", r);
        }
    }, ref ᒐ);
    var a = build(arm, kind);
    fmt.Println(arm, kind, p.name, "=", p.run(a));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool skip(@string kind, @string name) {
    return kind == "livestep"u8 && (name == "l-fmtv"u8 || name == "fmtvalue"u8);
}

internal static void main() {
    foreach (var (_, kind) in range(kinds)) {
        foreach (var (_, arm) in range(armsFor(kind))) {
            foreach (var (_, p) in range(probes)) {
                if (skip(kind, p.name)) {
                    continue;
                }
                runOne(arm, kind, p);
            }
        }
    }
}

} // end main_package
