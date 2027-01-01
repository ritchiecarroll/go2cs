namespace go;

using fmt = fmt_package;
using time = time_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal delegate void hook();

partial struct holder {
    internal Action f;
    internal hook h;
}

partial struct box<T> {
    internal T v;
}

internal static any inner;

internal static Action stored;

internal static partial void called() { GoFrame ᒐ = default; try {
    [GoFunc("called.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("called.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferred() { GoFrame ᒐ = default; try {
    [GoFunc("deferred.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void twoLevels() { GoFrame ᒐ = default; try {
    [GoFunc("twoLevels.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("twoLevels.func2")] void g() {
        fʗ1();
    }
    var gʗ1 = g;
    defer(gʗ1, ref ᒐ, recovers: true);
    throw panic("two levels");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void fieldCalled() { GoFrame ᒐ = default; try {
    ref var s = ref heap<holder>(new holder(f: [GoFunc("fieldCalled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), out var Ꮡs);
    var sʗ1 = s;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("fieldCalled.func2")] () => {
        sʗ1.f();
    }, ref ᒐ);
    throw panic("field called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void fieldDeferred() { GoFrame ᒐ = default; try {
    ref var s = ref heap<holder>(new holder(f: [GoFunc("fieldDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), out var Ꮡs);
    var sʗ1 = s;
    defer(sʗ1.f, ref ᒐ, recovers: true);
    throw panic("field deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedCalled() { GoFrame ᒐ = default; try {
    hook f = [GoFunc("definedCalled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("definedCalled.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("defined type called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedDeferred() { GoFrame ᒐ = default; try {
    hook f = [GoFunc("definedDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer((f is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("defined type deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void definedFieldDeferred() { GoFrame ᒐ = default; try {
    ref var s = ref heap<holder>(new holder(h: [GoFunc("definedFieldDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }), out var Ꮡs);
    var sʗ1 = s;
    defer((sʗ1.h is {} fnᴛ1 ? new Action(fnᴛ1) : null), ref ᒐ, recovers: true);
    throw panic("defined type field deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void convertedDeferred() { GoFrame ᒐ = default; try {
    var f = [GoFunc("convertedDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer((((fʗ1 is {} fnᴛ1 ? new hook(fnᴛ1) : null)) is {} fnᴛ2 ? new Action(fnᴛ2) : null), ref ᒐ, recovers: true);
    throw panic("converted deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultCalled() { GoFrame ᒐ = default; try {
    [GoFunc("resultCalled.func1")] any f() { GoFrame ᒐ = default; try {
        return builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("resultCalled.func2")] () => {
        inner = fʗ1();
    }, ref ᒐ);
    throw panic("result called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("resultDeferred.func1")] any f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        return inner;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    defer(ᴛ0 => ᴛ0(), f, ref ᒐ);
    throw panic("result deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void resultReturned() { GoFrame ᒐ = default; try {
    [GoFunc("resultReturned.func1")] any f() { GoFrame ᒐ = default; try {
        return builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }
    defer(ᴛ0 => ᴛ0(), f, ref ᒐ);
    throw panic("result returned");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void argumentsCalled() { GoFrame ᒐ = default; try {
    [GoFunc("argumentsCalled.func1")] void f(nint n, @string s) { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(n, s, builtin.recoverChecked());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("argumentsCalled.func2")] () => {
        fʗ1(1, "x");
    }, ref ᒐ);
    throw panic("arguments called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void argumentsDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("argumentsDeferred.func1")] void f(nint n, @string s) { GoFrame ᒐ = default; try {
        inner = fmt.Sprint(n, s, builtin.recoverChecked());
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, (nint)1, (@string)"x", ref ᒐ);
    throw panic("arguments deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void genericCalled<T>(T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    [GoFunc("genericCalled[...].func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        _ = v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("genericCalled[...].func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic(fmt.Sprintf("generic called %v"u8, (v.ΔCopy()).OrTypedNilOf()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void genericDeferred<T>(T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    [GoFunc("genericDeferred[...].func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        _ = v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic(fmt.Sprintf("generic deferred %v"u8, (v.ΔCopy()).OrTypedNilOf()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void called⁔<T>(/*this*/ box<T> b) { GoFrame ᒐ = default; try {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's
    b = b.ΔClone();

    var bʗ1 = b;
    [GoFunc("box[...].called.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
        _ = bʗ1.v;
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("box[...].called.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("generic method called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void pass(Action f) { f(); }

internal static void throughNamed() { GoFrame ᒐ = default; try {
    var f = [GoFunc("throughNamed.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("throughNamed.func2")] () => {
        pass(fʗ1);
    }, ref ᒐ);
    throw panic("through a named function");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void storedCalled() { GoFrame ᒐ = default; try {
    stored = [GoFunc("storedCalled.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("storedCalled.func2")] () => {
        stored();
    }, ref ᒐ);
    throw panic("stored called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void storedDeferred() { GoFrame ᒐ = default; try {
    stored = [GoFunc("storedDeferred.func1")] () => { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } };
    defer(stored, ref ᒐ, recovers: true);
    throw panic("stored deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferRecoverCalled() { GoFrame ᒐ = default; try {
    [GoFunc("deferRecoverCalled.func1")] void f() { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecoverChecked(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("deferRecoverCalled.func2")] () => {
        fʗ1();
    }, ref ᒐ);
    throw panic("defer recover called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferRecoverDeferred() { GoFrame ᒐ = default; try {
    [GoFunc("deferRecoverDeferred.func1")] void f() { GoFrame ᒐ = default; try {
        defer(builtin.deferredRecoverChecked(), ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("defer recover deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void nested() { GoFrame ᒐ = default; try {
    [GoFunc("nested.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("nested.func2")] () => { GoFrame ᒐ = default; try {
        [GoFunc("nested.func2.1")] void g() { GoFrame ᒐ = default; try {
            builtin.recoverChecked();
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
        var gʗ1 = g;
        defer(gʗ1, ref ᒐ, recovers: true);
        throw panic("nested");
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }, ref ᒐ);
    throw panic("outer of nested");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void second() { GoFrame ᒐ = default; try {
    [GoFunc("second.func1")] void f() { GoFrame ᒐ = default; try {
        inner = builtin.recoverChecked();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    defer([GoFunc("second.func2")] () => {
        throw panic("second");
    }, ref ᒐ);
    throw panic("first");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct target {
    internal nint n;
}

internal static void rec(this ж<target> Ꮡt) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var t = ref Ꮡt.DerefOrNull();

    inner = fmt.Sprint(t.n, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void val(this target t, @string tag, params ꓸꓸꓸnint moreʗp) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    var more = moreʗp.slice();

    inner = fmt.Sprint(t.n, tag, more, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void rec⁔<T>(/*this*/ ж<box<T>> Ꮡb) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var b = ref Ꮡb.DerefOrNull();

    inner = fmt.Sprint((b.v.ΔCopy()).OrTypedNilOf(), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void free(@string tag) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    inner = fmt.Sprint(tag, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void gfree<T>(T v) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    v = v.ΔCopy();

    inner = fmt.Sprint((v).OrTypedNilOf(), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial interface recer {
    void rec();
}

partial struct embeds {
    /*embed*/ internal target target;
}

partial struct taker {
    internal Action<ж<target>> f;
}

internal static Action<ж<target>> packageExpression = ((Action<ж<target>>)(main_package.rec));

internal static partial void methodExpression() { GoFrame ᒐ = default; try {
    var f = ((Action<ж<target>>)(main_package.rec));
    var fʗ1 = f;
    defer(fʗ1, Ꮡ(new target(1)), ref ᒐ, recovers: true);
    throw panic("method expression");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionOfValue() { GoFrame ᒐ = default; try {
    Actionꓸꓸꓸ<target, @string, nint> f = ((Actionꓸꓸꓸ<target, @string, nint>)(main_package.val));
    defer((ᴛ0, ᴛ1, ᴛ2, ᴛ3, ᴛ4) => ᴛ0(ᴛ1, ᴛ2, ᴛ3, ᴛ4), f, new target(2), (@string)"v", 3, 4, ref ᒐ, recovers: true);
    throw panic("method expression of a value");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionByPointer() { GoFrame ᒐ = default; try {
    Actionꓸꓸꓸ<ж<target>, @string, nint> f = ((Actionꓸꓸꓸ<ж<target>, @string, nint>)([GoWrapper("(*target).val")] (p0, p1, p2) => main_package.val(builtin.panicwrapRecv(p0, "value method main.target.val called using nil *target pointer").Value, p1, p2)));
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), f, Ꮡ(new target(3)), (@string)"p", ref ᒐ, recovers: true);
    throw panic("method expression by pointer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionField() { GoFrame ᒐ = default; try {
    ref var t = ref heap<taker>(new taker(((Action<ж<target>>)(main_package.rec))), out var Ꮡt);
    var tʗ1 = t;
    defer(tʗ1.f, Ꮡ(new target(4)), ref ᒐ, recovers: true);
    throw panic("method expression in a field");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionPackage() { GoFrame ᒐ = default; try {
    defer(packageExpression, Ꮡ(new target(5)), ref ᒐ, recovers: true);
    throw panic("method expression in a package variable");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void takes(Action<ж<target>> f) { GoFrame ᒐ = default; try {
    defer(f, Ꮡ(new target(6)), ref ᒐ, recovers: true);
    throw panic("method expression as a parameter");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionPromoted() { GoFrame ᒐ = default; try {
    var f = ((Action<ж<embeds>>)(mainᴛembedsᴛpkg.rec));
    var fʗ1 = f;
    defer(fʗ1, Ꮡ(new embeds(new target(7))), ref ᒐ, recovers: true);
    throw panic("promoted method expression");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionInterface() { GoFrame ᒐ = default; try {
    var f = ((Action<recer>)([GoWrapper("recer.rec")] (p0) => builtin.wrapperRecv(p0).rec()));
    var fʗ1 = f;
    defer(fʗ1, new targetжrecer(Ꮡ(new target(8))), ref ᒐ, recovers: true);
    throw panic("method expression of an interface");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionInterfaceDirect() { GoFrame ᒐ = default; try {
    recer r = new targetжrecer(Ꮡ(new target(13)));
    defer(((Action<recer>)([GoWrapper("recer.rec")] (p0) => builtin.wrapperRecv(p0).rec())), r, ref ᒐ, recovers: true);
    throw panic("method expression of an interface, deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct holdsInterface {
    /*embed*/ internal recer recer;
}

internal static partial void interfaceMethod() { GoFrame ᒐ = default; try {
    recer r = new targetжrecer(Ꮡ(new target(14)));
    defer(r.rec, ref ᒐ, recovers: true);
    throw panic("method of an interface");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void interfaceMethodValue() { GoFrame ᒐ = default; try {
    recer r = new targetжrecer(Ꮡ(new target(15)));
    
    var rʗ1 = r;
    var f = rʗ1.rec;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method value of an interface");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void embeddedInterfaceMethod() { GoFrame ᒐ = default; try {
    ref var h = ref heap<holdsInterface>(new holdsInterface(new targetжrecer(Ꮡ(new target(16)))), out var Ꮡh);
    defer(h.recer.rec, ref ᒐ, recovers: true);
    throw panic("method of an embedded interface");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void typeParameterMethod<R>(R r)
    where R : recer { GoFrame ᒐ = default; try
{
    r = r.ΔCopy();

    defer(r.ΔCopy().rec, ref ᒐ, recovers: true);
    throw panic("method of a type parameter");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void typeParameterMethodValue<R>(R r)
    where R : recer { GoFrame ᒐ = default; try
{
    r = r.ΔCopy();

    var f = r.ΔCopy().rec;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("method value of a type parameter");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionGeneric() { GoFrame ᒐ = default; try {
    var f = ((Action<ж<box<@string>>>)(main_package.rec⁔));
    var fʗ1 = f;
    defer(fʗ1, Ꮡ(new box<@string>("g")), ref ᒐ, recovers: true);
    throw panic("method expression of a generic type");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodExpressionCalled() { GoFrame ᒐ = default; try {
    var f = ((Action<ж<target>>)(main_package.rec));
    var fʗ1 = f;
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodExpressionCalled.func1")] () => {
        fʗ1(Ꮡ(new target(9)));
    }, ref ᒐ);
    throw panic("method expression called");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void sliceElement() { GoFrame ᒐ = default; try {
    var fs = slice<Action<@string>>([default, free]);
    var fsʗ1 = fs;
    defer(fsʗ1[len(fsʗ1) - 1], (@string)"slice", ref ᒐ, recovers: true);
    throw panic("element of a slice");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void mapElement() { GoFrame ᒐ = default; try {
    var fs = new map<@string, Action<ж<target>>>{["rec"] = ((Action<ж<target>>)(main_package.rec))};
    var fsʗ1 = fs;
    defer(fsʗ1["rec"], Ꮡ(new target(10)), ref ᒐ, recovers: true);
    throw panic("element of a map");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void genericElement() { GoFrame ᒐ = default; try {
    var fs = slice<Action<nint>>([gfree<nint>]);
    var fsʗ1 = fs;
    defer(fsʗ1[0], (nint)11, ref ᒐ, recovers: true);
    throw panic("generic function in a slice");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void genericInstance() { GoFrame ᒐ = default; try {
    defer(() => gfree<@string>("i"u8), ref ᒐ, recovers: true);
    throw panic("instance of a generic function");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void helper() { free("helper"); }

internal static void helperOf(@string tag) { free(tag); }

internal static void calls(this target t) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    t.val("calls");
}

internal static void helperOfTwo<T>(T v, nint n) { gfree(v); }

internal static partial void helperDeferred() { GoFrame ᒐ = default; try {
    var f = helper;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("helper deferred");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void helperElement() { GoFrame ᒐ = default; try {
    var fs = slice<Action<@string>>([helperOf]);
    var fsʗ1 = fs;
    defer(fsʗ1[0], (@string)"element", ref ᒐ, recovers: true);
    throw panic("helper in a slice");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void helperExpression() { GoFrame ᒐ = default; try {
    var f = ((Action<target>)(main_package.calls));
    var fʗ1 = f;
    defer(fʗ1, new target(12), ref ᒐ, recovers: true);
    throw panic("method expression of a helper");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void helperGeneric() { GoFrame ᒐ = default; try {
    var f = helperOfTwo<@string>;
    var fʗ1 = f;
    defer(fʗ1, (@string)"generic", (nint)2, ref ᒐ);
    throw panic("generic helper");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void helperLiteral() { GoFrame ᒐ = default; try {
    [GoFunc("helperLiteral.func1")] void f() {
        free("literal");
    }
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ, recovers: true);
    throw panic("literal that calls a recoverer");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string /*s*/ answer(Action f) { @string s = default; GoFrame ᒐ = default; try {
    inner = default;
    defer([GoFunc("answer.func1")] () => {
        s = fmt.Sprintf("inner %v, outer %v"u8, inner, recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal partial struct main_cases /*dyn*/ {
    internal @string name;
    internal Action f;
}

internal static void main() {
    var cases = new main_cases[]{
        new("called", called), new("deferred", deferred), new("twoLevels", twoLevels),
        new("fieldCalled", fieldCalled), new("fieldDeferred", fieldDeferred),
        new("definedCalled", definedCalled), new("definedDeferred", definedDeferred),
        new("definedFieldDeferred", definedFieldDeferred), new("convertedDeferred", convertedDeferred),
        new("resultCalled", resultCalled), new("resultDeferred", resultDeferred), new("resultReturned", resultReturned),
        new("argumentsCalled", argumentsCalled), new("argumentsDeferred", argumentsDeferred),
        new("genericCalled int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
            genericCalled<nint>(1);
        }), new("genericCalled string", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        genericCalled((@string)"s");
    }),
        new("genericCalled pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
            genericCalled((ж<nint>)nil);
        }),
        new("genericDeferred int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
            genericDeferred<nint>(1);
        }), new("genericDeferred pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => {
        genericDeferred((ж<nint>)nil);
    }),
        new("box int called", [GoWrapper("box[...].called-fm", TypeArguments = "int")] () => new box<nint>(1).called()), new("box pointer called", [GoWrapper("box[...].called-fm", TypeArguments = "*int")] () => new box<ж<nint>>().called()),
        new("throughNamed", throughNamed), new("storedCalled", storedCalled), new("storedDeferred", storedDeferred),
        new("deferRecoverCalled", deferRecoverCalled), new("deferRecoverDeferred", deferRecoverDeferred),
        new("nested", nested), new("second", second),
        new("methodExpression", methodExpression), new("methodExpressionOfValue", methodExpressionOfValue),
        new("methodExpressionByPointer", methodExpressionByPointer), new("methodExpressionField", methodExpressionField),
        new("methodExpressionPackage", methodExpressionPackage),
        new("methodExpressionParameter", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => {
            takes(((Action<ж<target>>)(main_package.rec)));
        }),
        new("methodExpressionPromoted", methodExpressionPromoted), new("methodExpressionInterface", methodExpressionInterface),
        new("methodExpressionInterfaceDirect", methodExpressionInterfaceDirect),
        new("interfaceMethod", interfaceMethod), new("interfaceMethodValue", interfaceMethodValue),
        new("embeddedInterfaceMethod", embeddedInterfaceMethod),
        new("typeParameterMethod", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => {
            typeParameterMethod<targetжrecerᴾ>(Ꮡ(new target(17)));
        }),
        new("typeParameterMethodValue", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
            typeParameterMethodValue((recer)new targetжrecer(Ꮡ(new target(18))));
        }),
        new("methodExpressionGeneric", methodExpressionGeneric), new("methodExpressionCalled", methodExpressionCalled),
        new("sliceElement", sliceElement), new("mapElement", mapElement),
        new("genericElement", genericElement), new("genericInstance", genericInstance),
        new("helperDeferred", helperDeferred), new("helperElement", helperElement), new("helperExpression", helperExpression),
        new("helperGeneric", helperGeneric), new("helperLiteral", helperLiteral)
    }.slice();
    const nint rounds = 4;
    const nint each = 40;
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
