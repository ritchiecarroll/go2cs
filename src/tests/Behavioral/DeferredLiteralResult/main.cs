namespace go;

using errors = errors_package;
using fmt = fmt_package;
using os = os_package;
using strings = strings_package;
using Δsync = sync_package;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object seenˢ = (@string)"seen"u8;

public static any /*printed*/ Print(any v) { any printed = default; GoFrame ᒐ = default; try {
    deferᶠ([GoFunc("Print.func1")] any () => {
        var r = recover(); if (r != nil) {
            return fmt.Sprintf("%v"u8, v);
        }
        printed = seenˢ;
        return printed;
    }, ref ᒐ);
    printed = (nint)1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return printed; }

internal static nint /*n*/ two() { nint n = default; GoFrame ᒐ = default; try {
    deferᶠ([GoFunc("two.func1")] (nint, error) () => {
        n++;
        return (n, default);
    }, ref ᒐ);
    defer([GoFunc("two.func2")] nint (nint k) => {
        n += k;
        return n;
    }, (nint)5, ref ᒐ);
    n = 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static @string /*s*/ recovers() { @string s = default; GoFrame ᒐ = default; try {
    deferᶠ([GoFunc("recovers.func1")] any () => {
        var r = recover(); if (r != nil) {
            s = fmt.Sprint("got ", r);
            return r;
        }
        return default;
    }, ref ᒐ);
    throw panic("p");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static partial nint gos() {
    var c = new channel<nint>(2);
    var cʗ1 = c;
    goǃ(() => ((Func<nint>)([GoFunc("gos.func1")] () => {
        cʗ1.ᐸꟷ(1);
        return 1;
    }))());
    var cʗ2 = c;
    goǃ([GoFunc("gos.func2")] (nint, any) (nint k) => {
        cʗ2.ᐸꟷ(k);
        return (k, default);
    }, (nint)2);
    return ᐸꟷ(c) + ᐸꟷ(c);
}

partial struct closer {
    internal ж<slice<@string>> log;
}

internal static error Close(this closer c) {
    c.log.ValueSlot = append(c.log.ValueSlot, (@string)"closed");
    return errors.New("late");
}

internal static void onlyNil(ж<slice<@string>> log) { GoFrame ᒐ = default; try {
    defer([GoFunc("onlyNil.func1")] error (@string s) => {
        log.ValueSlot = append(log.ValueSlot, s);
        return default;
    }, (@string)"nil", ref ᒐ);
    defer([GoFunc("onlyNil.func2")] error (closer c) => {
        var err = c.Close(); if (err != nil) {
            return fmt.Errorf("w: %w"u8, err);
        }
        return default;
    }, new closer(log), ref ᒐ);
    defer([GoFunc("onlyNil.func3")] (@string, error) (@string s, nint n) => {
        var evalᴛ1 = strings.Repeat(s, n);
        log.ValueSlot = append(log.ValueSlot, evalᴛ1);
        return (s, default);
    }, (@string)"r", (nint)2, ref ᒐ);
    defer([GoFunc("onlyNil.func4")] any (nint n) => {
        if (n > 1) {
            return n;
        }
        return (@string)"s";
    }, (nint)1, ref ᒐ);
    defer([GoFunc("onlyNil.func5")] ж<closer> (nint n) => default, (nint)1, ref ᒐ);
    defer([GoFunc("onlyNil.func6")] slice<nint> (nint n) => default, (nint)1, ref ᒐ);
    defer([GoFunc("onlyNil.func7")] int64 (nint n) => 1, (nint)1, ref ᒐ);
    defer([GoFunc("onlyNil.func8")] error (nint n) => {
        error r = default;
        r = errors.New("x");
        var evalᴛ2 = r.Error();
        log.ValueSlot = append(log.ValueSlot, evalᴛ2);
        return r;
    }, (nint)1, ref ᒐ);
    defer([GoFunc("onlyNil.func9")] fmt.Stringer (nint n) => {
        throw panic("in deferred");
    }, (nint)1, ref ᒐ);
    defer([GoFunc("onlyNil.func10")] error (nint n) => {
        var evalᴛ3 = fmt.Sprint(recover());
        log.ValueSlot = append(log.ValueSlot, evalᴛ3);
        return default;
    }, (nint)1, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct T {
    internal nint n;
}

internal partial struct run_func_R0 /*dyn*/ {
    internal nint x;
}

internal static @string /*s*/ run(this ж<T> Ꮡt) { @string s = default; GoFrame ᒐ = default; try {
    deferᶠ([GoFunc("(*T).run.func1")] ж<T> () => {
        Ꮡt.Value.n++;
        var evalᴛ1 = fmt.Sprint(Ꮡt.Value.n);
        s += evalᴛ1;
        return Ꮡt;
    }, ref ᒐ);
    deferᶠ([GoFunc("(*T).run.func2")] Func<nint> () => [GoFunc("(*T).run.func2.1")] () => Ꮡt.Value.n, ref ᒐ);
    deferᶠ([GoFunc("(*T).run.func3")] (nint a, nint b) () => { nint a = default; nint b = default; GoFrame ᒐ = default; try {
        deferᶠ([GoFunc("(*T).run.func3.1")] error () => {
            a = 5;
            return default;
        }, ref ᒐ);
        var evalᴛ2 = fmt.Sprint(a);
        s += evalᴛ2;
        goto ᒐdone1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone1: return (a, b); }, ref ᒐ);
    deferᶠ([GoFunc("(*T).run.func4")] run_func_R0 () => new run_func_R0(1), ref ᒐ);
    deferᶠ([GoFunc("(*T).run.func5")] [return: GoSigDims("func()([2])")] array<nint> () => {
        Ꮡt.Value.n = 10;
        return new nint[]{}.array(2);
    }, ref ᒐ);
    s = "r";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static void generic<V>(V v, ж<slice<@string>> @out) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    deferᶠ([GoFunc("generic[...].func1")] V () => {
        var evalᴛ1 = fmt.Sprintf("%T"u8, (v.ΔCopy()).OrTypedNilOf());
        @out.ValueSlot = append(@out.ValueSlot, evalᴛ1);
        return v.ΔCopy();
    }, ref ᒐ);
    defer([GoFunc("generic[...].func2")] (V, error) (V w) => {
        w = w.ΔCopy();
        var evalᴛ2 = fmt.Sprint((w.ΔCopy()).OrTypedNilOf());
        @out.ValueSlot = append(@out.ValueSlot, evalᴛ2);
        return (w, default);
    }, v.ΔCopy(), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @string /*s*/ variadic() { @string s = default; GoFrame ᒐ = default; try {
    defer(() => ((Funcꓸꓸꓸ<@string, error>)([GoFunc("variadic.func1")] (params ꓸꓸꓸstring aʗp) => {
        var a = aʗp.slice();
        s = strings.Join(a, "+");
        return default;
    }))(), ref ᒐ);
    defer((ᴛ1, ᴛ2) => ((Funcꓸꓸꓸ<@string, error>)([GoFunc("variadic.func2")] (params ꓸꓸꓸstring aʗp) => {
        var a = aʗp.slice();
        s = strings.Join(a, "+");
        return default;
    }))(ᴛ1, ᴛ2), (@string)"a", (@string)"b", ref ᒐ);
    s = "";
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static @string /*s*/ loop() { @string s = default; GoFrame ᒐ = default; try {
    foreach (var i in range(3)) {
        deferᶠ([GoFunc("loop.func1")] @string () => {
            var evalᴛ1 = fmt.Sprint(i);
            s += evalᴛ1;
            return s;
        }, ref ᒐ);
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static partial nint spawn() {
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    ref var mu = ref heap(new Δsync.Mutex(), out var Ꮡmu);
    nint n = 0;
    [GoFunc("spawn.func1")] void add(nint k) {
        Ꮡmu.Lock();
        n += k;
        Ꮡmu.Unlock();
    }
    Ꮡwg.Add(6);
    var addʗ1 = add;
    goǃ(() => ((Func<error>)([GoFunc("spawn.func2")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        addʗ1(1);
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }))());
    var addʗ2 = add;
    goǃ([GoFunc("spawn.func3")] error (nint k) => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        addʗ2(k);
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }, (nint)10);
    var addʗ3 = add;
    goǃ([GoFunc("spawn.func4")] (any, error) (nint k, nint l) => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        addʗ3(k * l);
        return (default, default);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }, (nint)10, (nint)10);
    var addʗ4 = add;
    goǃ(() => ((Func<any>)([GoFunc("spawn.func5")] () => { any r = default; GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        var addʗ5 = addʗ4;
        deferᶠ([GoFunc("spawn.func5.1")] any () => {
            r = recover();
            addʗ5(1000);
            return r;
        }, ref ᒐ);
        throw panic("in go");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return r; }))());
    var addʗ6 = add;
    goǃ(() => ((Func<slice<nint>>)([GoFunc("spawn.func6")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        addʗ6(10000);
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }))());
    var addʗ7 = add;
    goǃ((ᴛ1, ᴛ2) => ((Funcꓸꓸꓸ<nint, error>)([GoFunc("spawn.func7")] (params ꓸꓸꓸnint aʗp) => { GoFrame ᒐ = default; try {
        var a = aʗp.sslice();
        defer(Ꮡwg.Done, ref ᒐ);
        addʗ7(len(a) * 100000);
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }))(ᴛ1, ᴛ2), 1, 2);
    Ꮡwg.Wait();
    return n;
}

internal static @string /*s*/ nested() { @string s = default; GoFrame ᒐ = default; try {
    deferᶠ([GoFunc("nested.func1")] any () => { GoFrame ᒐ = default; try {
        var r = recover();
        s = fmt.Sprint(s, r);
        deferᶠ([GoFunc("nested.func1.1")] any () => {
            var evalᴛ1 = fmt.Sprint(recover());
            s += evalᴛ1;
            return default;
        }, ref ᒐ);
        throw panic("two");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("one");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static void more() { GoFrame ᒐ = default; try {
    ref var @out = ref heap<slice<@string>>(out var Ꮡout);
    generic(1.5D, Ꮡout);
    generic((@string)"g", Ꮡout);
    var evalᴛ1 = (Ꮡ(new T())).run();
    var evalᴛ2 = variadic();
    var evalᴛ3 = loop();
    var evalᴛ4 = spawn();
    var evalᴛ5 = nested();
    fmt.Println(evalᴛ1, @out, evalᴛ2, evalᴛ3, evalᴛ4, evalᴛ5);
    {
        var (f, err) = os.Open(os.DevNull); if (err == nil) {
            var fʗ1 = f;
            deferᶠ([GoFunc("more.func1")] error () => {
                fmt.Println("closing");
                return fʗ1.Close();
            }, ref ᒐ);
        }
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    fmt.Println(Print((nint)3), two(), recovers(), gos());
    ref var log = ref heap<slice<@string>>(out var Ꮡlog);
    func([GoFunc("main.func1")] () => { GoFrame ᒐ = default; try {
        deferᶠ([GoFunc("main.func1.1")] any () => recover(), ref ᒐ);
        onlyNil(Ꮡlog);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    fmt.Println(log);
    more();
}

} // end main_package
