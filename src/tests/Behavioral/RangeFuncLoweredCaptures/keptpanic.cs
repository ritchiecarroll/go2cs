namespace go;

using errors = errors_package;
using fmt = fmt_package;
using runtime = runtime_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static channel<nint> blockCh = new channel<nint>(100);

internal static void block() {
    blockCh.ᐸꟷ(1);
    ᐸꟷ(blockCh);
}

internal static partial void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "| panicked:", r);
        } else {
            fmt.Println(name, "| returned");
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void iterDone(Func<nint, bool> yield) { GoFrame ᒐ = default; try {
    var done = false;
    defer([GoFunc("iterDone.func1")] () => {
        fmt.Print("[done ", done, "] ");
    }, ref ᒐ);
    foreach (var i in range(3)) {
        if (!yield(i)) {
            fmt.Print("[stopped] ");
            break;
        }
    }
    done = true;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void iterPairs(Func<@string, nint, bool> yield) { GoFrame ᒐ = default; try {
    defer([GoFunc("iterPairs.func1")] () => {
        var r = recover();
        fmt.Print("[iterPairs recovered ", r, "] ");
        if (r != nil) {
            throw panic(r);
        }
    }, ref ᒐ);
    _ = yield("a", 1) && yield("b", 2);
    fmt.Print("[iterPairs after] ");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void iterNone(Func<bool> yield) { GoFrame ᒐ = default; try {
    defer(() => fmt.Print("[iterNone defer] "), ref ᒐ);
    while (yield()) {
    }
    fmt.Print("[iterNone after] ");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void iterSwallow(Func<nint, bool> yield) { GoFrame ᒐ = default; try {
    defer([GoFunc("iterSwallow.func1")] () => {
        fmt.Print("[swallowed ", recover(), "] ");
    }, ref ᒐ);
    yield(1);
    fmt.Print("[after] ");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void iterSwallowOn(Func<nint, bool> yield) {
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("iterSwallowOn.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("iterSwallowOn.func1.1")] () => {
            fmt.Print("[on ", recover(), "] ");
        }, ref ᒐ);
        yield(1);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    yield(2);
}

internal static partial void iterRecoverMisuse(Func<nint, bool> yield) {
    func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("iterRecoverMisuse.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("iterRecoverMisuse.func1.1")] () => {
            fmt.Print("[misuse ", recover(), "] ");
        }, ref ᒐ);
        yield(1);
        yield(2);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

internal static partial void iterReplace(Func<nint, bool> yield) { GoFrame ᒐ = default; try {
    defer([GoFunc("iterReplace.func1")] () => {
        throw panic(fmt.Sprint("new ", recover()));
    }, ref ᒐ);
    yield(1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void iterIgnores(Func<nint, bool> yield) {
    yield(1);
    yield(2);
}

internal static Action<Func<nint, bool>> iterWraps(Action<Func<nint, bool>> @in) {
    return [MethodImpl(MethodImplOptions.NoInlining), GoFunc("iterWraps.func1")] (Func<nint, bool> yield) => { GoFrame ᒐ = default; try {
        defer(() => fmt.Print("[wrap defer] "), ref ᒐ);
        // range over func on a coroutine: body can park
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var v in range(@in, loopᴛ1)) {
            block();
            if (!yield(v * 10)) {
                fmt.Print("[wrap stop] ");
                return;
            }
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
        fmt.Print("[wrap end] ");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
}

partial struct txn {
    internal slice<@string> log;
}

internal static partial void rows(this ж<txn> Ꮡt, Func<nint, bool> yield) { GoFrame ᒐ = default; try {
    var ok = false;
    defer([GoFunc("(*txn).rows.func1")] () => {
        if (ok) {
            Ꮡt.Value.log = append(Ꮡt.Value.log, (@string)"commit");
        } else {
            Ꮡt.Value.log = append(Ꮡt.Value.log, (@string)"rollback");
        }
    }, ref ᒐ);
    foreach (var i in range(2)) {
        if (!yield(i)) {
            break;
        }
    }
    ok = true;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct bodyErr {
    internal nint n;
}

internal static @string Error(this ref bodyErr e) { return fmt.Sprint("bodyErr", e.n); }

internal static void panicBesideDefer(bool p) { GoFrame ᒐ = default; try {
    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>(iterDone, loopᴛ1)) {
        defer(ᴛ1 => fmt.Print("[body defer ", ᴛ1, "] "), i, ref ᒐ);
        if (p && i == 1) {
            throw panic("body");
        }
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static @string leaveNested(nint p) {
outer:
    // range over func on a coroutine: body can park
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var i in range<nint>(iterDone, loopᴛ1)) {
        // range over func on a coroutine: body can park
        var loopᴛ2 = new golib.RangeFuncLoop();
        try { foreach (var (k, v) in range<@string, nint>(iterPairs, loopᴛ2)) {
            block();
            switch (ᐧ) {
            case {} when p is 0: {
                goto continue_outer;
                break;
            }
            case {} when p is 1: {
                goto break_outer;
                break;
            }
            case {} when p is 2: {
                return fmt.Sprint("ret ", i, k, v);
            }
            case {} when p is 3: {
                throw panic("deep");
                break;
            }}

        } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
continue_outer:;
    }
break_outer:; } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    return "end";
}

internal static partial void keptPanics() {
    attempt("panic", [GoFunc("keptPanics.func1")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ1 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ1)) {
            block();
            if (i == 1) {
                throw panic("p");
            }
        } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    });
    attempt("break", [GoFunc("keptPanics.func2")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ2 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ2)) {
            block();
            if (i == 1) {
                break;
            }
        } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }
    });
    attempt("end", [GoFunc("keptPanics.func3")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ3 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ1 in range<nint>(iterDone, loopᴛ3)) {
            block();
        } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }
    });
    attempt("return", [GoFunc("keptPanics.func4")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ4 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ4)) {
            block();
            if (i == 0) {
                return;
            }
        } } catch (Exception ᒐe) when (loopᴛ4.Unwinds(ᒐe)) { throw; }
    });
    attempt("seq2", [GoFunc("keptPanics.func5")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ5 = new golib.RangeFuncLoop();
        try { foreach (var (k, v) in range<@string, nint>(iterPairs, loopᴛ5)) {
            block();
            throw panic(fmt.Sprint(k, v));
        } } catch (Exception ᒐe) when (loopᴛ5.Unwinds(ᒐe)) { throw; }
    });
    attempt("iterPairs break", [GoFunc("keptPanics.func6")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ6 = new golib.RangeFuncLoop();
        try { foreach ((_, _) in range<@string, nint>(iterPairs, loopᴛ6)) {
            block();
            break;
        } } catch (Exception ᒐe) when (loopᴛ6.Unwinds(ᒐe)) { throw; }
    });
    attempt("seq0", [GoFunc("keptPanics.func7")] () => {
        nint n = 0;
        // range over func on a coroutine: body can park
        var loopᴛ7 = new golib.RangeFuncLoop();
        try { foreach (object _ᴛ2 in range(iterNone, loopᴛ7)) {
            block();
            n++; if (n == 2) {
                throw panic("zero");
            }
        } } catch (Exception ᒐe) when (loopᴛ7.Unwinds(ᒐe)) { throw; }
    });
    attempt("iterNone break", [GoFunc("keptPanics.func8")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ8 = new golib.RangeFuncLoop();
        try { foreach (object _ᴛ3 in range(iterNone, loopᴛ8)) {
            block();
            break;
        } } catch (Exception ᒐe) when (loopᴛ8.Unwinds(ᒐe)) { throw; }
    });
    attempt("swallow", [GoFunc("keptPanics.func9")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ9 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ4 in range<nint>(iterSwallow, loopᴛ9)) {
            block();
            throw panic("s");
        } } catch (Exception ᒐe) when (loopᴛ9.Unwinds(ᒐe)) { throw; }
    });
    attempt("iterSwallow on", [GoFunc("keptPanics.func10")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ10 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ5 in range<nint>(iterSwallowOn, loopᴛ10)) {
            block();
            throw panic("s");
        } } catch (Exception ᒐe) when (loopᴛ10.Unwinds(ᒐe)) { throw; }
    });
    attempt("replace", [GoFunc("keptPanics.func11")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ11 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ6 in range<nint>(iterReplace, loopᴛ11)) {
            block();
            throw panic("s");
        } } catch (Exception ᒐe) when (loopᴛ11.Unwinds(ᒐe)) { throw; }
    });
    attempt("misuse recovered", [GoFunc("keptPanics.func12")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ12 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ7 in range<nint>(iterRecoverMisuse, loopᴛ12)) {
            block();
            break;
        } } catch (Exception ᒐe) when (loopᴛ12.Unwinds(ᒐe)) { throw; }
    });
    attempt("ignores", [GoFunc("keptPanics.func13")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ13 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ8 in range<nint>(iterIgnores, loopᴛ13)) {
            block();
            throw panic("i");
        } } catch (Exception ᒐe) when (loopᴛ13.Unwinds(ᒐe)) { throw; }
    });
    attempt("ignores break", [GoFunc("keptPanics.func14")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ14 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ9 in range<nint>(iterIgnores, loopᴛ14)) {
            block();
            break;
        } } catch (Exception ᒐe) when (loopᴛ14.Unwinds(ᒐe)) { throw; }
    });
    attempt("wrap", [GoFunc("keptPanics.func15")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ15 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ10 in range(iterWraps(iterDone), loopᴛ15)) {
            block();
            throw panic("w");
        } } catch (Exception ᒐe) when (loopᴛ15.Unwinds(ᒐe)) { throw; }
    });
    attempt("wrap break", [GoFunc("keptPanics.func16")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ16 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ11 in range(iterWraps(iterDone), loopᴛ16)) {
            block();
            break;
        } } catch (Exception ᒐe) when (loopᴛ16.Unwinds(ᒐe)) { throw; }
    });
    attempt("wrap2", [GoFunc("keptPanics.func17")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ17 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ12 in range(iterWraps(iterWraps(iterDone)), loopᴛ17)) {
            block();
            throw panic("w2");
        } } catch (Exception ᒐe) when (loopᴛ17.Unwinds(ᒐe)) { throw; }
    });
    attempt("nil map", [GoFunc("keptPanics.func18")] () => {
        map<nint, nint> m = default;
        // range over func on a coroutine: body can park
        var loopᴛ18 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ18)) {
            block();
            m[i] = 1;
        } } catch (Exception ᒐe) when (loopᴛ18.Unwinds(ᒐe)) { throw; }
    });
    attempt("nil pointer", [GoFunc("keptPanics.func19")] () => {
        ж<txn> tΔ1 = default;
        // range over func on a coroutine: body can park
        var loopᴛ19 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ13 in range<nint>(iterDone, loopᴛ19)) {
            block();
            tΔ1.log = default;
        } } catch (Exception ᒐe) when (loopᴛ19.Unwinds(ᒐe)) { throw; }
    });
    attempt("index", [GoFunc("keptPanics.func20")] () => {
        slice<nint> s = default;
        // range over func on a coroutine: body can park
        var loopᴛ20 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ20)) {
            block();
            s[i]++;
        } } catch (Exception ᒐe) when (loopᴛ20.Unwinds(ᒐe)) { throw; }
    });
    attempt("divide", [GoFunc("keptPanics.func21")] () => {
        nint z = 0;
        // range over func on a coroutine: body can park
        var loopᴛ21 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ21)) {
            block();
            z = 1 / (z + i * 0);
        } } catch (Exception ᒐe) when (loopᴛ21.Unwinds(ᒐe)) { throw; }
    });
    attempt("recovered in body", [GoFunc("keptPanics.func22")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ22 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ22)) {
            block();
            func([GoFunc("keptPanics.func22.1")] () => { GoFrame ᒐ = default; try {
                defer([GoFunc("keptPanics.func22.1.1")] () => {
                    recover();
                }, ref ᒐ);
                throw panic(i);
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
            if (i == 1) {
                break;
            }
        } } catch (Exception ᒐe) when (loopᴛ22.Unwinds(ᒐe)) { throw; }
    });
    attempt("recovered, then panic", [GoFunc("keptPanics.func23")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ23 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ23)) {
            block();
            func([GoFunc("keptPanics.func23.1")] () => { GoFrame ᒐ = default; try {
                defer([GoFunc("keptPanics.func23.1.1")] () => {
                    recover();
                }, ref ᒐ);
                throw panic("inner");
            } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
            if (i == 1) {
                throw panic("outer");
            }
        } } catch (Exception ᒐe) when (loopᴛ23.Unwinds(ᒐe)) { throw; }
    });
    attempt("defer in body", [GoFunc("keptPanics.func24")] () => {
        panicBesideDefer(true);
    });
    attempt("defer in body end", [GoFunc("keptPanics.func25")] () => {
        panicBesideDefer(false);
    });
    foreach (var p in range(4)) {
        attempt(fmt.Sprint("labels ", p), [GoFunc("keptPanics.func26")] () => {
            fmt.Print(leaveNested(p), " ");
        });
    }
    var t = Ꮡ(new txn());
    var tʗ1 = t;
    attempt("tx", [GoFunc("keptPanics.func27")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ24 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ14 in range<nint>(tʗ1.rows, loopᴛ24)) {
            block();
            throw panic(Ꮡ(new bodyErr(4)));
        } } catch (Exception ᒐe) when (loopᴛ24.Unwinds(ᒐe)) { throw; }
    });
    var tʗ2 = t;
    attempt("tx ok", [GoFunc("keptPanics.func28")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ25 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ15 in range<nint>(tʗ2.rows, loopᴛ25)) {
            block();
        } } catch (Exception ᒐe) when (loopᴛ25.Unwinds(ᒐe)) { throw; }
    });
    var tʗ3 = t;
    attempt("tx break", [GoFunc("keptPanics.func29")] () => {
        // range over func on a coroutine: body can park
        var loopᴛ26 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ16 in range<nint>(tʗ3.rows, loopᴛ26)) {
            block();
            break;
        } } catch (Exception ᒐe) when (loopᴛ26.Unwinds(ᒐe)) { throw; }
    });
    fmt.Println(t.log);
    var tʗ4 = t;
    func([GoFunc("keptPanics.func30")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("keptPanics.func30.1")] () => {
            ref var e = ref heap<ж<bodyErr>>(out var Ꮡe);
            var (err, _) = recover()._<error>(ᐧ);
            fmt.Println(errors.As(err, Ꮡe), e.n);
        }, ref ᒐ);
        // range over func on a coroutine: body can park
        var loopᴛ27 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ17 in range<nint>(tʗ4.rows, loopᴛ27)) {
            block();
            throw panic(Ꮡ(new bodyErr(5)));
        } } catch (Exception ᒐe) when (loopᴛ27.Unwinds(ᒐe)) { throw; }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    goǃ([GoFunc("keptPanics.func31")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        defer([GoFunc("keptPanics.func31.1")] () => {
            fmt.Println("goexit recover", recover());
        }, ref ᒐ);
        // range over func on a coroutine: body can park
        var loopᴛ28 = new golib.RangeFuncLoop();
        try { foreach (var i in range<nint>(iterDone, loopᴛ28)) {
            block();
            if (i == 1) {
                runtime.Goexit();
            }
        } } catch (Exception ᒐe) when (loopᴛ28.Unwinds(ᒐe)) { throw; }
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
    Ꮡwg.Add(1);
    goǃ([GoFunc("keptPanics.func32")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        // range over func on a coroutine: body can park
        var loopᴛ29 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ18 in range<nint>(iterSwallow, loopᴛ29)) {
            block();
            runtime.Goexit();
        } } catch (Exception ᒐe) when (loopᴛ29.Unwinds(ᒐe)) { throw; }
        fmt.Println("not reached");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
    func([GoFunc("keptPanics.func33")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("keptPanics.func33.1")] () => {
            fmt.Println("rethrown", recover());
        }, ref ᒐ);
        defer([GoFunc("keptPanics.func33.2")] () => {
            throw panic(fmt.Sprint("again ", recover()));
        }, ref ᒐ);
        // range over func on a coroutine: body can park
        var loopᴛ30 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ19 in range<nint>(iterDone, loopᴛ30)) {
            block();
            throw panic("first");
        } } catch (Exception ᒐe) when (loopᴛ30.Unwinds(ᒐe)) { throw; }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
