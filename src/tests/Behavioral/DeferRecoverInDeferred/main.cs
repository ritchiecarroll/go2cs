namespace go;

using errors = errors_package;
using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static void literal() { GoFrame ᒐ = default; try {
    defer([GoFunc("literal.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void own() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    defer(builtin.deferredRecover(calledByDefer), ref ᒐ);
    throw panic("own");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void replaced() { GoFrame ᒐ = default; try {
    defer([GoFunc("replaced.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
        throw panic("second");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void replacedThenRecovered() { GoFrame ᒐ = default; try {
    defer([GoFunc("replacedThenRecovered.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
        defer([GoFunc("replacedThenRecovered.func1.1")] () => {
            fmt.Println("  inner:", recover());
        }, ref ᒐ);
        throw panic("second");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void twice() { GoFrame ᒐ = default; try {
    defer([GoFunc("twice.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
        defer(builtin.deferredRecover(), ref ᒐ);
        fmt.Println("  still running");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("twice");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void recoveredBefore() { GoFrame ᒐ = default; try {
    defer([GoFunc("recoveredBefore.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
        fmt.Println("  before:", recover());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("recovered before");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void helper() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    defer(builtin.deferredRecover(calledByDefer), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void named() { GoFrame ᒐ = default; try {
    defer(helper, ref ᒐ, recovers: true);
    throw panic("named");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void calledByLiteral() { GoFrame ᒐ = default; try {
    defer([GoFunc("calledByLiteral.func1")] () => {
        helper();
    }, ref ᒐ);
    throw panic("called by a literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nested() { GoFrame ᒐ = default; try {
    defer([GoFunc("nested.func1")] () => {
        func([GoFunc("nested.func1.1")] () => { GoFrame ᒐ = default; try {
            defer(() => recover(calledByDefer: false), ref ᒐ);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    }, ref ᒐ);
    throw panic("nested");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void deeper() { GoFrame ᒐ = default; try {
    defer([GoFunc("deeper.func1")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("deeper.func1.1")] () => { GoFrame ᒐ = default; try {
            defer(builtin.deferredRecover(), ref ᒐ);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("deeper");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void value() { GoFrame ᒐ = default; try {
    [GoFunc("value.func1")] void f() { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecoverChecked(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("value");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void valueCalled() { GoFrame ᒐ = default; try {
    [GoFunc("valueCalled.func1")] void f() { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecoverChecked(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("valueCalled.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("value called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct closer {
    internal nint n;
}

internal static error Close(this ж<closer> Ꮡc) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var c = ref Ꮡc.DerefOrNull();

    defer(builtin.deferredRecover(calledByDefer), ref ᒐ);
    c.n++;
    return errors.New("closed");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static error /*err*/ CloseBoth(this ж<closer> Ꮡc, bool p) { error err = default; GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    defer(builtin.deferredRecover(calledByDefer), ref ᒐ);
    if (recover(calledByDefer) == nil && p) {
        throw panic("in close");
    }
    err = Ꮡc.Close();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return err; }

internal static void method() { GoFrame ᒐ = default; try {
    var c = Ꮡ(new closer());
    var cʗ1 = c;
    defer(() => cʗ1.Close(), ref ᒐ, recovers: true);
    throw panic("method");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void methodArgs() { GoFrame ᒐ = default; try {
    var c = Ꮡ(new closer());
    var cʗ1 = c;
    defer(cʗ1.CloseBoth, (bool)false, ref ᒐ, recovers: true);
    throw panic("method with recover");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial interface iface_c /*dyn*/ {
    error Close();
}

internal static partial void iface() { GoFrame ᒐ = default; try {
    iface_c c = new closerжiface_c(Ꮡ(new closer()));
    deferᶠ(c.Close, ref ᒐ, recovers: true);
    throw panic("interface");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void inLoop() { GoFrame ᒐ = default; try {
    defer([GoFunc("inLoop.func1")] () => { GoFrame ᒐ = default; try {
        foreach (var i in range(2)) {
            defer(builtin.deferredRecover(), ref ᒐ);
            fmt.Println("  loop", i);
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("loop");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint /*n*/ result() { nint n = default; GoFrame ᒐ = default; try {
    defer([GoFunc("result.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
        n = 7;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("result");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return n; }

internal static void none() { GoFrame ᒐ = default; try {
    defer([GoFunc("none.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void runtimeError() { GoFrame ᒐ = default; try {
    defer([GoFunc("runtimeError.func1")] () => { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecover(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    slice<nint> s = default;
    _ = s[len(s)];
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_type /*dyn*/ {
    internal @string name;
    internal Action f;
}

internal static partial void main() {
    foreach (var (_, vᴛ1) in range(new main_type[]{
        new("literal", literal), new("own", own), new("replaced", replaced), new("replacedThenRecovered", replacedThenRecovered),
        new("twice", twice), new("recoveredBefore", recoveredBefore), new("named", named), new("calledByLiteral", calledByLiteral),
        new("nested", nested), new("deeper", deeper), new("value", value), new("valueCalled", valueCalled), new("method", method),
        new("methodArgs", methodArgs), new("interface", iface), new("inLoop", inLoop), new("none", none),
        new("runtimeError", runtimeError), new("result", [GoFunc("main.func1")] () => {
        fmt.Println("  n:", result());
    })
    }.slice())) {
        ref var t = ref heap(new main_type(), out var Ꮡt);
        t = vᴛ1;

        var tʗ1 = t;
        func([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
            var tʗ2 = tʗ1;
            defer([GoFunc("main.func2.1")] () => {
                fmt.Println(tʗ2.name, "outer:", recover());
            }, ref ᒐ);
            tʗ1.f();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
    }
}

} // end main_package
