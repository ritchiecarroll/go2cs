namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using Δsync = sync_package;
using time = time_package;
using lib = RecoverAcrossPackages.lib_package;
using RecoverAcrossPackages;
using System.Runtime.CompilerServices;
using ꓸꓸꓸAction = variadic<Action>;
using ꓸꓸꓸnint = variadic<nint>;

partial class main_package {

internal static void rec() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    lib.Read = recover(calledByDefer);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void recAs(@string name) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    lib.Read = with(name, recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static error recRet() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    lib.Read = recover(calledByDefer);
    return default;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void recAll(params ꓸꓸꓸnint nsʗp) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    var ns = nsʗp.slice();

    lib.Read = with(fmt.Sprint(ns), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void recOf<T>(T v) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    v = v.ΔCopy();

    lib.Read = with(fmt.Sprint((v).OrTypedNilOf()), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void recLater() { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    defer(builtin.deferredRecover(calledByDefer), ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void help() { rec(); }
internal static void helpAs(@string name) { recAs(name); }
internal static error helpRet() { return recRet(); }

internal static void helpAll(params ꓸꓸꓸnint nsʗp) {
    var ns = nsʗp;

    recAll(ns.ꓸꓸꓸ);
}

internal static void around() { lib.Catch(); }

internal static any with(@string name, any r) {
    if (r == nil) {
        return default;
    }
    return fmt.Sprint(name, ":", r);
}

internal static partial void closeAll(params ꓸꓸꓸAction fsʗp) {
    var fs = fsʗp.sslice();

    foreach (var (_, f) in range(fs)) {
        f();
    }
}

internal delegate void variadic(params ꓸꓸꓸnint _ʗp);

partial struct res {
    internal nint n;
}

internal static void Close(this res r) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    rec();
}

internal static nint CloseAs(this res r, nint n) {
    rec();
    return n;
}

internal static void ClosePtr(this ref res r) { rec(); }

internal static void Catch(this res r) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    lib.Read = with(fmt.Sprint(r.n), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static bool CatchAs(this ж<res> Ꮡr, nint n) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var r = ref Ꮡr.DerefOrNull();

    lib.Read = with(fmt.Sprint(r.n, n), recover(calledByDefer));
    return true;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

internal static void Do(this ж<res> Ꮡr) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?
    ref var r = ref Ꮡr.DerefOrNull();

    lib.Read = with(fmt.Sprint(r.n), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void clean(this res r) { GoFrame ᒐ = default; try {
    var calledByDefer = GoFrame.TakeDeferredCall(); // Go: is this call the deferred one?

    lib.Read = with(fmt.Sprint(r.n), recover(calledByDefer));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void calls(this res r) {
    GoFrame.TakeDeferredCall(); // Go: a recover further down is not the deferred call's

    r.clean();
}

partial struct outer {
    /*embed*/ internal ж<res> res;
}
partial struct wrap {
    /*embed*/ public ж<RecoverAcrossPackages.lib_package.Guard> Guard;
}

internal delegate void doFunc();

internal static partial void Do(this doFunc f) { f(); }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object notRunˢ = (@string)"not run"u8;

internal static partial @string /*text*/ answer(Action f) { @string text = default; GoFrame ᒐ = default; try {
    lib.Read = notRunˢ;
    defer([GoFunc("answer.func1")] () => {
        text = fmt.Sprint(lib.Read, ", then ", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return text; }

internal partial struct main_cases /*dyn*/ {
    internal @string name;
    internal Action f;
}

internal static void main() {
    var g = Ꮡ(new lib.Guard(Name: "g"));
    ref var w = ref heap<wrap>(new wrap(g), out var Ꮡw);
    var r = Ꮡ(new res(7));
    lib.Closer closer = w;
    lib.Resetter resetter = new lib.GuardжResetter(g);
    ref var hook = ref heap<lib.Hook>(new lib.Hook(rec), out var Ꮡhook);
    var box = Ꮡ(new lib.Box<@string>());
    [GoFunc("main.func1")] any byName(any v, @string name) => reflect.ValueOf(v).MethodByName(name).Interface();

        var gʗ1 = g;

        var gʗ3 = g;

        var gʗ5 = g;

        var wʗ1 = w;

        var closerʗ1 = closer;

        var resetterʗ1 = resetter;

        var resetterʗ2 = resetter;

        var gʗ7 = g;

        var closerʗ2 = closer;

        var boxʗ1 = box;

        var gʗ9 = g;












        var gʗ10 = g;

        var gʗ12 = g;

        var closerʗ4 = closer;






        var byNameʗ1 = byName;
        var rʗ1 = r;

        var byNameʗ2 = byName;
        var rʗ2 = r;

        var byNameʗ3 = byName;
        var rʗ3 = r;

        var byNameʗ4 = byName;
        var rʗ4 = r;

        var byNameʗ5 = byName;
        var rʗ5 = r;

        var byNameʗ6 = byName;
        var gʗ14 = g;

        var rʗ6 = r;













        var rʗ8 = r;

        var rʗ9 = r;

        var rʗ10 = r;

        var rʗ11 = r;

        var rʗ12 = r;





        var rʗ13 = r;



        var rʗ14 = r;

    var cases = new main_cases[]{
        new("exported", [GoFunc("main.func2")] () => { GoFrame ᒐ = default; try {
            defer(lib.Catch, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, argument", [GoFunc("main.func3")] () => { GoFrame ᒐ = default; try {
            defer(() => lib.CatchAs("a"), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, variadic", [GoFunc("main.func4")] () => { GoFrame ᒐ = default; try {
            defer(() => lib.CatchAll("a", "b"), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, result", [GoFunc("main.func5")] () => { GoFrame ᒐ = default; try {
            defer(() => lib.CatchRet(), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, generic", [GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
            defer(() => lib.CatchOf<nint>(3), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, error", [GoFunc("main.func7")] () => { GoFrame ᒐ = default; try {
            ref var err = ref heap<error>(out var Ꮡerr);
            defer(lib.CatchErr, Ꮡerr, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, defer recover", [GoFunc("main.func8")] () => { GoFrame ᒐ = default; try {
            defer(lib.CatchLater, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, twice", [GoFunc("main.func9")] () => { GoFrame ᒐ = default; try {
            defer(lib.CatchTwice, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, func value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => { GoFrame ᒐ = default; try {
            var f = lib.CatchOf<@string>;
            var fʗ1 = f;
            defer(fʗ1, (@string)"v", ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, handler", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => { GoFrame ᒐ = default; try {
            defer(lib.Handler(), ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method", [GoFunc("main.func12")] () => { GoFrame ᒐ = default; try {
            var gʗ2 = gʗ1;
            defer(ᴛ0 => ᴛ0.Close(), (~gʗ2), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, pointer", [GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
            var gʗ4 = gʗ3;
            defer(gʗ4.ClosePtr, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, arguments", [GoFunc("main.func14")] () => { GoFrame ᒐ = default; try {
            var gʗ6 = gʗ5;
            defer((ᴛ0, ᴛ1) => ᴛ0.CloseAs(ᴛ1), (~gʗ6), 2, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, promoted", [GoFunc("main.func15")] () => { GoFrame ᒐ = default; try {
            defer(wʗ1.Guard.ClosePtr, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => { GoFrame ᒐ = default; try {
            defer(closerʗ1.Close, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, name of a type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => { GoFrame ᒐ = default; try {
            defer(resetterʗ1.Reset, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, name of a type, value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => { GoFrame ᒐ = default; try {
            
            var resetterʗ3 = resetterʗ2;
            var f = resetterʗ3.Reset;
            var fʗ2 = f;
            defer(fʗ2, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => { GoFrame ᒐ = default; try {
            var recvʗ1 = ~gʗ7;
            
            var gʗ8 = gʗ7;
            var f = [GoWrapper("Guard.CloseAs-fm", "RecoverAcrossPackages/lib")] (nint p1) => recvʗ1.CloseAs(p1);
            var fʗ3 = f;
            defer(fʗ3, (nint)4, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, interface's value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => { GoFrame ᒐ = default; try {
            
            var closerʗ3 = closerʗ2;
            var f = closerʗ3.Close;
            var fʗ4 = f;
            defer(fʗ4, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, generic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => { GoFrame ᒐ = default; try {
            
            var boxʗ2 = boxʗ1;
            var f = [GoWrapper("(*Box[...]).Put-fm", "RecoverAcrossPackages/lib", TypeArguments = "string")] (@string p1) => boxʗ2.Put(p1);
            var fʗ5 = f;
            defer(fʗ5, (@string)"p", ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, expression", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => { GoFrame ᒐ = default; try {
            
            var f = ((Func<lib.Guard, nint, error>)(global::go.RecoverAcrossPackages.libᴛGuard.CloseAs));
            var fʗ6 = f;
            defer(fʗ6, gʗ9.Value, (nint)5, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),

        new("exported, called", [GoFunc("main.func23")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("main.func23.1")] () => {
                lib.Catch();
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called with an argument", [GoFunc("main.func24")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("main.func24.1")] () => {
                lib.CatchAs("a");
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called variadic", [GoFunc("main.func25")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("main.func25.1")] () => {
                lib.CatchAll("a");
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called generic", [GoFunc("main.func26")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("main.func26.1")] () => {
                lib.CatchOf((@string)"x");
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called error", [GoFunc("main.func27")] () => { GoFrame ᒐ = default; try {
            ref var err = ref heap<error>(out var Ꮡerr);
            defer([GoFunc("main.func27.1")] () => {
                lib.CatchErr(Ꮡerr);
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called defer recover", [GoFunc("main.func28")] () => { GoFrame ᒐ = default; try {
            defer([GoFunc("main.func28.1")] () => {
                lib.CatchLater();
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called by a function", [GoFunc("main.func29")] () => { GoFrame ᒐ = default; try {
            defer(around, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called by its package", [GoFunc("main.func30")] () => { GoFrame ᒐ = default; try {
            defer(lib.Around, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called by its package with an argument", [GoFunc("main.func31")] () => { GoFrame ᒐ = default; try {
            defer(() => lib.AroundAs("s"), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called by a literal of its package", [GoFunc("main.func32")] () => { GoFrame ᒐ = default; try {
            defer(lib.AroundLit, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("exported, called by a runner", [GoFunc("main.func33")] () => { GoFrame ᒐ = default; try {
            defer(lib.Run, lib.Catch, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, called", [GoFunc("main.func34")] () => { GoFrame ᒐ = default; try {
            var gʗ11 = gʗ10;
            defer([GoFunc("main.func34.1")] () => {
                gʗ11.Close();
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, called with arguments", [GoFunc("main.func35")] () => { GoFrame ᒐ = default; try {
            var gʗ13 = gʗ12;
            defer([GoFunc("main.func35.1")] () => {
                gʗ13.CloseAs(2);
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("method, called on an interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func36")] () => { GoFrame ᒐ = default; try {
            var closerʗ5 = closerʗ4;
            defer([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func36.1")] () => {
                closerʗ5.Close();
            }, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),

        new("hook", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func37")] () => { GoFrame ᒐ = default; try {
            var hookʗ1 = Ꮡhook.ValueSlot;
            
            var f = [GoWrapper("Hook.Fire-fm", "RecoverAcrossPackages/lib")] () => hookʗ1.Fire();
            var fʗ7 = f;
            defer(fʗ7, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("hook, pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func38")] () => { GoFrame ᒐ = default; try {
            var f = Ꮡhook.FirePtr;
            var fʗ8 = f;
            defer(fʗ8, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("hook, argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func39")] () => { GoFrame ᒐ = default; try {
            var hookʗ2 = Ꮡhook.ValueSlot;
            
            var f = [GoWrapper("Hook.With-fm", "RecoverAcrossPackages/lib")] (@string p1) => hookʗ2.With(p1);
            var fʗ9 = f;
            defer(fʗ9, (@string)"x", ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("hook, interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func40")] () => { GoFrame ᒐ = default; try {
            lib.Firer i = new lib_HookᴠFirer(Ꮡhook.ValueSlot);
            
            var iʗ1 = i;
            var f = iʗ1.Fire;
            var fʗ10 = f;
            defer(fʗ10, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("hook, by name", [GoFunc("main.func41")] () => { GoFrame ᒐ = default; try {
            defer(ᴛ0 => ᴛ0.Fire(), Ꮡhook.ValueSlot, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),

        new("reflect, called", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func42")] () => { GoFrame ᒐ = default; try {
            var f = byNameʗ1(rʗ1.Value, "Close")._ᶠ<Action>();
            var fʗ11 = f;
            defer(fʗ11, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("reflect, called with a result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func43")] () => { GoFrame ᒐ = default; try {
            var f = byNameʗ2(rʗ2.Value, "CloseAs")._ᶠ<Func<nint, nint>>();
            var fʗ12 = f;
            defer(fʗ12, (nint)3, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("reflect, called on a pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func44")] () => { GoFrame ᒐ = default; try {
            var f = byNameʗ3(rʗ3.OrTypedNil(), "ClosePtr")._ᶠ<Action>();
            var fʗ13 = f;
            defer(fʗ13, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("reflect, recovers", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func45")] () => { GoFrame ᒐ = default; try {
            var f = byNameʗ4(rʗ4.Value, "Catch")._ᶠ<Action>();
            var fʗ14 = f;
            defer(fʗ14, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("reflect, recovers with a result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func46")] () => { GoFrame ᒐ = default; try {
            var f = byNameʗ5(rʗ5.OrTypedNil(), "CatchAs")._ᶠ<Func<nint, bool>>();
            var fʗ15 = f;
            defer(fʗ15, (nint)3, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("reflect, recovers, another package's", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func47")] () => { GoFrame ᒐ = default; try {
            var f = byNameʗ6(gʗ14.OrTypedNil(), "CloseAs")._ᶠ<Func<nint, error>>();
            var fʗ16 = f;
            defer(fʗ16, (nint)3, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("reflect, Call", [GoFunc("main.func48")] () => { GoFrame ᒐ = default; try {
            var rʗ7 = rʗ6;
            defer((ᴛ0, ᴛ1) => ᴛ0.Call(ᴛ1), reflect.ValueOf(rʗ7.OrTypedNil()).MethodByName("Catch"), (slice<reflect.Value>)(default), ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),

        new("variadic, called", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func49")] () => { GoFrame ᒐ = default; try {
            Actionꓸꓸꓸ<Action> f = closeAll;
            defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), f, rec, ref ᒐ);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("variadic, helper", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func50")] () => { GoFrame ᒐ = default; try {
            Actionꓸꓸꓸ<nint> f = helpAll;
            defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), f, 1, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("variadic, recovers", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func51")] () => { GoFrame ᒐ = default; try {
            Actionꓸꓸꓸ<nint> f = recAll;
            defer((ᴛ0, ᴛ1, ᴛ2) => ᴛ0(ᴛ1, ᴛ2), f, 1, 2, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("variadic, of a defined type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func52")] () => { GoFrame ᒐ = default; try {
            variadic f = recAll;
            defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), f, 1, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),
        new("variadic, helper of a defined type", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func53")] () => { GoFrame ᒐ = default; try {
            variadic f = helpAll;
            defer((ᴛ0, ᴛ1) => ᴛ0(ᴛ1), f, 1, ref ᒐ, recovers: true);
            throw panic((nint)1);
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }),

        new("handed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func54")] () => {
            lib.Defer(rec);
        }),
        new("handed, argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func55")] () => {
            lib.DeferArg(recAs, "a");
        }),
        new("handed, result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func56")] () => {
            lib.DeferRet(recRet);
        }),
        new("handed, variadic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func57")] () => {
            lib.DeferAll(recAll);
        }),
        new("handed, generic", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func58")] () => {
            lib.DeferOf<nint>(recOf<nint>, 4);
        }),
        new("handed, defer recover", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func59")] () => {
            lib.Defer(recLater);
        }),
        new("handed, field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func60")] () => {
            new lib.Hooks(Done: rec).Run();
        }),
        new("handed, method value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func61")] () => {
            var recvʗ2 = ~rʗ8;
            lib.Defer([GoWrapper("res.clean-fm")] () => recvʗ2.clean());
        }),
        new("handed, method expression", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func62")] () => {
            lib.DeferOf<res>(((Action<res>)(main_package.clean)), rʗ9.Value);
        }),
        new("handed, interface", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func63")] () => {
            lib.DeferDo(new resжDoer(rʗ10));
        }),
        new("handed, promoted", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func64")] () => {
            lib.DeferDo(new outer(rʗ11));
        }),
        new("handed, interface's method value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func65")] () => {
            lib.DeferDoValue(new resжDoer(rʗ12));
        }),
        new("handed, helper", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func66")] () => {
            lib.Defer(help);
        }),
        new("handed, helper with an argument", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func67")] () => {
            lib.DeferArg(helpAs, "b");
        }),
        new("handed, helper with a result", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func68")] () => {
            lib.DeferRet(helpRet);
        }),
        new("handed, variadic helper", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func69")] () => {
            lib.DeferAll(helpAll);
        }),
        new("handed, method value that calls", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func70")] () => {
            var recvʗ3 = ~rʗ13;
            lib.Defer([GoWrapper("res.calls-fm")] () => recvʗ3.calls());
        }),
        new("handed, interface that calls", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func71")] () => {
            lib.DeferDo(new doFuncᴠDoer(new doFunc(rec)));
        }),
        new("handed, called", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func72")] () => {
            lib.DeferLit(rec);
        }),
        new("handed, called by a helper", [GoFunc("main.func73")] () => {
            lib.DeferHelp(new resжDoer(rʗ14));
        }),
        new("handed, sync.OnceFunc", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func74")] () => {
            lib.Defer(Δsync.OnceFunc(rec));
        })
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
