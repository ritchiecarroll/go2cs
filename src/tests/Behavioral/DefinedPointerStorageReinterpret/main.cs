namespace go;

using fmt = fmt_package;
using Δos = os_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct PT /*ж<nint>*/;

internal static void arm(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("arm.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic");
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Println(name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    @string shape = Δos.Getenv("DEFINED_PTR_CHILD"); if (shape != ""u8) {
        finalizerChild(shape);
        return;
    }

    ref var n = ref heap<nint>(out var Ꮡn);
    n = 7;
    ref var m = ref heap<nint>(out var Ꮡm);
    m = 8;
    ref var pt = ref heap<PT>(out var Ꮡpt);

    pt = Ꮡn;
    ref var ip = ref heap<ж<nint>>(out var Ꮡip);

    ip = Ꮡn;

    arm("direct read", [GoFunc("main.func1")] () => fmt.Sprint((~Ꮡpt.Reinterpret<PT, ж<nint>>()).Value));
    arm("unsafe read", [GoFunc("main.func2")] () => fmt.Sprint((~Ꮡpt.Reinterpret<PT, ж<nint>>()).Value));
    arm("stored read", [GoFunc("main.func3")] () => {
        var q = Ꮡpt.Reinterpret<PT, ж<nint>>();
        return fmt.Sprint((q.ValueSlot).Value);
    });
    arm("direct write", [GoFunc("main.func4")] () => {
        global::go.golib.HeaderStore.StoreSlot(Ꮡpt.Reinterpret<PT, ж<nint>>(), Ꮡm);
        nint r = Ꮡpt.ValueSlot.Value;
        Ꮡpt.ValueSlot = Ꮡn;
        return fmt.Sprint(r);
    });
    arm("stored write", [GoFunc("main.func5")] () => {
        var q = Ꮡpt.Reinterpret<PT, ж<nint>>();
        global::go.golib.HeaderStore.StoreSlot(q, Ꮡm);
        nint r = Ꮡpt.ValueSlot.Value;
        Ꮡpt.ValueSlot = Ꮡn;
        return fmt.Sprint(r);
    });
    arm("reverse read", [GoFunc("main.func6")] () => fmt.Sprint((~Ꮡip.Reinterpret<ж<nint>, PT>()).Value));
    arm("reverse write", [GoFunc("main.func7")] () => {
        (Ꮡip.Reinterpret<ж<nint>, PT>()).ValueSlot = Ꮡm;
        nint r = Ꮡip.ValueSlot.Value;
        Ꮡip.ValueSlot = Ꮡn;
        return fmt.Sprint(r);
    });
    arm("alias seen", [GoFunc("main.func8")] () => {
        var q = Ꮡpt.Reinterpret<PT, ж<nint>>();
        Ꮡpt.ValueSlot = Ꮡm;
        nint r = (q.ValueSlot).Value;
        Ꮡpt.ValueSlot = Ꮡn;
        return fmt.Sprint(r);
    });

    finalizerArm();
    nilArm();
    equalityArm();
    assertArm();
    reflectArm();
    holderArm();
    layoutArm();
    genericArm();
    collectArm();
    childArm("nil");
    childArm("twice");
}

} // end main_package
