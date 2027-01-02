namespace go.RecoverAcrossPackages;

using fmt = fmt_package;
using System.Runtime.CompilerServices;
using ꓸꓸꓸstring = variadic<@string>;

partial class lib_package {

public static any Read;

public static void Catch() { GoFrame ᒐ = default; try {
    Read = recover(GoFrame.IsDeferredCall());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void CatchAs(@string name) { GoFrame ᒐ = default; try {
    Read = with(name, recover(GoFrame.IsDeferredCall()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void CatchAll(params ꓸꓸꓸstring namesʗp) { GoFrame ᒐ = default; try {
    var names = namesʗp.sslice();

    Read = with(fmt.Sprint(len(names)), recover(GoFrame.IsDeferredCall()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static error CatchRet() { GoFrame ᒐ = default; try {
    Read = recover(GoFrame.IsDeferredCall());
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static T CatchOf<T>(T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();

    Read = with(fmt.Sprint((v.ΔCopy()).OrTypedNilOf()), recover(GoFrame.IsDeferredCall()));
    return v;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public static void CatchLater() { GoFrame ᒐ = default; try {
    defer(builtin.deferredRecover(GoFrame.IsDeferredCall()), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void CatchTwice() { GoFrame ᒐ = default; try {
    var first = recover(GoFrame.IsDeferredCall());
    Read = fmt.Sprint(first, " ", recover(GoFrame.IsDeferredCall()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void Around() { Catch(); }

public static error AroundAs(@string name) {
    CatchAs(name);
    return default;
}

public static void AroundLit() {
    func([GoFunc("AroundLit.func1")] () => {
        Catch();
    })();
}

public static Action Handler() { return Catch; }
public static partial void Run(Action f) { f(); }

internal static any with(@string name, any r) {
    if (r == nil) {
        return default;
    }
    return fmt.Sprint(name, ":", r);
}

public static void CatchErr(ж<error> Ꮡerr) { GoFrame ᒐ = default; try {
    ref var err = ref Ꮡerr.DerefOrNull();

    var r = recover(GoFrame.IsDeferredCall()); if (r != nil) {
        err = fmt.Errorf("caught %v"u8, r);
        Read = err;
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct Guard {
    public @string Name;
}

internal static void Close⁔(/*this*/ Guard g) { GoFrame ᒐ = default; try {
    Read = with(g.Name, recover(GoFrame.IsDeferredCall()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void ClosePtr⁔(/*this*/ ж<Guard> Ꮡg) { GoFrame ᒐ = default; try {
    ref var g = ref Ꮡg.DerefOrNull();

    Read = with(g.Name, recover(GoFrame.IsDeferredCall()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static error CloseAs⁔(/*this*/ Guard g, nint n) { GoFrame ᒐ = default; try {
    Read = with(fmt.Sprint(g.Name, n), recover(GoFrame.IsDeferredCall()));
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial interface Closer {
    void Close();
}

partial struct Reset {
}

partial interface Resetter {
    void Reset();
}

internal static void Reset⁔(/*this*/ ж<Guard> Ꮡg) { GoFrame ᒐ = default; try {
    ref var g = ref Ꮡg.DerefOrNull();

    Read = with(g.Name, recover(GoFrame.IsDeferredCall()));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct Box<T> {
    public T V;
}

internal static error Put⁔<T>(/*this*/ ж<Box<T>> Ꮡb, T v) { GoFrame ᒐ = default; try {
    v = v.ΔCopy();
    ref var b = ref Ꮡb.DerefOrNull();

    ref var bᴛ1 = ref b.V;
    (var bᴛ2, any Readᴛ1) = (v.ΔCopy(), with(fmt.Sprint((v).OrTypedNilOf()), recover(GoFrame.IsDeferredCall())));
    assign(ref bᴛ1, bᴛ2);
    Read = Readᴛ1;
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public delegate void Hook();

internal static partial void Fire⁔(/*this*/ Hook h) { h(); }

internal static partial void FirePtr⁔(/*this*/ ж<Hook> Ꮡh) {
    ref var h = ref Ꮡh.DerefOrNull();

    h();
}

internal static partial bool With⁔(/*this*/ Hook h, @string s) {
    h();
    return s != ""u8;
}

partial interface Firer {
    void Fire();
}

partial interface Doer {
    void Do();
}

partial struct Hooks {
    public Action Done;
}

internal static partial void Run⁔(/*this*/ Hooks h) { GoFrame ᒐ = default; try {
    var hʗ1 = h;
    defer(hʗ1.Done, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void Defer(Action f) { GoFrame ᒐ = default; try {
    defer(f, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferArg(Action<@string> f, @string arg) { GoFrame ᒐ = default; try {
    defer(f, arg, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferRet(Func<error> f) { GoFrame ᒐ = default; try {
    defer(ᴛ0 => ᴛ0(), f, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferAll(Actionꓸꓸꓸ<nint> f) { GoFrame ᒐ = default; try {
    defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), f, 1, 2, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferOf<T>(Action<T> f, T v) { GoFrame ᒐ = default; try {
    defer(f, v.ΔCopy(), ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferDo(Doer d) { GoFrame ᒐ = default; try {
    defer(d.Do, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferDoValue(Doer d) { GoFrame ᒐ = default; try {
    var f = d.Do;
    var fʗ1 = f;
    defer(fʗ1, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static partial void DeferLit(Action f) { GoFrame ᒐ = default; try {
    defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("DeferLit.func1")] () => {
        f();
    }, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

public static void DeferHelp(Doer d) { GoFrame ᒐ = default; try {
    defer(help, d, ref ᒐ);
    throw panic((nint)1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void help(Doer d) { d.Do(); }

} // end lib_package
