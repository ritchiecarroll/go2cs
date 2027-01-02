namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;
using encoding;

partial class main_package {

partial struct namedPtr /*ж<nint>*/;

partial struct named {
    internal nint n;
}

internal static void setAny(ref any p) { p = (nint)42; }

internal static void setPtr(ref ж<nint> pp) {
    ref var x = ref heap<nint>(7, out var Ꮡx);
    pp = Ꮡx;
}

internal static void setNamedPtr(ref namedPtr pp) {
    ref var x = ref heap<nint>(8, out var Ꮡx);
    pp = Ꮡx;
}

internal static void setErr(ref error p) { p = fmt.Errorf("boom"u8); }
internal static void grow(ref slice<nint> p) { p = append(p, (nint)1, (nint)2, (nint)3); }
internal static void makeMap(ref map<@string, nint> p) { p = new map<@string, nint>{["x"] = 1}; }
internal static void setFunc(ref Func<nint> p) { p = [GoFunc("setFunc.func1")] nint () => 9; }
internal static void makeChan(ref channel<nint> p) { p = new channel<nint>(2); }
internal static void setInt(ref nint p) { p = 5; }
internal static void setNamed(ref named p) { p.n = 6; }

partial struct setter {
    internal any val;
}

internal static void put(this setter s, ж<any> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    p = s.val;
}


partial struct casesᴛ1 /*dyn*/ {
    internal @string name;
    internal Func<@string> f;
}
[GoLazy] partial class lazyᴛcases { internal static slice<casesᴛ1> cases = new casesᴛ1[]{
    new("any", [GoFunc("init.func1")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        setAny(ref (Ꮡv).DerefOrNull());
        return fmt.Sprint(v);
    }),
    new("ptr", [GoFunc("init.func2")] () => {
        ref var p = ref heap<ж<nint>>(out var Ꮡp);
        setPtr(ref (Ꮡp).DerefOrNull());
        return fmt.Sprint(p.Value);
    }),
    new("namedptr", [GoFunc("init.func3")] () => {
        ref var q = ref heap<namedPtr>(out var Ꮡq);
        setNamedPtr(ref (Ꮡq).DerefOrNull());
        return fmt.Sprint(q.Value);
    }),
    new("error", [GoFunc("init.func4")] () => {
        ref var err = ref heap<error>(out var Ꮡerr);
        setErr(ref (Ꮡerr).DerefOrNull());
        return fmt.Sprint(err);
    }),
    new("json", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func5")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        var err = json.Unmarshal(slice<byte>(@"{""a"":1}"u8), Ꮡv); if (err != nil) {
            return err.Error();
        }
        return fmt.Sprint(v);
    }),
    new("nested", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func6")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        [GoFunc("init.func6.1")] void g() {
            setAny(ref (Ꮡv).DerefOrNull());
        }
        g();
        return fmt.Sprint(Ꮡv.ValueSlot);
    }),
    new("slice", [GoFunc("init.func7")] () => {
        ref var s = ref heap<slice<nint>>(out var Ꮡs);
        grow(ref (Ꮡs).DerefOrNull());
        return fmt.Sprint(s);
    }),
    new("map", [GoFunc("init.func8")] () => {
        ref var m = ref heap<map<@string, nint>>(out var Ꮡm);
        makeMap(ref (Ꮡm).DerefOrNull());
        return fmt.Sprint(m);
    }),
    new("func", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func9")] () => {
        ref var f = ref heap<Func<nint>>(out var Ꮡf);
        setFunc(ref (Ꮡf).DerefOrNull());
        return fmt.Sprint(f());
    }),
    new("chan", [GoFunc("init.func10")] () => {
        ref var c = ref heap<channel<nint>>(out var Ꮡc);
        makeChan(ref (Ꮡc).DerefOrNull());
        return fmt.Sprint(cap(c));
    }),
    new("methodvalue", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func11")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        var f = [GoWrapper("setter.put-fm")] (ж<any> p1) => new setter((@string)"mv").put(p1);
        f(Ꮡv);
        return fmt.Sprint(v);
    }),
    new("methodexpr", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func12")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        var g = ((Action<setter, ж<any>>)(main_package.put));
        g(new setter((@string)"me"), Ꮡv);
        return fmt.Sprint(v);
    }),
    new("int", [GoFunc("init.func13")] () => {
        ref var n = ref heap(new nint(), out var Ꮡn);
        setInt(ref (Ꮡn).DerefOrNull());
        return fmt.Sprint(n);
    }),
    new("struct", [GoFunc("init.func14")] () => {
        ref var s = ref heap(new named(), out var Ꮡs);
        setNamed(ref (Ꮡs).DerefOrNull());
        return fmt.Sprint(s.n);
    })
}.slice(); }

[GoLazy] partial class lazyᴛsingle { internal static Func<@string> single = [GoFunc("init.func15")] () => {
    ref var v = ref heap<any>(out var Ꮡv);
    ref var p = ref heap<ж<nint>>(out var Ꮡp);
    setAny(ref (Ꮡv).DerefOrNull());
    setPtr(ref (Ꮡp).DerefOrNull());
    return fmt.Sprint(v, " ", p.Value);
}; }

partial struct holder {
    internal Func<@string> f;
}

[GoLazy] partial class lazyᴛfield { internal static holder field = new holder(f: [GoFunc("init.func16")] () => {
    ref var v = ref heap<any>(out var Ꮡv);
    ref var p = ref heap<ж<nint>>(out var Ꮡp);
    setAny(ref (Ꮡv).DerefOrNull());
    setPtr(ref (Ꮡp).DerefOrNull());
    return fmt.Sprint(v, " ", p.Value);
}); }

internal static @string computed = func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func17")] @string () => { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("init.func17.1")] () => {
        var r = recover(); if (r != nil) {
            s = fmt.Sprint("panic: ", r);
        }
    }, ref ᒐ);
    ref var err = ref heap<error>(out var Ꮡerr);
    setErr(ref (Ꮡerr).DerefOrNull());
    s = err.Error(); goto ᒐdone;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return s; })();

internal static partial void run(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name + ":", "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name + ":", f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    foreach (var (_, c) in range(cases)) {
        run(c.name, c.f);
    }
    run("single", single);
    run("second", second);
    run("field", field.f);
    fmt.Println("computed:", computed);
}

} // end main_package
