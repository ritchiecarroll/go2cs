namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using encoding;

partial class main_package {

partial class namedPtr /*ж<nint>*/;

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
        any v = default;
        setAny(ref (Ꮡ(v)).DerefOrNull());
        return fmt.Sprint(v);
    }),
    new("ptr", [GoFunc("init.func2")] () => {
        ж<nint> p = default;
        setPtr(ref (Ꮡ(p)).DerefOrNull());
        return fmt.Sprint(p.Value);
    }),
    new("namedptr", [GoFunc("init.func3")] () => {
        namedPtr q = default;
        setNamedPtr(ref (Ꮡ(q)).DerefOrNull());
        return fmt.Sprint(q.Value);
    }),
    new("error", [GoFunc("init.func4")] () => {
        error err = default;
        setErr(ref (Ꮡ(err)).DerefOrNull());
        return fmt.Sprint(err);
    }),
    new("json", [GoFunc("init.func5")] () => {
        any v = default;
        var err = json.Unmarshal(slice<byte>(@"{""a"":1}"u8), Ꮡ(v)); if (err != nil) {
            return err.Error();
        }
        return fmt.Sprint(v);
    }),
    new("nested", [GoFunc("init.func6")] () => {
        ref var v = ref heap<any>(out var Ꮡv);
        [GoFunc("init.func6.1")] void g() {
            setAny(ref (Ꮡv).DerefOrNull());
        }
        g();
        return fmt.Sprint(Ꮡv.ValueSlot);
    }),
    new("slice", [GoFunc("init.func7")] () => {
        slice<nint> s = default;
        grow(ref (Ꮡ(s)).DerefOrNull());
        return fmt.Sprint(s);
    }),
    new("map", [GoFunc("init.func8")] () => {
        map<@string, nint> m = default;
        makeMap(ref (Ꮡ(m)).DerefOrNull());
        return fmt.Sprint(m);
    }),
    new("func", [GoFunc("init.func9")] () => {
        Func<nint> f = default;
        setFunc(ref (Ꮡ(f)).DerefOrNull());
        return fmt.Sprint(f());
    }),
    new("chan", [GoFunc("init.func10")] () => {
        channel<nint> c = default;
        makeChan(ref (Ꮡ(c)).DerefOrNull());
        return fmt.Sprint(cap(c));
    }),
    new("methodvalue", [GoFunc("init.func11")] () => {
        any v = default;
        var f = (ж<any> p1) => new setter((@string)"mv").put(p1);
        f(Ꮡ(v));
        return fmt.Sprint(v);
    }),
    new("methodexpr", [GoFunc("init.func12")] () => {
        any v = default;
        var g = ((Action<setter, ж<any>>)(main_package.put));
        g(new setter((@string)"me"), Ꮡ(v));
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
    any v = default;
    ж<nint> p = default;
    setAny(ref (Ꮡ(v)).DerefOrNull());
    setPtr(ref (Ꮡ(p)).DerefOrNull());
    return fmt.Sprint(v, " ", p.Value);
}; }

internal static @string computed = func([GoFunc("init.func16")] @string () => { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("init.func16.1")] () => {
        var r = recover(); if (r != nil) {
            s = fmt.Sprint("panic: ", r);
        }
    }, ref ᒐ);
    error err = default;
    setErr(ref (Ꮡ(err)).DerefOrNull());
    s = err.Error(); goto ᒐdone;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return s; })();

internal static void run(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name + ":", "panic:", r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Println(name + ":", evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    foreach (var (_, c) in range(cases)) {
        run(c.name, c.f);
    }
    run("single", single);
    fmt.Println("computed:", computed);
}

} // end main_package
