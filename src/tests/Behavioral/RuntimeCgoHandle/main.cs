namespace go;

using errors = errors_package;
using fmt = fmt_package;
using Δruntime = runtime_package;
using cgo = go.runtime.cgo_package;
using Δsync = sync_package;
using @unsafe = unsafe_package;
using go.runtime;

partial class main_package {

partial struct point {
    internal nint x, y;
}

partial interface valuer {
    any Value();
}

partial struct owner {
    /*embed*/ public go.runtime.cgo_package.Handle Handle;
    internal @string name;
}

internal static any callback(@unsafe.Pointer context) {
    return (@unsafe.Pointer.To<cgo.Handle>(context)).Value.Value();
}

internal static any number(uintptr h) { return ((cgo.Handle)h).Value(); }

internal static partial void attempt(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("attempt.func1")] () => {
        fmt.Println(name, "->", recover());
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object textˢ = (@string)"text"u8;

internal static partial void main() {
    var p = Ꮡ(new point(1, 2));
    ref var h = ref heap<cgo.Handle>(cgo.NewHandle(p.OrTypedNil()), out var Ꮡh);
    fmt.Println(h != 0, AreEqual(h.Value(), ((any)p.OrTypedNil())), number((uintptr)h)._<ж<point>>().y);

    h.Value()._<ж<point>>().x = 7;
    var evalᴛ1 = callback(@unsafe.Pointer.FromBox(Ꮡh));
    fmt.Println(p.Value, evalᴛ1._<ж<point>>().x);

    foreach (var (_, vΔ1) in range(slice<any>([textˢ, (nint)42, 1.5D, slice<nint>([1, 2]), new map<@string, nint>{["a"] = 1}, errors.New("boom"), default, new point(3, 4), array<bool>([true, false])]))) {
        var hΔ1 = cgo.NewHandle(vΔ1);
        fmt.Printf("%v %T\n"u8, hΔ1.Value(), hΔ1.Value());
        hΔ1.Delete();
    }

    var f = cgo.NewHandle([GoFunc("main.func1")] nint (nint n) => n * 2);
    fmt.Println(f.Value()._ᶠ<Func<nint, nint>>()(21));

    var (a, b) = (cgo.NewHandle(p.OrTypedNil()), cgo.NewHandle(p.OrTypedNil()));
    fmt.Println(a == b, b - a, AreEqual(a.Value(), b.Value()));
    a.Delete();
    fmt.Println(AreEqual(b.Value(), ((any)p.OrTypedNil())));

    attempt("deleted value", [GoFunc("main.func2")] () => {
        a.Value();
    });
    attempt("deleted twice", [GoFunc("main.func3")] () => {
        a.Delete();
    });
    attempt("zero", [GoFunc("main.func4")] () => {
        ((cgo.Handle)0).Value();
    });
    attempt("zero delete", [GoFunc("main.func5")] () => {
        cgo.Handle z = default;
        z.Delete();
    });

    var o = new owner(cgo.NewHandle("owned"), "o");
    valuer v = o;
    var value = ((Func<cgo.Handle, any>)(global::go.runtime.cgoᴛHandle.Value));
    
    var oʗ1 = o;
    var bound = [GoWrapper("Handle.Value-fm", "runtime/cgo")] () => oʗ1.Handle.Value();
    fmt.Println(v.Value(), value(o.Handle), bound(), o.name);

    var byHandle = new map<cgo.Handle, @string>{[b] = "b", [o.Handle] = "o"};
    fmt.Println(byHandle[b], byHandle[o.Handle], len(byHandle));
    fmt.Printf("%T %d\n"u8, h, /* unsafe.Sizeof(h) */ (uintptr)8 / /* unsafe.Sizeof(uintptr(0)) */ (uintptr)8);

    ref var wait = ref heap(new Δsync.WaitGroup(), out var Ꮡwait);
    var sums = new slice<nint>(8);

    foreach (var i in range(len(sums))) {
        Ꮡwait.Add(1);
        var sumsʗ1 = sums;
        goǃ([GoFunc("main.func6")] () => { GoFrame ᒐ = default; try {
            defer(Ꮡwait.Done, ref ᒐ);
            foreach (var n in range(100)) {
                var hΔ2 = cgo.NewHandle(n);
                Δruntime.Gosched();
                var evalᴛ2 = hΔ2.Value();
                sumsʗ1[i] += evalᴛ2._<nint>();
                hΔ2.Delete();
            }
        } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    }

    Ꮡwait.Wait();
    fmt.Println(sums);
}

} // end main_package
