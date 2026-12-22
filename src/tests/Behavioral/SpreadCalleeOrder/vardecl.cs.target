namespace go;

using fmt = fmt_package;
using strings = strings_package;

partial class main_package {

internal static slice<@string> vtrace;

internal static void vnote(@string s) { vtrace = append(vtrace, s); }

internal static (nint, @string, error) vthree() {
    vnote("three");
    return (1, "a", fmt.Errorf("e"u8));
}

internal static partial (nint, @string) vfirst(nint n, @string s, error err) {
    vnote("first");
    return (n + 1, s + err.Error());
}

internal static (@string, nint) vtwo(nint n, @string s) {
    vnote("two");
    return (fmt.Sprint(s, n), n);
}

internal static @string vone(nint n, @string s) { return fmt.Sprint(n, s); }

partial struct vmaker {
    internal @string tag;
}

internal static (@string, nint) two(this vmaker m, nint n, @string s) { return (m.tag + s, n); }

internal static vmaker vmake(@string tag) {
    vnote("make"u8 + tag);
    return new vmaker(tag);
}

internal static (nint, @string) vtext(@string s) { return (len(s), s); }

internal static partial (nint, @string) vcall(Func<@string, @string> f, nint n) { return (n, f("x") + f("")); }

internal static @string vr;
internal static nint vn;
internal static void initᴛvr() {
    var (ᴛ1, ᴛ2, ᴛ3) = vthree();

    var (ᴛ4, ᴛ5) = vfirst(ᴛ1, ᴛ2, ᴛ3);
    var tupleᴛ12ʗ = vtwo(ᴛ4, ᴛ5);
    vr = tupleᴛ12ʗ.Item1;
    vn = tupleᴛ12ʗ.Item2;
}

internal static nint vonly;
internal static void initᴛvonly() {
    var (ᴛ6, ᴛ7, ᴛ8) = vthree();

    var (ᴛ9, ᴛ10) = vfirst(ᴛ6, ᴛ7, ᴛ8);
    vonly = vtwo(ᴛ9, ᴛ10).Item2;
}

internal static @string vm1;
internal static nint vm2;
internal static void initᴛvm1() {
    var evalᴛ1 = vmake("m");
    var (ᴛ11, ᴛ12, ᴛ13) = vthree();

    var (ᴛ14, ᴛ15) = vfirst(ᴛ11, ᴛ12, ᴛ13);
    var tupleᴛ13ʗ = evalᴛ1.two(ᴛ14, ᴛ15);
    vm1 = tupleᴛ13ʗ.Item1;
    vm2 = tupleᴛ13ʗ.Item2;
}

internal static readonly ж<@string> Ꮡvaddressed = new StaticBox<@string>(default(@string));
internal static ref @string vaddressed => ref ((StaticBox<@string>)Ꮡvaddressed).ValueSlot;
internal static nint vplain;
internal static void initᴛvaddressed() {
    var (ᴛ16, ᴛ17, ᴛ18) = vthree();

    var (ᴛ19, ᴛ20) = vfirst(ᴛ16, ᴛ17, ᴛ18);
    var tupleᴛ14ʗ = vtwo(ᴛ19, ᴛ20);
    vaddressed = tupleᴛ14ʗ.Item1;
    vplain = tupleᴛ14ʗ.Item2;
}

internal static @string vg1;
internal static nint vg2;
internal static void initᴛvg1() {
    var (ᴛ21, ᴛ22, ᴛ23) = vthree();

    var (ᴛ24, ᴛ25) = vfirst(ᴛ21, ᴛ22, ᴛ23);
    var tupleᴛ15ʗ = vtwo(ᴛ24, ᴛ25);
    vg1 = tupleᴛ15ʗ.Item1;
    vg2 = tupleᴛ15ʗ.Item2;
}
internal static @string vg3 = "g3";

internal static @string vlr;
internal static nint vln;
internal static void initᴛvlr() {
    var (ᴛ26, ᴛ27, ᴛ28) = vlate();

    var (ᴛ29, ᴛ30) = vfirst(ᴛ26, ᴛ27, ᴛ28);
    var tupleᴛ16ʗ = vtwo(ᴛ29, ᴛ30);
    vlr = tupleᴛ16ʗ.Item1;
    vln = tupleᴛ16ʗ.Item2;
}

internal static @string vlm1;
internal static nint vlm2;
internal static void initᴛvlm1() {
    var evalᴛ2 = vmake("l");
    var (ᴛ31, ᴛ32, ᴛ33) = vlate();

    var (ᴛ34, ᴛ35) = vfirst(ᴛ31, ᴛ32, ᴛ33);
    var tupleᴛ17ʗ = evalᴛ2.two(ᴛ34, ᴛ35);
    vlm1 = tupleᴛ17ʗ.Item1;
    vlm2 = tupleᴛ17ʗ.Item2;
}

internal static @string vlt1;
internal static nint vlt2;
internal static void initᴛvlt1() {
    var (ᴛ36, ᴛ37) = vtext(fmt.Sprint(vlater) + """
line one
	line two
line three
"""u8.Raw());
    var tupleᴛ18ʗ = vtwo(ᴛ36, ᴛ37);
    vlt1 = tupleᴛ18ʗ.Item1;
    vlt2 = tupleᴛ18ʗ.Item2;
}

internal static @string vlone;
internal static void initᴛvlone() {
    var (ᴛ38, ᴛ39) = vtext(fmt.Sprint(vlater) + """
line one
	line two
line three
"""u8.Raw());
    vlone = vone(ᴛ38, ᴛ39);
}

internal static @string vlfunc;
internal static void initᴛvlfunc() {
    var (ᴛ40, ᴛ41) = vcall([GoFunc("init.func3")] (@string s) => {
        if (s == ""u8) {
            return "empty";
        }
        return s + s;
    }, vlater);
    vlfunc = vone(ᴛ40, ᴛ41);
}

internal static (nint, @string, error) vlate() {
    vnote("late");
    var evalᴛ1 = fmt.Errorf("f"u8);
    return (vlater, "b", evalᴛ1);
}

internal static nint vlater = 40;

internal static void vflush(@string label) {
    fmt.Printf("%s: %s\n"u8, label, strings.Join(vtrace, ","));
    vtrace = default;
}

internal static void varDeclarations(nint k) {
    vflush("var package level");
    fmt.Println(vr, vn, vonly, vm1, vm2, vplain, vg1, vg2, vg3);
    var p = Ꮡvaddressed;
    p.Value += "?"u8;
    fmt.Println(vaddressed);
    fmt.Println(vlr, vln, vlm1, vlm2, vlfunc);
    fmt.Printf("%q %d %q\n"u8, vlt1, vlt2, vlone);

    var (ᴛ42, ᴛ43, ᴛ44) = vthree();

    var (ᴛ45, ᴛ46) = vfirst(ᴛ42, ᴛ43, ᴛ44);
    var (a, b) = vtwo(ᴛ45, ᴛ46);
    var evalᴛ1 = vmake("n");

    var (ᴛ47, ᴛ48, ᴛ49) = vthree();

    var (ᴛ50, ᴛ51) = vfirst(ᴛ47, ᴛ48, ᴛ49);
    var (_, c) = evalᴛ1.two(ᴛ50, ᴛ51);

    var (ᴛ52, ᴛ53, ᴛ54) = vthree();

    var (ᴛ55, ᴛ56) = vfirst(ᴛ52, ᴛ53, ᴛ54);
    var (dᴛ1, eᴛ1) = vtwo(ᴛ55, ᴛ56);
    ref var d = ref heap<@string>(out var Ꮡd);
    d = dᴛ1;
    nint e = eᴛ1;

    var (f, g) = vcall([GoFunc("varDeclarations.func1")] (@string s) => fmt.Sprint(s, k), k);
    var pd = Ꮡd;
    pd.Value += "!"u8;
    fmt.Println(a, b, c, d, e, f, g);
    vflush("var in a function");

    for (nint i = 0; i < 2; i++) {

        var (ᴛ57, ᴛ58, ᴛ59) = vthree();

        var (ᴛ60, ᴛ61) = vfirst(ᴛ57, ᴛ58, ᴛ59);
        var (aΔ1, bΔ1) = vtwo(ᴛ60, ᴛ61);
        fmt.Println(i, aΔ1, bΔ1);
    }

    [GoFunc("varDeclarations.func2")] @string lit() {
        var evalᴛ2 = fmt.Errorf("h"u8);

        var (ᴛ62, ᴛ63) = vfirst(k, "lit", evalᴛ2);
        var (aΔ2, _) = vtwo(ᴛ62, ᴛ63);
        return aΔ2;
    }

    fmt.Println(lit());

    var (ᴛ64, ᴛ65, ᴛ66) = vthree();

    var (ᴛ67, ᴛ68) = vfirst(ᴛ64, ᴛ65, ᴛ66);
    var (aΔ3, bΔ2) = vtwo(ᴛ67, ᴛ68); if (bΔ2 > 0) {

        var (ᴛ69, ᴛ70, ᴛ71) = vthree();

        var (ᴛ72, ᴛ73) = vfirst(ᴛ69, ᴛ70, ᴛ71);
        var (h, j) = vtwo(ᴛ72, ᴛ73);
        fmt.Println(aΔ3, h, j);
    }

    switch (ᐧ) {
    case {} when k is > 0: {

        var (ᴛ74, ᴛ75, ᴛ76) = vthree();

        var (ᴛ77, ᴛ78) = vfirst(ᴛ74, ᴛ75, ᴛ76);
        var (h, j) = vtwo(ᴛ77, ᴛ78);
        fmt.Println(h, j);
        break;
    }}

    vflush("var in nested blocks");
}

} // end main_package
