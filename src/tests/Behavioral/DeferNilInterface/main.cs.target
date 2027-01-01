namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

partial interface Closer {
    error Close();
    void Reset();
    nint Put(@string s);
    nint Sum(params ꓸꓸꓸnint xsʗp);
    nint Take(any v);
}

partial struct @file {
    internal @string name;
}

internal static error Close(this ref @file f) {
    fmt.Println("  close", f.name);
    return default;
}

internal static void Reset(this ref @file f) { fmt.Println("  reset", f.name); }
internal static nint Put(this ref @file f, @string s) {
    fmt.Println("  put", f.name, s);
    return len(s);
}

internal static nint Sum(this ref @file f, params ꓸꓸꓸnint xsʗp) {
    var xs = xsʗp.sslice();

    fmt.Println("  sum", f.name, len(xs));
    return len(xs);
}

internal static nint Take(this ref @file f, any v) {
    fmt.Println("  take", f.name, v);
    return 0;
}

partial struct holder {
    internal Closer c;
}

partial struct wrap {
    /*embed*/ public Closer Closer;
}

partial struct outer {
    /*embed*/ internal ж<wrap> wrap;
}

partial struct outerValue {
    /*embed*/ internal wrap wrap;
}

partial struct server {
    internal Closer conn;
}

internal static partial void serve(this ж<server> Ꮡs) { GoFrame ᒐ = default; try {
    ref var s = ref Ꮡs.DerefOrNull();

    fmt.Println("  serving", s.conn != nil);
    deferᶠ(Ꮡs.Value.conn.Close, ref ᒐ);
    s.conn = new fileжCloser(Ꮡ(new @file("other")));
    fmt.Println("  committed");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static Closer global;

internal static (Closer, error) open(@string name) {
    if (name == ""u8) {
        return (default, errors.New("open failed"));
    }
    return (new fileжCloser(Ꮡ(new @file(name))), default);
}

internal static Closer next(ref nint calls, @string name) {
    calls++;
    var (c, _) = open(name);
    return c;
}

internal static partial void run(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("run.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panicked:", r);
        } else {
            fmt.Println(name, "returned");
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @string trace(@string s) {
    fmt.Println("  trace", s);
    return s;
}

internal static (@string, error) pair() { return ("pair", default); }

internal static void main() {
    foreach (var (_, name) in range(slice<@string>(["", "f"]))) {
        fmt.Printf("name %q\n"u8, name);

        run("variable", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
            var (c, err) = open(name);
            deferᶠ(c.Close, ref ᒐ);
            fmt.Println("  committed", err);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("no result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            defer(c.Reset, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            ref var h = ref heap<holder>(new holder(c), out var Ꮡh);
            deferᶠ(h.c.Close, ref ᒐ);
            h.c = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("pointer field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var h = Ꮡ(new holder(c));
            deferᶠ(h.c.Close, ref ᒐ);
            h.c = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("map entry", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var m = new map<@string, Closer>{};
            if (c != nil) {
                m["a"] = c;
            }
            deferᶠ(m["a"].Close, ref ᒐ);
            m["a"] = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("slice element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var s = slice<Closer>([c]);
            deferᶠ(s[0].Close, ref ᒐ);
            s[0] = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            ref var w = ref heap<wrap>(new wrap(c), out var Ꮡw);
            deferᶠ(w.Closer.Close, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var w = Ꮡ(new wrap(c));
            deferᶠ((~w).Closer.Close, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded twice", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            ref var o = ref heap<outer>(new outer(Ꮡ(new wrap(c))), out var Ꮡo);
            deferᶠ(o.wrap.Value.Closer.Close, ref ᒐ);
            o.wrap.Closer = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded twice, no result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var o = Ꮡ(new outerValue(new wrap(c)));
            defer(o.Value.wrap.Closer.Reset, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("type assertion", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            any v = Ꮡ(new wrap(c));
            deferᶠ(v._<ж<wrap>>().Closer.Close, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("receiver's field", [GoFunc("main.func12")] () => {
            var (c, _) = open(name);
            (Ꮡ(new server(c))).serve();
        });
        run("package variable", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
            (global, _) = open(name);
            deferᶠ(global.Close, ref ᒐ);
            global = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("reassigned", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            deferᶠ(c.Close, ref ᒐ);
            c = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed", c != nil);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("constant argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ1 = c;
            defer(cʗ1.Put, (@string)"x", ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            @string s = name + "y"u8;
            var cʗ2 = c;
            defer(cʗ2.Put, s, ref ᒐ);
            s = "late";
            fmt.Println("  committed", s);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("no variadic argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            defer(ᴛ0 => ᴛ0.Sum(), builtin.nonnil(c), ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("variadic arguments", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ3 = c;
            defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0.Sum(ᴛ1, ᴛ2), builtin.nonnil(cʗ3), 1, len(name), ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("spread", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var xs = slice<nint>([1, 2]);
            var cʗ4 = c;
            defer((ᴛ0, ᴛ1) => ᴛ0.Sum(ᴛ1.ꓸꓸꓸ), builtin.nonnil(cʗ4), xs, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("interface argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            nint n = len(name);
            var cʗ5 = c;
            defer((ᴛ0, ᴛ1) => ᴛ0.Take(ᴛ1), builtin.nonnil(cʗ5), n, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("call result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => { GoFrame ᒐ = default; try {
            ref var calls = ref heap<nint>(0, out var Ꮡcalls);
            defer([GoFunc("main.func21.1")] () => {
                fmt.Println("  calls", Ꮡcalls.Value);
            }, ref ᒐ);
            deferᶠ(next(ref (Ꮡcalls).DerefOrNull(), name).Close, ref ᒐ);
            fmt.Println("  committed", Ꮡcalls.Value);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("loop", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => { GoFrame ᒐ = default; try {
            foreach (var i in range(2)) {
                var (c, _) = open(name);
                deferᶠ(c.Close, ref ᒐ);
                fmt.Println("  registered", i);
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("method value", [GoFunc("main.func23")] () => {
            var (c, _) = open(name);
            
            var cʗ6 = c;
            var f = builtin.nonnil(cʗ6).Close;
            fmt.Println("  bound", f != nil);
        });
        run("discarded method value", [GoFunc("main.func24")] () => {
            var (c, _) = open(name);
            
            var cʗ7 = c;
            _ = (Func<error>)(builtin.nonnil(cʗ7).Close);
            fmt.Println("  bound");
        });
        run("discarded no result method value", [GoFunc("main.func25")] () => {
            var (c, _) = open(name);
            
            var cʗ8 = c;
            _ = (Action)(builtin.nonnil(cʗ8).Reset);
            fmt.Println("  bound");
        });
    }

    run("nil error", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func26")] () => { GoFrame ᒐ = default; try {
        var (_, err) = pair();
        deferᶠ(err.Error, ref ᒐ);
        fmt.Println("  committed");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    run("nil error value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func27")] () => { GoFrame ᒐ = default; try {
        var (_, err) = open("");
        deferᶠ(err.Error, ref ᒐ);
        fmt.Println("  committed");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

    Closer none = default;

    var noneʗ1 = none;
    run("go", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func28")] () => {
        goǃ(ᴛ0 => ᴛ0.Close(), builtin.nonnil(noneʗ1));
        fmt.Println("  spawned");
    });
    var noneʗ2 = none;
    run("go no result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func29")] () => {
        goǃ(noneʗ2.Reset);
        fmt.Println("  spawned");
    });
    var noneʗ3 = none;
    run("go constant argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func30")] () => {
        var noneʗ4 = noneʗ3;
        goǃ((ᴛ0, ᴛ1) => ᴛ0.Put(ᴛ1), builtin.nonnil(noneʗ4), (@string)"x");
        fmt.Println("  spawned");
    });
    run("go field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func31")] () => {
        ref var h = ref heap<holder>(new holder(), out var Ꮡh);
        goǃ(ᴛ0 => ᴛ0.Close(), builtin.nonnil(h.c));
        fmt.Println("  spawned");
    });
    var noneʗ5 = none;
    run("go spread", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func32")] () => {
        var noneʗ6 = noneʗ5;
        goǃ((ᴛ0, ᴛ1) => ᴛ0.Sum(ᴛ1.ꓸꓸꓸ), builtin.nonnil(noneʗ6), slice<nint>([1]));
        fmt.Println("  spawned");
    });
}

} // end main_package
