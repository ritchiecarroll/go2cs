namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct ring<T> {
    internal T v;
}

internal static partial void All<T>(this ref ring<T> r, Func<nint, T, bool> yield) { yield(0, r.v); }

internal static partial void Values<T>(this ring<T> r, Func<T, bool> yield) { yield(r.v); }

internal static partial void Use<T>(this ref ring<T> r, nint _) { }

internal static partial Action<Func<T, bool>> Iter<T>(this ж<ring<T>> Ꮡr) {
    ref var r = ref Ꮡr.DerefOrNull();

    var recvʗ1 = r.ΔClone();
    return [GoWrapper("(*ring[...]).Iter.func1")] (Func<T, bool> p1) => recvʗ1.Values(p1);
}

partial struct holder<T> {
    /*embed*/ internal ж<ring<T>> ring;
}

internal static partial void once<T>(Func<T, bool> yield) {
    T zero = builtin.GoZero<T>();
    yield(zero);
}

internal static partial void overMethod<T>(T v) { GoFrame ᒐ = default; try {
    var r = Ꮡ(new ring<T>(v.ΔCopy()));

    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, T>(r.All, loopᴛ1)) {
        var rʗ1 = r;
        defer(rʗ1.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overMethod[...].func1")] () => {
        fmt.Println("after a loop over a method:", who());
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void deferredLiteral<T>(T v) { GoFrame ᒐ = default; try {
    var r = Ꮡ(new ring<T>(v.ΔCopy()));

    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, T>(r.All, loopᴛ1)) {
        defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("deferredLiteral[...].func1")] () => {
            fmt.Println("deferred in the loop:", who());
        }, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("deferredLiteral[...].func2")] () => {
        fmt.Println("after the deferring loop:", who());
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void methodValueAfter<T>(T v) { GoFrame ᒐ = default; try {
    var r = Ꮡ(new ring<T>(v.ΔCopy()));

    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, T>(r.All, loopᴛ1)) {
        var rʗ1 = r;
        defer(rʗ1.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }
    
    var rʗ2 = r;
    var use = [GoWrapper("methodValueAfter[...].func1")] (nint p1) => rʗ2.Use(p1);
    use(1);
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("methodValueAfter[...].func2")] () => {
        fmt.Println("after a loop and a method value:", who());
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void overOthers<T>(T v) { GoFrame ᒐ = default; try {
    ref var r = ref heap<ring<T>>(new ring<T>(v.ΔCopy()), out var Ꮡr);

    // range over func on a coroutine: defer in body
    var rʗ1 = r.ΔClone();
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range<T>([GoWrapper("ring[...].Values-fm")] (Func<T, bool> p1) => rʗ1.Values(p1), loopᴛ1)) {
        defer(Ꮡr.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...].func1")] () => {
        fmt.Println("after a value receiver:", who());
    });

    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ2 in range<T>(once<T>, loopᴛ2)) {
        defer(Ꮡr.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...].func2")] () => {
        fmt.Println("after an instance:", who());
    });

    // range over func on a coroutine: defer in body
    var recvʗ1 = (new holder<T>(Ꮡr)).ring;
    var loopᴛ3 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, T>(recvʗ1.All, loopᴛ3)) {
        defer(Ꮡr.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...].func3")] () => {
        fmt.Println("after a promoted method:", who());
    });

    // range over func on a coroutine: defer in body
    var loopᴛ4 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, T>((func([GoFunc("overOthers[...].func4")] ж<ring<T>> () => {
        return Ꮡr;
    })()).All, loopᴛ4)) {
        defer(Ꮡr.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ4.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...].func5")] () => {
        fmt.Println("after a literal in the receiver:", who());
    });

    // range over func on a coroutine: defer in body
    var loopᴛ5 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, T>(Ꮡr.All, loopᴛ5)) {
        // range over func on a coroutine: defer in body
        var rʗ2 = r.ΔClone();
        var loopᴛ6 = new golib.RangeFuncLoop();
        try { foreach (var _ᴛ3 in range<T>([GoWrapper("ring[...].Values-fm")] (Func<T, bool> p1) => rʗ2.Values(p1), loopᴛ6)) {
            defer(Ꮡr.Use, (nint)1, ref ᒐ);
        } } catch (Exception ᒐe) when (loopᴛ6.Unwinds(ᒐe)) { throw; }

        // for range r.Values
        var rangeᴛ1 = new golib.RangeFuncState();
        r.Values([GoFunc("overOthers[...]-range7")] (T _) => {
            rangeᴛ1.Enter();
            return rangeᴛ1.Continue();
        });
        rangeᴛ1.Exit();
    } } catch (Exception ᒐe) when (loopᴛ5.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...].func6")] () => {
        fmt.Println("after nested loops:", who());
    });

    // for range r.All
    var rangeᴛ2 = new golib.RangeFuncState();
    r.All([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...]-range8")] (nint _Δp0, T _Δp1) => {
        rangeᴛ2.Enter();
        goǃ(Ꮡr.Use, (nint)1);
        return rangeᴛ2.Continue();
    });
    rangeᴛ2.Exit();

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overOthers[...].func7")] () => {
        fmt.Println("after a loop without a defer:", who());
    });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct overLocalTypeAndCalls_pair<T> /*dyn*/ {
    internal T a, b;
}

internal static partial void overLocalTypeAndCalls<T>(T v) { GoFrame ᒐ = default; try {
    var r = Ꮡ(new ring<overLocalTypeAndCalls_pair<T>>(new overLocalTypeAndCalls_pair<T>(v.ΔCopy(), v.ΔCopy())));

    // range over func on a coroutine: defer in body
    var loopᴛ1 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, overLocalTypeAndCalls_pair<T>>(r.All, loopᴛ1)) {
        var rʗ1 = r;
        defer(rʗ1.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ1.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overLocalTypeAndCalls[...].func1")] () => {
        fmt.Println("after a type of the function:", who());
    });

    // range over func on a coroutine: defer in body
    var loopᴛ2 = new golib.RangeFuncLoop();
    try { foreach (var _ᴛ1 in range(r.Iter(), loopᴛ2)) {
        var rʗ2 = r;
        defer(rʗ2.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ2.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overLocalTypeAndCalls[...].func2")] () => {
        fmt.Println("after an iterator from a call:", who());
    });

    var @fixed = Ꮡ(new ring<nint>(1));

    // range over func on a coroutine: defer in body
    var loopᴛ3 = new golib.RangeFuncLoop();
    try { foreach ((_, _) in range<nint, nint>(@fixed.All, loopᴛ3)) {
        var fixedʗ1 = @fixed;
        defer(fixedʗ1.Use, (nint)1, ref ᒐ);
    } } catch (Exception ᒐe) when (loopᴛ3.Unwinds(ᒐe)) { throw; }

    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overLocalTypeAndCalls[...].func3")] () => {
        fmt.Println("after a receiver without type parameters:", who());
    });

    // for range r.All
    var rangeᴛ1 = new golib.RangeFuncState();
    r.All([GoFunc("overLocalTypeAndCalls[...]-range4")] (nint _Δp0, overLocalTypeAndCalls_pair<T> _Δp1) => {
        rangeᴛ1.Enter();
        return rangeᴛ1.Break();
    });
    rangeᴛ1.Exit();

    var rʗ3 = r;
    run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overLocalTypeAndCalls[...].func4")] () => { GoFrame ᒐ = default; try {
        // range over func on a coroutine: defer in body
        var loopᴛ4 = new golib.RangeFuncLoop();
        try { foreach ((_, _) in range<nint, overLocalTypeAndCalls_pair<T>>(rʗ3.All, loopᴛ4)) {
            var rʗ4 = rʗ3;
            defer(rʗ4.Use, (nint)1, ref ᒐ);
        } } catch (Exception ᒐe) when (loopᴛ4.Unwinds(ᒐe)) { throw; }

        run([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overLocalTypeAndCalls[...].func4.1")] () => {
            fmt.Println("in a literal, after its loop:", who());
        });
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void rangesOverFunctions() {
    overMethod<nint>(1);
    deferredLiteral((@string)"x");
    methodValueAfter(2.5D);
    overOthers<nint>(1);
    overLocalTypeAndCalls<nint>(1);
}

} // end main_package
