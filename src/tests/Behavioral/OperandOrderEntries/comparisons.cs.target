namespace go;

using fmt = fmt_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct box {
    internal pt p;
    internal nint n;
    internal arr @in;
}

internal static void init() {
    ref var me = ref heap<map<@string, pt>>(out var Ꮡme);

    me = new map<@string, pt>{};
    ref var ma = ref heap<map<@string, arr>>(out var Ꮡma, 2L);

    ma = GoReflect.WithMapElemDims(new map<@string, arr>{}, 2);
    ref var mb = ref heap<map<@string, box>>(out var Ꮡmb);

    mb = new map<@string, box>{};
    @string k = "k";
    [GoFunc("init.0.func1")] void old() {
        k = "k";
        Ꮡme.ValueSlot = new map<@string, pt>{["k"] = new(1, 2), ["j"] = new(3, 4)};
        Ꮡma.ValueSlot = GoReflect.WithMapElemDims(new map<@string, arr>{["k"] = new nint[]{1, 2}.array()}, 2);
        Ꮡmb.ValueSlot = new map<@string, box>{["k"] = new(new pt(1, 2), 3, new arr(new nint[]{4, 5}.array()))};
    }
    [GoFunc("init.0.func2")] nint n() {
        Ꮡme.ValueSlot["k"] = new pt(11, 2);
        Ꮡma.ValueSlot["k"] = new arr(new nint[]{11, 2}.array());
        Ꮡmb.ValueSlot["k"] = new box(n: 11);
        k = "j";
        return 100;
    }
    var nʗ1 = n;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func3")] pt p() {
        nʗ1();
        return new pt(1, 2);
    }
    var nʗ2 = n;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func4")] arr a() {
        nʗ2();
        return new arr(new nint[]{1, 2}.array());
    }
    [GoFunc("init.0.func5")] pt id(pt q) => q;
    var oldʗ1 = old;
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func6")] void line(@string name, Func<slice<any>> f) {
        oldʗ1();
        fmt.Println(appendꓸꓸꓸ(slice<any>([name]), f()).ꓸꓸꓸ);
    }

    var pʗ1 = p;
    line("element == call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func7")] () => {
        var evalᴛ1 = pʗ1();
        var evalᴛ2 = Ꮡme.ValueSlot["k"];
        var evalᴛ3 = evalᴛ2 == evalᴛ1;
        var evalᴛ4 = pʗ1();
        return slice<any>([evalᴛ3, Ꮡme.ValueSlot["k"] != evalᴛ4]);
    });
    var pʗ2 = p;
    line("element != call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func8")] () => {
        var evalᴛ5 = pʗ2();
        return slice<any>([Ꮡme.ValueSlot["k"] != evalᴛ5]);
    });
    var aʗ1 = a;
    line("array element == call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func9")] () => {
        var evalᴛ6 = aʗ1();
        return slice<any>([Ꮡma.ValueSlot["k"] == evalᴛ6]);
    });
    var nʗ3 = n;
    line("element == literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func10")] () => {
        var evalᴛ7 = nʗ3();
        return slice<any>([Ꮡme.ValueSlot["k"] == new pt(evalᴛ7 - 99, 2)]);
    });
    var nʗ4 = n;
    line("array element == literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func11")] () => {
        var evalᴛ8 = nʗ4();
        return slice<any>([Ꮡma.ValueSlot["k"] == new arr(new nint[]{evalᴛ8 - 99, 2}.array())]);
    });
    var nʗ5 = n;
    line("array element != literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func12")] () => {
        var evalᴛ9 = nʗ5();
        return slice<any>([Ꮡma.ValueSlot["k"] != new arr(new nint[]{evalᴛ9 - 99, 2}.array())]);
    });
    var nʗ6 = n;
    line("keyed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func13")] () => {
        var evalᴛ10 = nʗ6();
        return slice<any>([Ꮡme.ValueSlot["k"] == new pt(b: 2, a: evalᴛ10 - 99)]);
    });
    var idʗ1 = id;
    var nʗ7 = n;
    line("call in a call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func14")] () => {
        var evalᴛ11 = nʗ7();
        var evalᴛ12 = idʗ1(new pt(evalᴛ11 - 99, 2));
        return slice<any>([Ꮡme.ValueSlot["k"] == evalᴛ12]);
    });
    var nʗ8 = n;
    line("nested literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func15")] () => {
        var evalᴛ13 = nʗ8();
        return slice<any>([Ꮡmb.ValueSlot["k"] == new box(new pt(evalᴛ13 - 99, 2), 3, new arr(new nint[]{4, 5}.array()))]);
    });
    var nʗ9 = n;
    line("field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func16")] () => {
        var evalᴛ14 = nʗ9();
        return slice<any>([Ꮡmb.ValueSlot["k"].p == new pt(evalᴛ14 - 99, 2)]);
    });
    var nʗ10 = n;
    line("array field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func17")] () => {
        var evalᴛ15 = nʗ10();
        return slice<any>([Ꮡmb.ValueSlot["k"].@in == new arr(new nint[]{evalᴛ15 - 96, 5}.array())]);
    });
    var pʗ3 = p;
    line("variable key", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func18")] () => {
        var evalᴛ16 = pʗ3();
        return slice<any>([Ꮡme.ValueSlot[k] == evalᴛ16]);
    });
    var nʗ11 = n;
    line("two elements", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func19")] () => {
        var evalᴛ17 = nʗ11();
        var evalᴛ18 = fmt.Sprint("k", evalᴛ17);
        return slice<any>([Ꮡme.ValueSlot["k"] == Ꮡme.ValueSlot[evalᴛ18[..1]]]);
    });
    var nʗ12 = n;
    line("literal on the left", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func20")] () => slice<any>([new pt(nʗ12() - 99, 2) == Ꮡme.ValueSlot["k"]]));
    var pʗ4 = p;
    line("call on the left", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func21")] () => slice<any>([pʗ4() == Ꮡme.ValueSlot["k"]]));
    var nʗ13 = n;
    line("a call after it", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func22")] () => slice<any>([Ꮡme.ValueSlot["k"] == new pt(1, 2), nʗ13(), Ꮡme.ValueSlot["k"] == new pt(1, 2)]));
    var aʗ2 = a;
    var nʗ14 = n;
    var pʗ5 = p;
    line("calls in and after it", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func23")] () => {
        var evalᴛ19 = pʗ5();
        var evalᴛ20 = Ꮡme.ValueSlot["k"];
        var evalᴛ21 = evalᴛ20 == evalᴛ19;
        var evalᴛ22 = nʗ14();
        var evalᴛ23 = aʗ2();
        return slice<any>([evalᴛ21, evalᴛ22, Ꮡma.ValueSlot["k"] == evalᴛ23, k]);
    });
    var nʗ15 = n;
    var pʗ6 = p;
    line("literal of reads", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func24")] () => {
        var evalᴛ24 = pʗ6();
        return slice<any>([new pt(x, Ꮡme.ValueSlot["k"].a) == evalᴛ24, nʗ15(), new pt(len(k), Ꮡme.ValueSlot["k"].a) == new pt(1, 11)]);
    });
    var nʗ16 = n;
    line("both elements then a call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func25")] () => slice<any>([Ꮡme.ValueSlot["k"] == Ꮡme.ValueSlot["j"], Ꮡma.ValueSlot["k"] == Ꮡma.ValueSlot["k"], nʗ16()]));
    var nʗ17 = n;
    var pʗ7 = p;
    line("in an &&", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func26")] () => slice<any>([Ꮡme.ValueSlot["k"] == new pt(1, 2) && nʗ17() > 0, ((pʗ7()) is var evalᴛ25 && Ꮡme.ValueSlot["k"] == evalᴛ25) || k == "j"u8]));
    var nʗ18 = n;
    line("element of an element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("init.0.func27")] () => {
        var evalᴛ26 = nʗ18();
        var evalᴛ27 = Ꮡme.ValueSlot["k"].a == evalᴛ26 - 99;
        var evalᴛ28 = nʗ18();
        return slice<any>([evalᴛ27, Ꮡma.ValueSlot["k"][0] == evalᴛ28 - 89]);
    });
    old();
    var evalᴛ29 = p();
    if (me["k"] == evalᴛ29) {
        fmt.Println("if: equal");
    } else {
        old();
        var evalᴛ30 = p();
        if (me["k"] != evalᴛ30) {
            fmt.Println("else if: differs");
        }
    }
    old();
    var evalᴛ31 = p();
    var v = me["k"] == evalᴛ31;
    old();
    var evalᴛ32 = a();
    bool w = ma["k"] == evalᴛ32;
    old();
    var evalᴛ33 = p();
    var (s, t) = (me["k"] == evalᴛ33, me["k"]);
    fmt.Println(v, w, s, t);
}

} // end main_package
