namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static (@unsafe.Pointer, error) two() { return (default, default); }

internal static void give(ref @unsafe.Pointer up, @unsafe.Pointer v) { up = v; }

internal static (@unsafe.Pointer a, @unsafe.Pointer b) namedMany() { @unsafe.Pointer a = default; @unsafe.Pointer b = default; GoFrame ᒐ = default; try {
    defer([GoFunc("namedMany.func1")] () => {
        (a, b) = (b, a);
    }, ref ᒐ);
    give(ref a, @unsafe.Pointer.FromPinnedBox(Ꮡn));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return (a, b); }

internal static partial @unsafe.Pointer /*up*/ namedPlain(bool set) {
    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);

    [GoFunc("namedPlain.func1")] bool f() => Ꮡup.ValueSlot == nil;
    var p = Ꮡup;
    if (set) {
        @unsafe.Pointer.StoreWord(p, @unsafe.Pointer.FromPinnedBox(Ꮡn));
    }
    fmt.Println("namedPlain", f());
    return up;
}

internal static void deferArg() { GoFrame ᒐ = default; try {
    ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
    var p = Ꮡup;
    var pʗ1 = p;
    defer([GoFunc("deferArg.func1")] (@unsafe.Pointer q) => {
        fmt.Println("deferArg", q == nil, Ꮡup.ValueSlot == nil, @unsafe.Pointer.LoadWord(pʗ1) == nil);
    }, Ꮡup.ValueSlot, ref ᒐ);
    up = @unsafe.Pointer.FromPinnedBox(Ꮡn);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct node {
    internal @unsafe.Pointer next;
    internal nint v;
}

internal static partial @unsafe.Pointer nextOf(this node d) {
    ref var up = ref heap<@unsafe.Pointer>(d.next, out var Ꮡup);
    var p = Ꮡup;
    [GoFunc("node.nextOf.func1")] @unsafe.Pointer f() => Ꮡup.ValueSlot;
    _ = p;
    return f();
}

internal static void more() {
    @try("tuple", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func1")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        ref var err = ref heap<error>(out var Ꮡerr);
        var p = Ꮡup;
        [GoFunc("more.func1.1")] void f() {
            (Ꮡup.ValueSlot, Ꮡerr.ValueSlot) = two();
        }
        f();
        fmt.Println("tuple", Ꮡup.ValueSlot == nil, @unsafe.Pointer.LoadWord(p) == nil, Ꮡerr.ValueSlot);
    });
    @try("comma ok", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func2")] () => {
        var m = new map<@string, @unsafe.Pointer>{["a"] = default, ["b"] = @unsafe.Pointer.FromPinnedBox(Ꮡn)};
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        bool ok = default;
        var p = Ꮡup;
        var mʗ1 = m;
        [GoFunc("more.func2.1")] void f(@string k) {
            (Ꮡup.ValueSlot, ok) = mʗ1[k, ꟷ];
        }
        f("b");
        fmt.Println("comma ok", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(p)), ok);
        f("a");
        fmt.Println("comma ok", @unsafe.Pointer.LoadWord(p) == nil, ok);
        f("c");
        fmt.Println("comma ok", @unsafe.Pointer.LoadWord(p) == nil, ok);
    });
    @try("range", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func3")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        var pʗ1 = p;
        [GoFunc("more.func3.1")] void f() {
            foreach (var (_, vᴛ1) in range(slice<@unsafe.Pointer>([@unsafe.Pointer.FromPinnedBox(Ꮡn), default]))) {
                Ꮡup.ValueSlot = vᴛ1;

                fmt.Println("range", Ꮡup.ValueSlot == nil, @unsafe.Pointer.LoadWord(pʗ1) == nil);
            }
        }
        f();
    });
    @try("select", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func4")] () => {
        var c = new channel<@unsafe.Pointer>(1);
        c.ᐸꟷ(default);
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        var cʗ1 = c;
        var pʗ2 = p;
        [GoFunc("more.func4.1")] void f() {
            var cᴛ1 = cʗ1;
            switch (select(ᐸꟷ(cᴛ1, ꓸꓸꓸ))) {
            case 0 when cᴛ1.ꟷᐳ(out Ꮡup.ValueSlot): {
                fmt.Println("select", Ꮡup.ValueSlot == nil, @unsafe.Pointer.LoadWord(pʗ2) == nil);
                break;
            }}
        }
        f();
    });
    @try("params", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func5")] () => {
        [GoFunc("more.func5.1")] Func<bool> f(@unsafe.Pointer upʗp) {
            ref var up = ref heap(upʗp, out var Ꮡup);
            give(ref (Ꮡup).DerefOrNull(), up);
            return [GoFunc("more.func5.1.1")] () => Ꮡup.ValueSlot == nil;
        }
        fmt.Println("params", f(nil)(), f(@unsafe.Pointer.FromPinnedBox(Ꮡn))());
    });
    @try("list", [GoFunc("more.func6")] () => {
        ref var a = ref heap<node>(new node(v: 1), out var Ꮡa);
        var b = new node(next: @unsafe.Pointer.FromPinnedBox(Ꮡa), v: 2);
        var evalᴛ1 = b.nextOf();
        var evalᴛ2 = a.nextOf();
        fmt.Println("list", (@unsafe.Pointer.To<node>(evalᴛ1)).Value.v, evalᴛ2 == nil);
    });
    @try("append", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func7")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("more.func7.1")] slice<@unsafe.Pointer> f() => append(slice<@unsafe.Pointer>([Ꮡup.ValueSlot]), Ꮡup.ValueSlot);
        fmt.Println("append", len(f()), f()[1] == nil, @unsafe.Pointer.LoadWord(p) == nil);
    });
    @try("literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func8")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("more.func8.1")] node f() => new node(Ꮡup.ValueSlot, 3);
        fmt.Println("literal", f().next == nil, f() == new node(@unsafe.Pointer.LoadWord(p), 3));
    });
    @try("print", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func9")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("more.func9.1")] @string f() => fmt.Sprintf("%v %p %T"u8, @unsafe.Pointer.OrTypedNil(Ꮡup.ValueSlot), @unsafe.Pointer.OrTypedNil(Ꮡup.ValueSlot), @unsafe.Pointer.OrTypedNil(Ꮡup.ValueSlot));
        fmt.Println("print", f(), @unsafe.Pointer.LoadWord(p) == nil);
    });
    @try("cas", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func10")] () => {
        ref var up = ref heap<@unsafe.Pointer>(out var Ꮡup);
        var p = Ꮡup;
        [GoFunc("more.func10.1")] bool f(@unsafe.Pointer old, @unsafe.Pointer @new) {
            if (Ꮡup.ValueSlot == old) {
                Ꮡup.ValueSlot = @new;
                return true;
            }
            return false;
        }
        fmt.Println("cas", f(nil, @unsafe.Pointer.FromPinnedBox(Ꮡn)), f(nil, nil), f(@unsafe.Pointer.LoadWord(p), nil), @unsafe.Pointer.LoadWord(p) == nil);
    });
    @try("many", [GoFunc("more.func11")] () => {
        var (a, b) = namedMany();
        fmt.Println("many", a == nil, b == nil);
        fmt.Println(namedPlain(false) == nil, namedPlain(true) == nil);
        deferArg();
    });
    @try("package", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("more.func12")] () => { GoFrame ᒐ = default; try {
        var p = Ꮡgup;
        [GoFunc("more.func12.1")] void f() {
            gup = @unsafe.Pointer.FromPinnedBox(Ꮡn);
        }
        defer([GoFunc("more.func12.2")] () => {
            gup = default;
        }, ref ᒐ);
        f();
        fmt.Println("package", ~@unsafe.Pointer.To<nint>(@unsafe.Pointer.LoadWord(p)));
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
}

} // end main_package
