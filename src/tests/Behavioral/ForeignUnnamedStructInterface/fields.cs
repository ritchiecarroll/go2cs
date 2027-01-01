namespace go;

using fmt = fmt_package;
using lib = ForeignUnnamedStructInterface.lib_package;
using ForeignUnnamedStructInterface;

partial class main_package {

internal static void bump(ref nint p) { p += 10; }

internal static void inc(ж<lib.Box> Ꮡb) {
    ref var b = ref Ꮡb.DerefOrNull();

    b.N++;
}

internal static partial void fields() {
    foreach (var (_, vᴛ1) in range(lib.Cases)) {
        ref var tc = ref heap(new ForeignUnnamedStructInterface.lib_package.Casesᴛ1(), out var Ꮡtc);
        tc = vᴛ1.ΔClone();

        tc.Box.Add(1);
        inc(Ꮡtc.of(ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox));
        bump(ref tc.Box.N);
        bump(ref tc.Arr[1]);
        var get = Ꮡtc.of(ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox).Get;
        tc.Box.Add(1);
        var evalᴛ1 = tc.Box.Get();
        var evalᴛ2 = get();
        fmt.Println("range", evalᴛ1, tc.Text, tc.Arr.Clone(), evalᴛ2);
    }
    fmt.Println("the cases stay", lib.Cases[0].Box.Get());

    ref var c = ref heap<ForeignUnnamedStructInterface.lib_package.Casesᴛ1>(lib.Cases[1].ΔClone(), out var Ꮡc);
    c.Box.Add(5);
    var p = Ꮡc;
    p.of(ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox).Add(1);
    inc(p.of(ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox));
    lib.Cases[1].Box.Add(3);
    inc(Ꮡ(lib.Cases, 1).of(ForeignUnnamedStructInterface.lib_package.Casesᴛ1.ᏑBox));
    fmt.Println("copy and element", c.Box.N, lib.Cases[1].Box.N);

    lib.One.Box.Add(2);
    var one = lib.One;
    one.Box.Add(1);
    fmt.Println("package variable", lib.One.Box.N, one.Box.N);

    var h = lib.NewHeld();
    ref var part = ref heap<ForeignUnnamedStructInterface.lib_package.Held_Part>(h.Part, out var Ꮡpart);
    part.In.Add(1);
    inc(Ꮡpart.of(ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn));
    h.ᏑPart.of(ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn).Add(10);
    inc(h.ᏑPart.of(ForeignUnnamedStructInterface.lib_package.Held_Part.ᏑIn));
    h.Ptr.of(ForeignUnnamedStructInterface.lib_package.Held_Ptr.ᏑIn).Add(1);
    inc(h.Ptr.of(ForeignUnnamedStructInterface.lib_package.Held_Ptr.ᏑIn));
    var q = h.Ptr;
    q.of(ForeignUnnamedStructInterface.lib_package.Held_Ptr.ᏑIn).Add(1);
    func([GoFunc("fields.func1")] () => {
        Ꮡpart.Value.In.Add(100);
    })();
    fmt.Println("fields", part.In.N, h.Part.In.N, (~h.Ptr).In.N, (~q).In.N);
}

} // end main_package
