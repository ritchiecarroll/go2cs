namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct quad /*[4]int32*/;

/*[4]*/ partial struct PS /*[]ж<array<nint>>*/;

/*[4]*/ partial struct NS /*[]array<nint>*/;

partial struct holder {
    public /*[4]*/ slice<ж<array<nint>>> S;
}

internal static partial void line(@string tag, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("line.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(tag, "PANIC");
        }
    }, ref ᒐ);
    fmt.Println(tag, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static slice<ж<array<nint>>> made() {
    return GoReflect.WithElemDims(slice<ж<array<nint>>>([default]), 4);
}

internal static void main() {
    var sl = GoReflect.WithElemDims(slice<ж<array<nint>>>([default]), 4);
    var slʗ1 = sl;
    line("c1 literal Elem().Elem()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => reflect.TypeOf(slʗ1.OrTypedNil(4L)).Elem().Elem().String());
    var slʗ2 = sl;
    line("c2 literal Elem().Elem().Len()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => reflect.TypeOf(slʗ2.OrTypedNil(4L)).Elem().Elem().Len());
    var slʗ3 = sl;
    line("c3 control: element TypeOf(sl[0])", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => reflect.TypeOf(slʗ3[0].OrTypedNil(4L)).Elem().Len());
    var live = GoReflect.WithElemDims(slice<ж<array<nint>>>([Ꮡ(new array<nint>(4))]), 4);
    var liveʗ1 = live;
    line("c5 control: live element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => reflect.TypeOf(liveʗ1.OrTypedNil(4L)).Elem().Elem().Len());
    var slʗ4 = sl;
    line("c6 ValueOf(sl).Index(0)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => reflect.ValueOf(slʗ4.OrTypedNil(4L)).Index(0).Type().Elem().Len());
    var mk = GoReflect.WithElemDims(new slice<ж<array<nint>>>(2), 4);
    var mkʗ1 = mk;
    line("c7 make Elem().Elem().Len()", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => reflect.TypeOf(mkʗ1.OrTypedNil(4L)).Elem().Elem().Len());
    var mkʗ2 = mk;
    line("c8 make Index(1)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => reflect.ValueOf(mkʗ2.OrTypedNil(4L)).Index(1).Type().Elem().Len());
    var nest = GoReflect.WithElemDims(slice<ж<array<array<nint>>>>([default]), 2, 3);
    var nestʗ1 = nest;
    line("c9 nested pointee", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => reflect.TypeOf(nestʗ1.OrTypedNil(2L, 3L)).Elem().Elem().Elem().Len());
    var pp = GoReflect.WithElemDims(slice<ж<ж<array<nint>>>>([default]), 4);
    var ppʗ1 = pp;
    line("c10 pointer to pointer", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => reflect.TypeOf(ppʗ1.OrTypedNil(4L)).Elem().Elem().Elem().Len());
    var ps = new PS(GoReflect.WithElemDims(new ж<array<nint>>[]{default}.slice(), 4));
    var psʗ1 = ps;
    line("c11 named slice PS{nil}", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => reflect.TypeOf(psʗ1).Elem().Elem().Len());
    var q = slice<ж<quad>>([default]);
    var qʗ1 = q;
    line("c12 control: named array", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => reflect.TypeOf(qʗ1).Elem().Elem().Len());
    var slʗ5 = sl;
    line("c13 resliced sl[:1]", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => reflect.TypeOf((GoReflect.WithElemDims(slʗ5[..1], 4)).OrTypedNil(4L)).Elem().Elem().Len());
    ref var h = ref heap<holder>(new holder(S: GoReflect.WithElemDims(slice<ж<array<nint>>>([default]), 4)), out var Ꮡh);
    var hʗ1 = h;
    line("c15 field value Index(0)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => reflect.ValueOf(hʗ1).Field(0).Index(0).Type().Elem().Len());
    var liveʗ2 = live;
    var slʗ6 = sl;
    line("c16 identity nil vs live", [GoFunc("main.func14")] () => AreEqual(reflect.TypeOf(slʗ6.OrTypedNil(4L)), reflect.TypeOf(liveʗ2.OrTypedNil(4L))));
    var slʗ7 = sl;
    line("c17 %T", [GoFunc("main.func15")] () => fmt.Sprintf("%T"u8, slʗ7.OrTypedNil(4L)));
    any e = sl.OrTypedNil(4L);
    var eʗ1 = e;
    line("c19 through any Index(0)", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => reflect.ValueOf(eʗ1).Index(0).Type().Elem().Len());
    slice<ж<array<nint>>> t = default;
    t = GoReflect.WithElemDims(slice<ж<array<nint>>>([default]), 4);
    var tʗ1 = t;
    line("c20 assigned literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => reflect.TypeOf(tʗ1.OrTypedNil(4L)).Elem().Elem().Len());
    line("c21 returned literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => reflect.TypeOf((made()).OrTypedNil(4L)).Elem().Elem().Len());
    var ns = new NS(GoReflect.WithElemDims(new array<nint>[]{new nint[]{}.array(4)}.slice(), 4));
    var nsʗ1 = ns;
    line("d1 control: named slice of arrays", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => reflect.TypeOf(nsʗ1).Elem().Len());
    line("d2 control: empty NS{}", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => reflect.TypeOf(new NS(GoReflect.WithElemDims(new array<nint>[]{}.slice(), 4))).Elem().Len());
    var ac = GoReflect.WithElemDims(new slice<ж<array<nint>>>(0, 4), 4);
    ac = append(ac, (ж<array<nint>>)(nil));
    var acʗ1 = ac;
    line("d5 append within capacity", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func21")] () => reflect.TypeOf(acʗ1.OrTypedNil(4L)).Elem().Elem().Len());
    var ap = append(GoReflect.WithElemDims(new array<nint>[]{}.slice(), 4), new nint[]{}.array(4));
    var apʗ1 = ap;
    line("d7 control: append [][4]int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func22")] () => reflect.TypeOf(apʗ1.OrTypedNil(4L)).Elem().Len());
}

} // end main_package
