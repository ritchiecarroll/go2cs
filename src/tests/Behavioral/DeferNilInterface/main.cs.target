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

internal static void serve(this ж<server> Ꮡs) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var s = ref Ꮡs.DerefOrNull();

    fmt.Println("  serving", s.conn != nil);
    /* defer s.conn.Close() */ ᒐd1 = true;
    s.conn = new fileжCloser(Ꮡ(new @file("other")));
    fmt.Println("  committed");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡs.DerefOrNull().conn.Close(); ᒐ.Run(); } }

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

internal static void run(@string name, Action f) { GoFrame ᒐ = default; try {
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

        run("variable", [GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
            var (c, err) = open(name);
            var cʗ1 = c;
            defer(() => cʗ1.Close(), ref ᒐ);
            fmt.Println("  committed", err);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("no result", [GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ2 = c;
            defer(cʗ2.Reset, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("field", [GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            ref var h = ref heap<holder>(new holder(c), out var Ꮡh);
            var hʗ1 = h;
            defer(ᴛ0 => ᴛ0.Close(), hʗ1.c, ref ᒐ);
            h.c = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("pointer field", [GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var h = Ꮡ(new holder(c));
            var hʗ2 = h;
            defer(ᴛ0 => ᴛ0.Close(), hʗ2.c, ref ᒐ);
            h.c = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("map entry", [GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var m = new map<@string, Closer>{};
            if (c != nil) {
                m["a"] = c;
            }
            var mʗ1 = m;
            defer(ᴛ0 => ᴛ0.Close(), mʗ1["a"], ref ᒐ);
            m["a"] = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("slice element", [GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var s = slice<Closer>([c]);
            var sʗ1 = s;
            defer(ᴛ0 => ᴛ0.Close(), sʗ1[0], ref ᒐ);
            s[0] = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded", [GoFunc("main.func7")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            ref var w = ref heap<wrap>(new wrap(c), out var Ꮡw);
            var wʗ1 = w;
            defer(() => wʗ1.Closer.Close(), ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded pointer", [GoFunc("main.func8")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var w = Ꮡ(new wrap(c));
            var wʗ2 = w;
            defer(() => (~wʗ2).Closer.Close(), ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded twice", [GoFunc("main.func9")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            ref var o = ref heap<outer>(new outer(Ꮡ(new wrap(c))), out var Ꮡo);
            var oʗ1 = o;
            defer(() => oʗ1.Close(), ref ᒐ);
            o.wrap.Closer = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("embedded twice, no result", [GoFunc("main.func10")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var o = Ꮡ(new outerValue(new wrap(c)));
            var oʗ2 = o;
            defer(oʗ2.Reset, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("type assertion", [GoFunc("main.func11")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            any v = Ꮡ(new wrap(c));
            var vʗ1 = v;
            defer(ᴛ0 => ᴛ0.Close(), vʗ1._<ж<wrap>>().Closer, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("receiver's field", [GoFunc("main.func12")] () => {
            var (c, _) = open(name);
            (Ꮡ(new server(c))).serve();
        });
        run("package variable", [GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
            (global, _) = open(name);
            defer(ᴛ0 => ᴛ0.Close(), global, ref ᒐ);
            global = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("reassigned", [GoFunc("main.func14")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ3 = c;
            defer(() => cʗ3.Close(), ref ᒐ);
            c = new fileжCloser(Ꮡ(new @file("other")));
            fmt.Println("  committed", c != nil);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("constant argument", [GoFunc("main.func15")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ4 = c;
            defer(cʗ4.Put, (@string)"x", ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("argument", [GoFunc("main.func16")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            @string s = name + "y"u8;
            var cʗ5 = c;
            defer(cʗ5.Put, s, ref ᒐ);
            s = "late";
            fmt.Println("  committed", s);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("no variadic argument", [GoFunc("main.func17")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ6 = c;
            defer(() => cʗ6.Sum(), ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("variadic arguments", [GoFunc("main.func18")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var cʗ7 = c;
            defer(ᴛ1 => cʗ7.Sum(1, ᴛ1), len(name), ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("spread", [GoFunc("main.func19")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            var xs = slice<nint>([1, 2]);
            var cʗ8 = c;
            defer(ᴛ1 => cʗ8.Sum(ᴛ1.ꓸꓸꓸ), xs, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("interface argument", [GoFunc("main.func20")] () => { GoFrame ᒐ = default; try {
            var (c, _) = open(name);
            nint n = len(name);
            var cʗ9 = c;
            defer(ᴛ1 => cʗ9.Take(ᴛ1), n, ref ᒐ);
            fmt.Println("  committed");
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("call result", [GoFunc("main.func21")] () => { GoFrame ᒐ = default; try {
            ref var calls = ref heap<nint>(0, out var Ꮡcalls);
            defer([GoFunc("main.func21.1")] () => {
                fmt.Println("  calls", Ꮡcalls.Value);
            }, ref ᒐ);
            defer(ᴛ0 => ᴛ0.Close(), next(ref (Ꮡcalls).DerefOrNull(), name), ref ᒐ);
            fmt.Println("  committed", Ꮡcalls.Value);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("loop", [GoFunc("main.func22")] () => { GoFrame ᒐ = default; try {
            foreach (var i in range(2)) {
                var (c, _) = open(name);
                var cʗ10 = c;
                defer(() => cʗ10.Close(), ref ᒐ);
                fmt.Println("  registered", i);
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        run("method value", [GoFunc("main.func23")] () => {
            var (c, _) = open(name);
            
            var cʗ11 = c;
            var f = cʗ11.Close;
            fmt.Println("  bound", f != nil);
        });
        run("discarded method value", [GoFunc("main.func24")] () => {
            var (c, _) = open(name);
            
            var cʗ12 = c;
            _ = (Func<error>)(cʗ12.Close);
            fmt.Println("  bound");
        });
        run("discarded no result method value", [GoFunc("main.func25")] () => {
            var (c, _) = open(name);
            
            var cʗ13 = c;
            _ = (Action)(cʗ13.Reset);
            fmt.Println("  bound");
        });
    }

    run("nil error", [GoFunc("main.func26")] () => { GoFrame ᒐ = default; try {
        var (_, err) = pair();
        var errʗ1 = err;
        defer(() => errʗ1.Error(), ref ᒐ);
        fmt.Println("  committed");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    run("nil error value", [GoFunc("main.func27")] () => { GoFrame ᒐ = default; try {
        var (_, err) = open("");
        var errʗ2 = err;
        defer(() => errʗ2.Error(), ref ᒐ);
        fmt.Println("  committed");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });

    Closer none = default;

    var noneʗ1 = none;
    run("go", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func28")] () => {
        var noneʗ2 = noneʗ1;
        goǃ(() => noneʗ2.Close());
        fmt.Println("  spawned");
    });
    var noneʗ3 = none;
    run("go no result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func29")] () => {
        var noneʗ4 = noneʗ3;
        goǃ(noneʗ4.Reset);
        fmt.Println("  spawned");
    });
    var noneʗ5 = none;
    run("go constant argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func30")] () => {
        var noneʗ6 = noneʗ5;
        goǃ(() => noneʗ6.Put("x"));
        fmt.Println("  spawned");
    });
    run("go field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func31")] () => {
        ref var h = ref heap<holder>(new holder(), out var Ꮡh);
        var hʗ3 = h;
        goǃ(ᴛ0 => ᴛ0.Close(), hʗ3.c);
        fmt.Println("  spawned");
    });
    var noneʗ7 = none;
    run("go spread", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func32")] () => {
        var noneʗ8 = noneʗ7;
        goǃ(ᴛ1 => noneʗ8.Sum(ᴛ1.ꓸꓸꓸ), slice<nint>([1]));
        fmt.Println("  spawned");
    });
}

} // end main_package
