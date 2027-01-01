namespace go;

using fmt = fmt_package;
using lib = ForeignUnnamedStructInterface.lib_package;
using ForeignUnnamedStructInterface;

partial class main_package {

internal static partial void hidden() {
    ref var c = ref heap<ForeignUnnamedStructInterface.lib_package.Casesᴛ1>(lib.Cases[0].ΔClone(), out var Ꮡc);
    var ForeignUnnamedStructInterface = Ꮡc.of(global::go.ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox);
    ForeignUnnamedStructInterface.Add(1);
    inc(Ꮡc.of(global::go.ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox));
    var (second, all) = (Ꮡc.at(global::go.ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑArr, 1), Ꮡc.of(global::go.ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑArr));
    second.Value = 7;
    all.Value[0] = 8;
    fmt.Println("hidden by its own variable", ForeignUnnamedStructInterface.N, c.Box.N, c.Arr, lib.Cases[0].Arr);

    var h = lib.NewHeld();
    hiddenByParameter(3, h);
    foreach (var ForeignUnnamedStructInterfaceΔ1 in range(2)) {
        h.ᏑPart.of(global::go.ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn).Add(ForeignUnnamedStructInterfaceΔ1);
        inc(h.Ptr.of(global::go.ForeignUnnamedStructInterface.lib_package.Held_Ptr.ᏑIn));
    }
    var hʗ1 = h;
    [GoFunc("hidden.func1")] void add(nint ForeignUnnamedStructInterfaceΔ2) {
        hʗ1.Ptr.of(global::go.ForeignUnnamedStructInterface.lib_package.Held_Ptr.ᏑIn).Add(ForeignUnnamedStructInterfaceΔ2);
    }
    add(4);
    fmt.Println("hidden by a loop's and a func literal's", h.Part.In.N, (~h.Ptr).In.N);
}

internal static partial void hiddenByParameter(nint ForeignUnnamedStructInterface, ж<lib.Held> Ꮡh) { GoFrame ᒐ = default; try {
    ref var h = ref Ꮡh.DerefOrNull();

    ref var part = ref heap<ForeignUnnamedStructInterface.lib_package.Held_Part>(h.Part, out var Ꮡpart);
    var p = Ꮡpart.of(global::go.ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn);
    p.Add(ForeignUnnamedStructInterface);
    var get = Ꮡh.ᏑPart.of(global::go.ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn).Get;
    defer(Ꮡh.ᏑPart.of(global::go.ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn).Add, ForeignUnnamedStructInterface, ref ᒐ);
    var evalᴛ1 = get();
    fmt.Println("hidden by a parameter", part.In.N, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
