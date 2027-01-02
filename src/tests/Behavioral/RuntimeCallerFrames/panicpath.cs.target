namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static bool qnever;

partial struct qstore {
    internal Δsync.Mutex mu;
    internal map<@string, nint> data;
}

internal static void set(this ж<qstore> Ꮡs, @string k) { GoFrame ᒐ = default; bool ᒐd1 = false; try {
    ref var s = ref Ꮡs.DerefOrNull();

    s.mu.Lock();
    /* defer s.mu.Unlock() */ ᒐd1 = true;
    s.data[k]++;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { if (ᒐd1) Ꮡs.DerefOrNull().mu.Unlock(); ᒐ.Run(); } }

internal static void qcond(ж<qstore> s) { GoFrame ᒐ = default; try {
    if (qnever) {
        defer(() => fmt.Println("never"), ref ᒐ);
    }
    s.set("k");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void qrecurse(nint d, ж<qstore> s) { GoFrame ᒐ = default; try {
    defer([GoFunc("qrecurse.func1")] () => {
    }, ref ᒐ);
    if (d > 0) {
        qrecurse(d - 1, s);
        return;
    }
    qcond(s);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void qagain(Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("qagain.func1")] () => {
        var r = recover(); if (r != nil) {
            throw panic(fmt.Sprint(r, ", again"));
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void qgeneric<T>(T v, Action<T> f) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    defer([GoFunc("qgeneric[...].func1")] () => {
    }, ref ᒐ);
    f(v);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void qplain(Action f) { f(); }

internal static partial void qclosure(ж<qstore> s) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("qclosure.func1")] void inner() { GoFrame ᒐ = default; try {
        defer([GoFunc("qclosure.func1.1")] () => {
        }, ref ᒐ);
        qplain([GoFunc("qclosure.func1.2")] () => {
            qrecurse(1, s);
        });
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    inner();
}

internal static partial void qpassing(ж<qstore> s) { GoFrame ᒐ = default; try {
    defer([GoFunc("qpassing.func1")] () => {
        recover();
    }, ref ᒐ);
    defer(ᴛ1 => pshow("on its way out", ᴛ1), (any)(default), ref ᒐ);
    defer([GoFunc("qpassing.func2")] () => {
    }, ref ᒐ);
    qrecurse(1, s);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void panicPaths() {
    var s = Ꮡ(new qstore());
    var sʗ1 = s;
    pkind("past an unlock", [GoFunc("panicPaths.func1")] () => {
        sʗ1.set("k");
    });
    var sʗ2 = s;
    pkind("past a call not deferred", [GoFunc("panicPaths.func2")] () => {
        qcond(sʗ2);
    });
    var sʗ3 = s;
    pkind("past a recursion", [GoFunc("panicPaths.func3")] () => {
        qrecurse(2, sʗ3);
    });
    var sʗ4 = s;
    pkind("raised again on the way", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func4")] () => {
        var sʗ5 = sʗ4;
        qagain([GoFunc("panicPaths.func4.1")] () => {
            sʗ5.set("k");
        });
    });
    var sʗ6 = s;
    pkind("raised again twice", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func5")] () => {
        var sʗ7 = sʗ6;
        qagain([MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func5.1")] () => {
            var sʗ8 = sʗ7;
            qplain([MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func5.1.1")] () => {
                var sʗ9 = sʗ8;
                qagain([GoFunc("panicPaths.func5.1.1.1")] () => {
                    qcond(sʗ9);
                });
            });
        });
    });
    var sʗ10 = s;
    pkind("past a generic function", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func6")] () => {
        qgeneric<ж<qstore>>(sʗ10, qcond);
    });
    var sʗ11 = s;
    pkind("past a closure", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func7")] () => {
        qclosure(sʗ11);
    });
    var sʗ12 = s;
    pkind("past sync.Once", [GoFunc("panicPaths.func8")] () => {
        var sʗ13 = sʗ12;
        @new<Δsync.Once>().Do([GoFunc("panicPaths.func8.1")] () => {
            sʗ13.set("k");
        });
    });
    qpassing(s);
    ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
    Ꮡwg.Add(1);
    var sʗ14 = s;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("panicPaths.func9")] () => { GoFrame ᒐ = default; try {
        defer(Ꮡwg.Done, ref ᒐ);
        var sʗ15 = sʗ14;
        pkind("in a goroutine", [GoFunc("panicPaths.func9.1")] () => {
            qcond(sʗ15);
        });
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    Ꮡwg.Wait();
    s.Ꮡmu.Lock();
    fmt.Println("unlocked each time");
}

} // end main_package
