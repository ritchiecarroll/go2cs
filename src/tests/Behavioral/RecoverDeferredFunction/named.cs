namespace go;

using errors = errors_package;
using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

internal static void recErr(ж<any> Ꮡp) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var p = ref Ꮡp.DerefOrNull();

    p = recover(calledByDefer);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void run(Action f, @string name) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = fmt.Sprint(name, recover(calledByDefer));
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void runs(Action f, params ꓸꓸꓸstring namesʗp) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    var names = namesʗp.slice();

    inner = fmt.Sprint(names, recover(calledByDefer));
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void runAny(Action f, any v) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = fmt.Sprint(v, recover(calledByDefer));
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void nothing() { }

internal static void staticConst() { GoFrame ᒐ = default; try {
    defer(ᴛ1 => run(ᴛ1, "const "), nothing, ref ᒐ, recovers: true);
    throw panic("static const");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void staticVariadic() { GoFrame ᒐ = default; try {
    defer(ᴛ1 => runs(ᴛ1, "a", "b"), nothing, ref ᒐ, recovers: true);
    throw panic("static variadic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void staticAny() { GoFrame ᒐ = default; try {
    nint n = 3;
    defer((ᴛ1, ᴛ2) => runAny(ᴛ1, ᴛ2), nothing, n, ref ᒐ, recovers: true);
    throw panic("static any");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void staticLit() { GoFrame ᒐ = default; try {
    defer(ᴛ1 => run(ᴛ1, "lit "), [GoFunc("staticLit.func1")] () => {
        rec();
    }, ref ᒐ, recovers: true);
    throw panic("static literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void staticHelper() { GoFrame ᒐ = default; try {
    var f = [GoFunc("staticHelper.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer(ᴛ1 => calls(ᴛ1, "x"), f, ref ᒐ, recovers: true);
    throw panic("static helper");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void calls(Action f, @string name) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    f();
}

internal static partial void literalAfterHelper() { GoFrame ᒐ = default; try {
    [GoFunc("literalAfterHelper.func1")] void f() { GoFrame ᒐ = default; try {
        rec();
        var a = inner;
        var b = builtin.recoverChecked();
        inner = fmt.Sprint(a, " ", b);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("literal after helper");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void literalAfterHelperDefined() { GoFrame ᒐ = default; try {
    hook h = [GoFunc("literalAfterHelperDefined.func1")] () => { GoFrame ᒐ = default; try {
        rec();
        var a = inner;
        var b = builtin.recoverChecked();
        inner = fmt.Sprint(a, " ", b);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("literal after helper defined");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static Action lit;
internal static void initᴛlit() { lit = [GoFunc("init.func1")] () => { GoFrame ᒐ = default; try {
    inner = builtin.recoverChecked();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }; }

partial struct U {
    internal nint n;
}

internal static partial void viaLit(this U t) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    lit();
}

internal static partial void viaLitP(this ref U t) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    lit();
}

public static partial void ExportedLit(this U t) { lit(); }

internal static partial void withArg(this U t, nint n) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    lit();
}

internal static partial void methodLit() { GoFrame ᒐ = default; try {
    var t = new U(1);
    
    var tʗ1 = t;
    var f = [GoWrapper("U.viaLit-fm")] () => tʗ1.viaLit();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodLitP() { GoFrame ᒐ = default; try {
    var t = Ꮡ(new U(1));
    
    var tʗ1 = t;
    var f = [GoWrapper("(*U).viaLitP-fm")] () => tʗ1.viaLitP();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method literal pointer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void methodLitDirect() { GoFrame ᒐ = default; try {
    ref var t = ref heap<U>(new U(1), out var Ꮡt);
    var tʗ1 = t;
    defer(ᴛ0 => ᴛ0.viaLit(), tʗ1, ref ᒐ, recovers: true);
    throw panic("method literal direct");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodLitArg() { GoFrame ᒐ = default; try {
    var t = new U(1);
    
    var tʗ1 = t;
    var f = [GoWrapper("U.withArg-fm")] (nint p1) => tʗ1.withArg(p1);
    var fʗ1 = f;
    defer(fʗ1, (nint)1, ref ᒐ, recovers: true);
    throw panic("method literal arg");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExprLit() { GoFrame ᒐ = default; try {
    var f = ((Action<U>)(main_package.viaLit));
    var fʗ1 = f;
    defer(fʗ1, new U(2), ref ᒐ, recovers: true);
    throw panic("method expression literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void reflectMethodLit() { GoFrame ᒐ = default; try {
    var f = reflect.ValueOf(new U(6)).MethodByName("ExportedLit").Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("reflect method literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void clean(this hook h) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
    h();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void other(this hook h) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    rec();
    h();
}

internal static void cleanArg(this hook h, @string s) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = fmt.Sprint(s, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void hookClean() { GoFrame ᒐ = default; try {
    var h = new hook(nothing);
    var hʗ1 = h;
    defer(ᴛ0 => ᴛ0.clean(), hʗ1, ref ᒐ, recovers: true);
    throw panic("hook clean");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void hookOther() { GoFrame ᒐ = default; try {
    var h = new hook(nothing);
    var hʗ1 = h;
    defer(ᴛ0 => ᴛ0.other(), hʗ1, ref ᒐ, recovers: true);
    throw panic("hook other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void hookArg() { GoFrame ᒐ = default; try {
    var h = new hook(nothing);
    var hʗ1 = h;
    defer((ᴛ0, ᴛ1) => ᴛ0.cleanArg(ᴛ1), hʗ1, (@string)"a ", ref ᒐ, recovers: true);
    throw panic("hook arg");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void hookValue() { GoFrame ᒐ = default; try {
    var h = new hook(nothing);
    
    var hʗ1 = h;
    var f = [GoWrapper("hook.clean-fm")] () => hʗ1.clean();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("hook value");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void hookConv() { GoFrame ᒐ = default; try {
    defer(ᴛ0 => ᴛ0.clean(), new hook(nothing), ref ᒐ, recovers: true);
    throw panic("hook conv");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void hookSlot() { GoFrame ᒐ = default; try {
    var h = new hook(rec);
    var hʗ1 = h;
    defer(ᴛ0 => ᴛ0.clean(), hʗ1, ref ᒐ, recovers: true);
    throw panic("hook slot");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial interface handler {
    void handle();
}
partial struct C {
    internal D b;
}
partial struct D {
    internal nint n;
}

internal static void handle⁔(/*this*/ C a) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    a.b.handle();
}

internal static void handle⁔(/*this*/ D b) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ifaceSame() { GoFrame ᒐ = default; try {
    handler h = new C();
    defer(h.handle, ref ᒐ, recovers: true);
    throw panic("interface same name");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ifaceItself() { GoFrame ᒐ = default; try {
    handler h = new D();
    defer(h.handle, ref ᒐ, recovers: true);
    throw panic("interface itself");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ifaceValueSame() { GoFrame ᒐ = default; try {
    handler h = new C();
    
    var hʗ1 = h;
    var f = hʗ1.handle;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("interface value same name");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ifaceValueItself() { GoFrame ᒐ = default; try {
    handler h = new Dжhandler(Ꮡ(new D()));
    
    var hʗ1 = h;
    var f = hʗ1.handle;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("interface value itself");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExprSame() { GoFrame ᒐ = default; try {
    var f = ((Action<C>)(main_package.handle⁔));
    var fʗ1 = f;
    defer(fʗ1, new C(), ref ᒐ, recovers: true);
    throw panic("method expression same name");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExprItself() { GoFrame ᒐ = default; try {
    var f = ((Action<ж<D>>)([GoWrapper("(*D).handle")] (p0) => main_package.handle⁔(builtin.panicwrapRecv(p0, "value method main.D.handle called using nil *D pointer").Value)));
    var fʗ1 = f;
    defer(fʗ1, Ꮡ(new D()), ref ᒐ, recovers: true);
    throw panic("method expression itself");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void handle() {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    new D().handle();
}

internal static partial void funcSame() { GoFrame ᒐ = default; try {
    var f = handle;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("func same name");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct funcFieldArg_s /*dyn*/ {
    internal Action<Action, @string> f;
}

internal static partial void funcFieldArg() { GoFrame ᒐ = default; try {
    ref var s = ref heap<funcFieldArg_s>(new funcFieldArg_s(run), out var Ꮡs);
    var sʗ1 = s;
    defer(sʗ1.f, nothing, (@string)"field ", ref ᒐ, recovers: true);
    throw panic("func field arg");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void funcValueArg() { GoFrame ᒐ = default; try {
    var f = run;
    var fʗ1 = f;
    defer(fʗ1, nothing, (@string)"value ", ref ᒐ, recovers: true);
    throw panic("func value arg");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void funcValueVariadic() { GoFrame ᒐ = default; try {
    Actionꓸꓸꓸ<Action, @string> f = runs;
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0(ᴛ1, ᴛ2, ᴛ3), f, nothing, (@string)"v", (@string)"w", ref ᒐ, recovers: true);
    throw panic("func value variadic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void funcValueSpread() { GoFrame ᒐ = default; try {
    Actionꓸꓸꓸ<Action, @string> f = runs;
    var xs = slice<@string>(["s", "t"]);
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2.ꓸꓸꓸ), f, nothing, xs, ref ᒐ, recovers: true);
    throw panic("func value spread");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static (Action, @string) multi() { return (nothing, "multi "); }

internal static partial void funcMulti() { GoFrame ᒐ = default; try {
    var f = run;
    var fʗ1 = f;
    defer(ᴛ1 => fʗ1(ᴛ1.Item1, ᴛ1.Item2), multi(), ref ᒐ, recovers: true);
    throw panic("func multi");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void funcMultiStatic() { GoFrame ᒐ = default; try {
    defer(ᴛ1 => run(ᴛ1.Item1, ᴛ1.Item2), multi(), ref ᒐ, recovers: true);
    throw panic("func multi static");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void literalVariadicFunc() { GoFrame ᒐ = default; try {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("literalVariadicFunc.func1")] void f(Action g, params ꓸꓸꓸnint nʗp) { GoFrame ᒐ = default; try {
        var n = nʗp.slice();
        inner = fmt.Sprint(n, builtin.recoverChecked());
        g();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0(ᴛ1, ᴛ2, ᴛ3), f, nothing, 1, 2, ref ᒐ, recovers: true);
    throw panic("literal variadic func");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void recPtr() { GoFrame ᒐ = default; try {
    var f = recErr;
    var fʗ1 = f;
    defer(fʗ1, Ꮡinner, ref ᒐ, recovers: true);
    throw panic("rec pointer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal delegate error cancel();

internal static partial void cancelled() { GoFrame ᒐ = default; try {
    cancel c = [GoFunc("cancelled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return errors.New("x");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } };
    deferᶠ((c is {} fnᴛ1 ? new Func<error>(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("cancel");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void cancelledOther() { GoFrame ᒐ = default; try {
    cancel c = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("cancelledOther.func1")] () => {
        lit();
        return errors.New("x");
    };
    deferᶠ((c is {} fnᴛ1 ? new Func<error>(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("cancel other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void param(hook h, Func<nint> r) { GoFrame ᒐ = default; try {
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    deferᶠ(r, ref ᒐ, recovers: true);
    throw panic("param");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object wrongˢ = (@string)"wrong"u8;

internal static partial void assigned() { GoFrame ᒐ = default; try {
    var h = new hook(rec);
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    h = [GoFunc("assigned.func1")] () => {
        inner = wrongˢ;
    };
    throw panic("assigned");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void assignedCaptured() { GoFrame ᒐ = default; try {
    ref var h = ref heap<Func<nint>>([GoFunc("assignedCaptured.func1")] nint () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return 1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }, out var Ꮡh);
    deferᶠ(Ꮡh.ValueSlot, ref ᒐ, recovers: true);
    defer([GoFunc("assignedCaptured.func2")] () => {
        Ꮡh.ValueSlot = default;
    }, ref ᒐ);
    throw panic("assigned captured");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void loop() { GoFrame ᒐ = default; try {
    foreach (var i in range(3)) {
        var h = new hook([GoFunc("loop.func1")] () => { GoFrame ᒐ = default; try {
            inner = fmt.Sprint(inner, i, builtin.recoverChecked());
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    }
    throw panic("loop");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void madeDefined() { GoFrame ᒐ = default; try {
    var h = reflect.MakeFunc(reflect.TypeOf((default(hook)!).OrTypedNilFunc()), [GoFunc("madeDefined.func1")] (slice<reflect.Value> _) => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<hook>();
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("made defined");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void madeVariadic() { GoFrame ᒐ = default; try {
    var f = reflect.MakeFunc(reflect.TypeOf(((Actionꓸꓸꓸ<nint>)([GoFunc("madeVariadic.func1")] (params ꓸꓸꓸnint _ʗp) => {
    }))), [GoFunc("madeVariadic.func2")] (slice<reflect.Value> a) => { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(a[0].Len(), builtin.recoverChecked());
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<Actionꓸꓸꓸ<nint>>();
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), f, 1, 2, ref ᒐ, recovers: true);
    throw panic("made variadic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void madeResult() { GoFrame ᒐ = default; try {
    var f = reflect.MakeFunc(reflect.TypeOf([GoFunc("madeResult.func1")] nint () => 0), [GoFunc("madeResult.func2")] (slice<reflect.Value> _) => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return slice<reflect.Value>([reflect.ValueOf((nint)3)]);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<Func<nint>>();
    deferᶠ(f, ref ᒐ, recovers: true);
    throw panic("made result");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void madeOther() { GoFrame ᒐ = default; try {
    var f = reflect.MakeFunc(reflect.TypeOf([GoFunc("madeOther.func1")] () => {
    }), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("madeOther.func2")] (slice<reflect.Value> _) => {
        lit();
        return default;
    }).Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("made other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void madeOfMade() { GoFrame ᒐ = default; try {
    var t = reflect.TypeOf([GoFunc("madeOfMade.func1")] () => {
    });
    var g = reflect.MakeFunc(t, [GoFunc("madeOfMade.func2")] (slice<reflect.Value> _) => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<Action>();
    var gʗ1 = g;
    var f = reflect.MakeFunc(t, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("madeOfMade.func3")] (slice<reflect.Value> _) => {
        gʗ1();
        return default;
    }).Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("made of made");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void repanic() { GoFrame ᒐ = default; try {
    defer([GoFunc("repanic.func1")] () => {
        inner = fmt.Sprint(inner, " / ", recover());
        throw panic("last");
    }, ref ᒐ);
    hook h = [GoFunc("repanic.func2")] () => { GoFrame ᒐ = default; try {
        var r = builtin.recoverChecked();
        throw panic(fmt.Sprint("again ", r));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("repanic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object noneˢ = (@string)"none"u8;

internal static partial void nested() { GoFrame ᒐ = default; try {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested.func1")] void f() { GoFrame ᒐ = default; try {
        inner = noneˢ;
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested.func1.1")] (Action g) => {
            g();
        }, [GoFunc("nested.func1.2")] () => { GoFrame ᒐ = default; try {
            inner = fmt.Sprint("inner ", builtin.recoverChecked());
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
        inner = builtin.recoverChecked();
        throw panic("second");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("nested");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goexitLike() { GoFrame ᒐ = default; try {
    [GoFunc("goexitLike.func1")] nint g(nint n) { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(n, builtin.recoverChecked());
        return n;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    var gʗ1 = g;
    defer(gʗ1, (nint)9, ref ᒐ, recovers: true);
    throw panic("result with argument");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

[GoLazy] partial class lazyᴛnamedCases { internal static slice<testCase> namedCases = new testCase[]{
    new("staticConst", staticConst), new("staticVariadic", staticVariadic), new("staticAny", staticAny),
    new("staticLit", staticLit), new("staticHelper", staticHelper),
    new("literalAfterHelper", literalAfterHelper), new("literalAfterHelperDefined", literalAfterHelperDefined),
    new("methodLit", methodLit), new("methodLitP", methodLitP), new("methodLitDirect", methodLitDirect),
    new("methodLitArg", methodLitArg), new("methodExprLit", methodExprLit),
    new("reflectMethodLit", reflectMethodLit),
    new("hookClean", hookClean), new("hookOther", hookOther), new("hookArg", hookArg), new("hookValue", hookValue),
    new("hookConv", hookConv), new("hookSlot", hookSlot),
    new("ifaceSame", ifaceSame), new("ifaceItself", ifaceItself),
    new("ifaceValueSame", ifaceValueSame), new("ifaceValueItself", ifaceValueItself),
    new("methodExprSame", methodExprSame), new("methodExprItself", methodExprItself), new("funcSame", funcSame),
    new("funcFieldArg", funcFieldArg), new("funcValueArg", funcValueArg), new("funcValueVariadic", funcValueVariadic),
    new("funcValueSpread", funcValueSpread), new("funcMulti", funcMulti), new("funcMultiStatic", funcMultiStatic),
    new("literalVariadicFunc", literalVariadicFunc), new("recPtr", recPtr),
    new("cancelled", cancelled), new("cancelledOther", cancelledOther),
    new("param", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2")] () => {
        param([GoFunc("init.func2.1")] () => { GoFrame ᒐ = default; try {
            inner = builtin.recoverChecked();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.func2.2")] () => {
            lit();
            return 1;
        });
    }),
    new("assigned", assigned), new("assignedCaptured", assignedCaptured), new("loop", loop),
    new("madeDefined", madeDefined), new("madeVariadic", madeVariadic), new("madeResult", madeResult),
    new("madeOther", madeOther), new("madeOfMade", madeOfMade),
    new("repanic", repanic), new("nested", nested), new("goexitLike", goexitLike)
}.slice(); }

} // end main_package
