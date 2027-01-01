namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using time = time_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal delegate void hook();

internal static readonly ж<any> Ꮡinner = new StaticBox<any>(default(any));
internal static ref any inner => ref ((StaticBox<any>)Ꮡinner).ValueSlot;

internal static void rec() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void passed() { GoFrame ᒐ = default; try {
    var f = [GoFunc("passed.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("passed.func2")] (Action g) => {
        g();
    }, f, ref ᒐ);
    throw panic("passed");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void argsLiteral() { GoFrame ᒐ = default; try {
    [GoFunc("argsLiteral.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("argsLiteral.func2")] void g(nint n) {
        fʗ1();
    }
    var gʗ1 = g;
    defer(gʗ1, (nint)1, ref ᒐ, recovers: true);
    throw panic("args literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void argsLiteralTwo() { GoFrame ᒐ = default; try {
    [GoFunc("argsLiteralTwo.func1")] void f(@string s) { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("argsLiteralTwo.func2")] (@string a, @string b) => {
        fʗ1(a);
    }, (@string)"x", (@string)"y", ref ᒐ);
    throw panic("args two");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void passedDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("passedDeferred.func1")] void f(Action g) { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, (Action)(default), ref ᒐ, recovers: true);
    throw panic("passed deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void funcArgDeferred() { GoFrame ᒐ = default; try {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("funcArgDeferred.func1")] void f(Action g) { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        g();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, [GoFunc("funcArgDeferred.func2")] () => {
    }, ref ᒐ, recovers: true);
    throw panic("func arg deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedPassed() { GoFrame ᒐ = default; try {
    hook f = [GoFunc("definedPassed.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("definedPassed.func2")] (hook h) => {
        h();
    }, f, ref ᒐ);
    throw panic("defined passed");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedOfOther() { GoFrame ᒐ = default; try {
    [GoFunc("definedOfOther.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

    var fʗ1 = f;
    hook h = [MethodImpl(MethodImplOptions.NoInlining), GoFunc("definedOfOther.func2")] () => {
        fʗ1();
    };
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("defined of other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultOfOther() { GoFrame ᒐ = default; try {
    [GoFunc("resultOfOther.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("resultOfOther.func2")] nint h() {
        fʗ1();
        return 1;
    }
    deferᶠ(h, ref ᒐ, recovers: true);
    throw panic("result of other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultTail() { GoFrame ᒐ = default; try {
    [GoFunc("resultTail.func1")] nint f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return 1;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("resultTail.func2")] nint h() => fʗ1();
    deferᶠ(h, ref ᒐ, recovers: true);
    throw panic("result tail");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct T {
    internal nint n;
}

internal static void clean(this T t) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    rec();
}

internal static void cleanp(this ref T t) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    rec();
}

internal static nint cleanr(this T t) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    rec();
    return t.n;
}

internal static void direct(this T t) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = fmt.Sprint(t.n, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void directp(this ж<T> Ꮡt, nint n) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var t = ref Ꮡt.DerefOrNull();

    inner = fmt.Sprint(t.n, n, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static nint directr(this T t) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
    return 1;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void viaRec() { rec(); }

internal static nint viaRecInt() {
    rec();
    return 1;
}

internal static nint recInt() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
    return 2;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial void methodValue() { GoFrame ᒐ = default; try {
    var t = new T(1);
    
    var tʗ1 = t;
    var f = [GoWrapper("T.clean-fm")] () => tʗ1.clean();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method value");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueP() { GoFrame ᒐ = default; try {
    var t = Ꮡ(new T(1));
    
    var tʗ1 = t;
    var f = [GoWrapper("(*T).cleanp-fm")] () => tʗ1.cleanp();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method value pointer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueR() { GoFrame ᒐ = default; try {
    var t = new T(1);
    
    var tʗ1 = t;
    var f = [GoWrapper("T.cleanr-fm")] () => tʗ1.cleanr();
    deferᶠ(f, ref ᒐ, recovers: true);
    throw panic("method value result");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueDirect() { GoFrame ᒐ = default; try {
    var t = new T(3);
    
    var tʗ1 = t;
    var f = [GoWrapper("T.direct-fm")] () => tʗ1.direct();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method value direct");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueDirectP() { GoFrame ᒐ = default; try {
    var t = Ꮡ(new T(4));
    
    var tʗ1 = t;
    var f = [GoWrapper("(*T).directp-fm")] (nint p1) => tʗ1.directp(p1);
    var fʗ1 = f;
    defer(fʗ1, (nint)5, ref ᒐ, recovers: true);
    throw panic("method value direct pointer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueDirectR() { GoFrame ᒐ = default; try {
    var t = new T(4);
    
    var tʗ1 = t;
    var f = [GoWrapper("T.directr-fm")] () => tʗ1.directr();
    deferᶠ(f, ref ᒐ, recovers: true);
    throw panic("method value direct result");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedNamed() { GoFrame ᒐ = default; try {
    hook h = viaRec;
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("defined named");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedNamedDirect() { GoFrame ᒐ = default; try {
    hook h = rec;
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("defined named direct");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultNamed() { GoFrame ᒐ = default; try {
    var f = viaRecInt;
    deferᶠ(f, ref ᒐ, recovers: true);
    throw panic("result named");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultNamedDirect() { GoFrame ᒐ = default; try {
    var f = recInt;
    deferᶠ(f, ref ᒐ, recovers: true);
    throw panic("result named direct");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct A {
    internal B b;
}
partial struct B {
    internal nint n;
}

internal static void handle⁔(/*this*/ A a) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    a.b.handle();
}

internal static void handle⁔(/*this*/ B b) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void sameName() { GoFrame ᒐ = default; try {
    var a = new A();
    
    var aʗ1 = a;
    var f = [GoWrapper("A.handle-fm")] () => aʗ1.handle();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("same name");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void sameNameDirect() { GoFrame ᒐ = default; try {
    ref var a = ref heap<A>(new A(), out var Ꮡa);
    var aʗ1 = a;
    defer(ᴛ0 => ᴛ0.handle(), aʗ1, ref ᒐ, recovers: true);
    throw panic("same name direct");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void sameNameItself() { GoFrame ᒐ = default; try {
    var b = new B();
    
    var bʗ1 = b;
    var f = [GoWrapper("B.handle-fm")] () => bʗ1.handle();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("same name itself");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static Action made(Action fn) {
    return reflect.MakeFunc(reflect.TypeOf((fn).OrTypedNilFunc()), [MethodImpl(MethodImplOptions.NoInlining), GoFunc("made.func1")] (slice<reflect.Value> _) => {
        fn();
        return default;
    }).Interface()._ᶠ<Action>();
}

internal static partial void makeFuncOther() { GoFrame ᒐ = default; try {
    var f = made(rec);
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("make func other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void makeFuncOtherLit() { GoFrame ᒐ = default; try {
    var f = made([GoFunc("makeFuncOtherLit.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("make func other literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void makeFuncLiteral() { GoFrame ᒐ = default; try {
    var t = reflect.TypeOf([GoFunc("makeFuncLiteral.func1")] () => {
    });
    var f = reflect.MakeFunc(t, [GoFunc("makeFuncLiteral.func2")] (slice<reflect.Value> _) => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("make func literal");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<reflect.Value> body(slice<reflect.Value> _) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static partial void makeFuncNamed() { GoFrame ᒐ = default; try {
    var t = reflect.TypeOf([GoFunc("makeFuncNamed.func1")] () => {
    });
    var f = reflect.MakeFunc(t, body).Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("make func named");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void makeFuncArg() { GoFrame ᒐ = default; try {
    var t = reflect.TypeOf([GoFunc("makeFuncArg.func1")] (nint _) => {
    });
    var f = reflect.MakeFunc(t, [GoFunc("makeFuncArg.func2")] (slice<reflect.Value> a) => { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(a[0].Int(), builtin.recoverChecked());
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<Action<nint>>();
    var fʗ1 = f;
    defer(fʗ1, (nint)7, ref ᒐ, recovers: true);
    throw panic("make func arg");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void makeFuncCalled() { GoFrame ᒐ = default; try {
    var t = reflect.TypeOf([GoFunc("makeFuncCalled.func1")] () => {
    });
    var f = reflect.MakeFunc(t, [GoFunc("makeFuncCalled.func2")] (slice<reflect.Value> _) => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return default;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }).Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("makeFuncCalled.func3")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("make func called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reflectCall() { GoFrame ᒐ = default; try {
    var f = [GoFunc("reflectCall.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer((ᴛ0, ᴛ1) => ᴛ0.Call(ᴛ1), reflect.ValueOf((fʗ1).OrTypedNilFunc()), (slice<reflect.Value>)(default), ref ᒐ);
    throw panic("reflect call");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void reflectCallNamed() { GoFrame ᒐ = default; try {
    defer((ᴛ0, ᴛ1) => ᴛ0.Call(ᴛ1), reflect.ValueOf(rec), (slice<reflect.Value>)(default), ref ᒐ);
    throw panic("reflect call named");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void reflectInterface() { GoFrame ᒐ = default; try {
    var f = reflect.ValueOf([GoFunc("reflectInterface.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }).Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("reflect interface");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void reflectMethod() { GoFrame ᒐ = default; try {
    var f = reflect.ValueOf(new T(6)).MethodByName("Exported").Interface()._ᶠ<Action>();
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("reflect method");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void Exported(this T t) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = recover(calledByDefer);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void genericPassed<V>(V v) { GoFrame ᒐ = default; try {
    var f = [GoFunc("genericPassed[...].func1")] (V x) => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericPassed[...].func2")] (Action<V> g, V x) => {
        g(x);
    }, f, v.ΔCopy(), ref ᒐ);
    throw panic("generic passed");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void genericArgs<V>(V v) { GoFrame ᒐ = default; try {
    [GoFunc("genericArgs[...].func1")] void f(V x) { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, v.ΔCopy(), ref ᒐ, recovers: true);
    throw panic("generic args");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void goroutine() {
    var done = new channel<bool>(0);
    var doneʗ1 = done;
    goǃ([MethodImpl(MethodImplOptions.NoInlining), GoFunc("goroutine.func1")] () => { GoFrame ᒐ = default; try {
        var doneʗ2 = doneʗ1;
        defer([GoFunc("goroutine.func1.1")] () => {
            recover();
            doneʗ2.ᐸꟷ(true);
        }, ref ᒐ);
        var f = [GoFunc("goroutine.func1.2")] () => { GoFrame ᒐ = default; try {
            inner = builtin.recoverChecked();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("goroutine.func1.3")] (Action g) => {
            g();
        }, f, ref ᒐ);
        throw panic("goroutine");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    ᐸꟷ(done);
}

internal static partial void variadic() { GoFrame ᒐ = default; try {
    [GoFunc("variadic.func1")] void f(params ꓸꓸꓸnint nʗp) { GoFrame ᒐ = default; try {
        var n = nʗp.slice();
        inner = fmt.Sprint(n, builtin.recoverChecked());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0(ᴛ1, ᴛ2, ᴛ3), f, 1, 2, 3, ref ᒐ, recovers: true);
    throw panic("variadic");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void variadicOther() { GoFrame ᒐ = default; try {
    [GoFunc("variadicOther.func1")] void f(params ꓸꓸꓸnint nʗp) { GoFrame ᒐ = default; try {
        var n = nʗp.slice();
        inner = fmt.Sprint(n, builtin.recoverChecked());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("variadicOther.func2")] void g(params ꓸꓸꓸnint nʗp) {
        var n = nʗp;
        fʗ1(n.ꓸꓸꓸ);
    }
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3) => ᴛ0(ᴛ1, ᴛ2, ᴛ3), g, 1, 2, 3, ref ᒐ, recovers: true);
    throw panic("variadic other");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object ranˢ = (@string)"ran"u8;

internal static partial void nilDefined() { GoFrame ᒐ = default; try {
    hook h = default;
    defer([GoFunc("nilDefined.func1")] () => {
        inner = recover();
    }, ref ᒐ);
    defer((h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    inner = ranˢ;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void nilResult() { GoFrame ᒐ = default; try {
    Func<nint> h = default;
    defer([GoFunc("nilResult.func1")] () => {
        inner = recover();
    }, ref ᒐ);
    deferᶠ(h, ref ᒐ, recovers: true);
    inner = ranˢ;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct testCase {
    internal @string name;
    internal Action f;
}

internal static partial @string /*s*/ answer(Action f) { @string s = default; GoFrame ᒐ = default; try {
    inner = default;
    defer([GoFunc("answer.func1")] () => {
        s = fmt.Sprintf("inner %v, outer %v"u8, inner, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static void main() {
    var cases = new testCase[]{
        new("passed", passed), new("argsLiteral", argsLiteral), new("argsLiteralTwo", argsLiteralTwo),
        new("passedDeferred", passedDeferred), new("funcArgDeferred", funcArgDeferred),
        new("definedPassed", definedPassed), new("definedOfOther", definedOfOther),
        new("resultOfOther", resultOfOther), new("resultTail", resultTail),
        new("methodValue", methodValue), new("methodValueP", methodValueP), new("methodValueR", methodValueR),
        new("methodValueDirect", methodValueDirect), new("methodValueDirectP", methodValueDirectP),
        new("methodValueDirectR", methodValueDirectR),
        new("definedNamed", definedNamed), new("definedNamedDirect", definedNamedDirect),
        new("resultNamed", resultNamed), new("resultNamedDirect", resultNamedDirect),
        new("sameName", sameName), new("sameNameDirect", sameNameDirect), new("sameNameItself", sameNameItself),
        new("makeFuncOther", makeFuncOther), new("makeFuncOtherLit", makeFuncOtherLit),
        new("makeFuncLiteral", makeFuncLiteral), new("makeFuncNamed", makeFuncNamed),
        new("makeFuncArg", makeFuncArg), new("makeFuncCalled", makeFuncCalled),
        new("reflectCall", reflectCall), new("reflectCallNamed", reflectCallNamed),
        new("reflectInterface", reflectInterface), new("reflectMethod", reflectMethod),
        new("genericPassed int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
            genericPassed<nint>(1);
        }), new("genericPassed string", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        genericPassed((@string)"s");
    }),
        new("genericArgs int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
            genericArgs<nint>(1);
        }), new("genericArgs string", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
        genericArgs((@string)"s");
    }),
        new("goroutine", goroutine), new("variadic", variadic), new("variadicOther", variadicOther),
        new("nilDefined", nilDefined), new("nilResult", nilResult)
    }.slice();
    const nint rounds = 4;
    const nint each = 40;
    cases = appendꓸꓸꓸ(cases, namedCases);
    var answers = new slice<map<@string, nint>>(len(cases));
    foreach (var i in range(len(answers))) {
        answers[i] = new map<@string, nint>{};
    }
    foreach (var _ᴛ1 in range(rounds)) {
        foreach (var (i, c) in range(cases)) {
            foreach (var _ᴛ2 in range(each)) {
                var evalᴛ1 = answer(c.f);
                answers[i][evalᴛ1]++;
            }
        }
        time.Sleep(200 * time.Millisecond);
    }
    foreach (var (i, c) in range(cases)) {
        fmt.Println(c.name + ":", answers[i]);
    }
}

} // end main_package
