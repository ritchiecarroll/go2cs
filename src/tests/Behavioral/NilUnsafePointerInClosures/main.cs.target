global using alias = go.unsafe_package.Pointer;

namespace go;

using fmt = fmt_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static void show(@string name, any v) { fmt.Println(name, v); }

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static readonly ж<nint> Ꮡn = new StaticBox<nint>(7);
internal static ref nint n => ref ((StaticBox<nint>)Ꮡn).ValueSlot;
internal static readonly ж<@unsafe.Pointer> Ꮡgup = new StaticBox<@unsafe.Pointer>(default(@unsafe.Pointer));
internal static ref @unsafe.Pointer gup => ref ((StaticBox<@unsafe.Pointer>)Ꮡgup).ValueSlot;

internal static partial bool param(@unsafe.Pointer upʗp) {
    ref var up = ref heap(upʗp, out var Ꮡup);

    var p = Ꮡup;
    [GoFunc("param.func1")] bool f() => Ꮡup.ValueSlot == nil;
    @unsafe.Pointer.StoreWord(p, @unsafe.Pointer.FromPinnedBox(Ꮡn));
    return f();
}

internal static partial bool paramNil(@unsafe.Pointer upʗp) {
    ref var up = ref heap(upʗp, out var Ꮡup);

    var p = Ꮡup;
    [GoFunc("paramNil.func1")] bool f() => Ꮡup.ValueSlot == nil;
    return f() && p != nil;
}

internal static @unsafe.Pointer /*up*/ named() { heap<@unsafe.Pointer>(out var Ꮡup); GoFrame ᒐ = default; try {
    ref var up = ref Ꮡup.ValueSlot;

    var p = Ꮡup;
    var pʗ1 = p;
    defer([GoFunc("named.func1")] () => {
        if (Ꮡup.ValueSlot == nil) {
            @unsafe.Pointer.StoreWord(pʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡn));
        }
    }, ref ᒐ);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return Ꮡup.ValueSlot; }

internal static partial (@unsafe.Pointer up, error err) namedErr(bool fail) { heap<@unsafe.Pointer>(out var Ꮡup); error err = default; GoFrame ᒐ = default; try {
    ref var up = ref Ꮡup.ValueSlot;

    [GoFunc("namedErr.func1")] void set(ж<@unsafe.Pointer> q) {
        @unsafe.Pointer.StoreWord(q, default);
    }
    defer([GoFunc("namedErr.func2")] () => {
        var r = recover(); if (r != nil) {
            err = fmt.Errorf("got %v, up nil %v"u8, r, Ꮡup.ValueSlot == nil);
        }
    }, ref ᒐ);
    set(Ꮡup);
    if (fail) {
        throw panic("fail");
    }
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (Ꮡup.ValueSlot, err); }

internal static partial bool global() {
    var p = Ꮡgup;
    [GoFunc("global.func1")] bool f() => gup == nil;
    return f() && @unsafe.Pointer.LoadWord(p) == nil;
}

internal static partial (@unsafe.Pointer, bool) gen<T>(T xʗp) {
    ref var x = ref heap(xʗp.ΔCopy(), out var Ꮡx);

    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    var p = Ꮡup;
    [GoFunc("gen[...].func1")] bool f() => Ꮡup.ValueSlot == nil;
    var b = f();
    @unsafe.Pointer.StoreWord(p, @unsafe.Pointer.FromPinnedBox(Ꮡx));
    var evalᴛ1 = b && !f();
    return (up, evalᴛ1);
}

partial struct ptr /*global::go.unsafe_package.Pointer*/;

internal partial struct main_s /*dyn*/ {
    internal @unsafe.Pointer up;
}

internal static void main() {
    @try("read", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func1.1")] bool isNil() => Ꮡup.ValueSlot == nil;
        show("read", isNil() && p != nil);
    });
    @try("alias", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        ref var up = ref heap<alias>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func2.1")] bool isNil() => Ꮡup.ValueSlot == default;
        show("alias", isNil() && @unsafe.Pointer.LoadWord(p) == default);
    });
    @try("defined", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
        ref var up = ref heap<ptr>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func3.1")] bool isNil() => Ꮡup.Value == default;
        show("defined", isNil() && p.Value == default);
    });
    @try("store", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func4.1")] void set(@unsafe.Pointer q) {
            Ꮡup.ValueSlot = q;
        }
        set(@unsafe.Pointer.FromPinnedBox(Ꮡn));
        show("store", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(p)));
        set(nil);
        show("store nil", @unsafe.Pointer.LoadWord(p) == nil);
        set(@unsafe.Pointer.FromPinnedBox(Ꮡn));
        show("store again", ~@unsafe.Pointer.To<nint>(Ꮡup.ValueSlot));
    });
    @try("store outside", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func5.1")] bool isNil() => Ꮡup.ValueSlot == nil;
        Ꮡup.ValueSlot = @unsafe.Pointer.FromPinnedBox(Ꮡn);
        show("store outside", !isNil() && @unsafe.Pointer.LoadWord(p) != nil);
    });
    @try("declared pair", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        Ꮡup.ValueSlot = @unsafe.Pointer.FromPinnedBox(Ꮡn);
        nint two = 2;
        var p = Ꮡup;
        [GoFunc("main.func6.1")] bool isNil() => Ꮡup.ValueSlot == nil;
        show("declared pair", !isNil() && @unsafe.Pointer.LoadWord(p) != nil && two == 2);
    });
    @try("declared from a call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        (Ꮡup.ValueSlot, var ok) = gen<nint>(5);
        var p = Ꮡup;
        [GoFunc("main.func7.1")] bool isNil() => Ꮡup.ValueSlot == nil;
        show("declared from a call", !isNil() && @unsafe.Pointer.LoadWord(p) != nil && ok);
    });
    @try("copy", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func8.1")] @unsafe.Pointer get() => Ꮡup.ValueSlot;
        @unsafe.Pointer q = get();
        show("copy", q == nil && @unsafe.Pointer.LoadWord(p) == nil);
    });
    @try("uintptr", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func9.1")] uintptr num() => (uintptr)Ꮡup.ValueSlot;
        show("uintptr", num());
        _ = p;
    });
    @try("any", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func10.1")] any box() => @unsafe.Pointer.OrTypedNil(Ꮡup.ValueSlot);
        var b = box();
        show("any nil", b == nil);
        fmt.Printf("%T %v\n"u8, b, AreEqual(b, ((any)@unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default))));
        _ = p;
    });
    @try("address", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        [GoFunc("main.func11.1")] ж<@unsafe.Pointer> addr() => Ꮡup;
        show("address", @unsafe.Pointer.LoadWord(addr()) == nil);
        @unsafe.Pointer.StoreWord(addr(), @unsafe.Pointer.FromPinnedBox(Ꮡn));
        show("address set", ~@unsafe.Pointer.To<nint>(Ꮡup.ValueSlot));
    });
    @try("goroutine", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        ref var wg = ref heap(new Δsync.WaitGroup(), out var Ꮡwg);
        Ꮡwg.Add(1);
        goǃ([GoFunc("main.func12.1")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwg.Done, ref ᒐ);
            if (Ꮡup.ValueSlot == nil) {
                Ꮡup.ValueSlot = @unsafe.Pointer.FromPinnedBox(Ꮡn);
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
        Ꮡwg.Wait();
        show("goroutine", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(p)));
    });
    @try("defer", [GoFunc("main.func13")] () => { GoFrame ᒐ = default; try {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        var pʗ1 = p;
        defer([GoFunc("main.func13.1")] () => {
            show("defer", Ꮡup.ValueSlot == nil && @unsafe.Pointer.LoadWord(pʗ1) == nil);
        }, ref ᒐ);
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    @try("nested", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func14.1")] Func<bool> f() => [GoFunc("main.func14.1.1")] () => Ꮡup.ValueSlot == nil;
        show("nested", f()());
        _ = p;
    });
    @try("convert", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func15.1")] ж<nint> f() => @unsafe.Pointer.To<nint>(Ꮡup.ValueSlot);
        show("convert", f() == nil);
        @unsafe.Pointer.StoreWord(p, @unsafe.Pointer.FromPinnedBox(Ꮡn));
        show("convert set", f().Value);
    });
    @try("add", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func16.1")] uintptr f() => (uintptr)@unsafe.Add(Ꮡup.ValueSlot, 8);
        show("add", f());
        _ = p;
    });
    @try("compare", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => {
        ref var a = ref heap<@unsafe.Pointer>(out var Ꮡa);
        ref var b = ref heap<@unsafe.Pointer>(out var Ꮡb);
        var (pa, pb) = (Ꮡa, Ꮡb);
        [GoFunc("main.func17.1")] bool f() => Ꮡa.ValueSlot == Ꮡb.ValueSlot;
        show("compare", f() && @unsafe.Pointer.LoadWord(pa) == @unsafe.Pointer.LoadWord(pb));
    });
    @try("swap", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => {
        ref var a = ref heap<@unsafe.Pointer>(out var Ꮡa);
        Ꮡa.ValueSlot = (@unsafe.Pointer)default;
        ref var b = ref heap<@unsafe.Pointer>(out var Ꮡb);
        Ꮡb.ValueSlot = @unsafe.Pointer.FromPinnedBox(Ꮡn);
        var (pa, pb) = (Ꮡa, Ꮡb);
        [GoFunc("main.func18.1")] void f() {
            (Ꮡa.ValueSlot, Ꮡb.ValueSlot) = (Ꮡb.ValueSlot, Ꮡa.ValueSlot);
        }
        f();
        show("swap", @unsafe.Pointer.LoadWord(pb) == nil && ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(pa)) == 7);
        f();
        show("swap back", Ꮡa.ValueSlot == nil && ~@unsafe.Pointer.To<nint>(Ꮡb.ValueSlot) == 7);
    });
    @try("switch", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("main.func19.1")] @string f() {
            switch (Ꮡup.ValueSlot) {
            case var ᴛ when ᴛ == default: {
                return "nil";
            }}

            return "set";
        }
        show("switch", f());
        @unsafe.Pointer.StoreWord(p, @unsafe.Pointer.FromPinnedBox(Ꮡn));
        show("switch set", f());
    });
    @try("loop", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => {
        for (nint i = 0; i < 2; i++) {
            ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
            var p = Ꮡup;
            [GoFunc("main.func20.1")] bool f() => Ꮡup.ValueSlot == nil;
            show("loop", f());
            @unsafe.Pointer.StoreWord(p, @unsafe.Pointer.FromPinnedBox(Ꮡn));
            show("loop set", f());
        }
    });
    @try("array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => {
        ref var a = ref heap(new array<@unsafe.Pointer>(2), out var Ꮡa);
        var p = Ꮡa.at<@unsafe.Pointer>(1);
        [GoFunc("main.func21.1")] bool f() => Ꮡa.Value[1] == nil;
        show("array", f() && @unsafe.Pointer.LoadWord(p) == nil);
    });
    @try("struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => {
        ref var s = ref heap(new main_s(), out var Ꮡs);
        var p = Ꮡs.of(main_s.Ꮡup);
        [GoFunc("main.func22.1")] bool f() => Ꮡs.Value.up == nil;
        show("struct", f() && @unsafe.Pointer.LoadWord(p) == nil);
    });
    @try("deref of nil", [GoFunc("main.func23")] () => {
        ж<@unsafe.Pointer> pp = default;
        show("deref of nil", @unsafe.Pointer.LoadWord(pp) == nil);
    });
    @try("deref of nil in a closure", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func24")] () => {
        ref var pp = ref heap<ж<@unsafe.Pointer>>(out var Ꮡpp);
        var q = Ꮡpp;
        [GoFunc("main.func24.1")] bool f() => @unsafe.Pointer.LoadWord(Ꮡpp.ValueSlot) == nil;
        show("deref of nil in a closure", f());
        _ = q;
    });
    @try("param", [GoFunc("main.func25")] () => {
        show("param", param(nil));
    });
    @try("paramNil", [GoFunc("main.func26")] () => {
        show("paramNil", paramNil(nil));
    });
    @try("named", [GoFunc("main.func27")] () => {
        show("named", ~@unsafe.Pointer.To<nint>(named()));
    });
    @try("namedErr", [GoFunc("main.func28")] () => {
        var (up, err) = namedErr(false);
        fmt.Println(up == nil, err);
        (up, err) = namedErr(true);
        fmt.Println(up == nil, err);
    });
    @try("global", [GoFunc("main.func29")] () => {
        show("global", global());
    });
    @try("gen", [GoFunc("main.func30")] () => {
        var (q, ok) = gen<nint>(5);
        fmt.Println(~@unsafe.Pointer.To<nint>(q), ok);
    });
    more();
}

} // end main_package
