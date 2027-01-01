namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;

partial class main_package {

public partial struct quad /*[4]nint*/;

partial struct M /*[2]quad*/;

partial struct pair<T> /*[2]T*/;

partial struct route {
    internal @string name;
    internal Func<reflect.Type> t;
}

internal static partial @string /*s*/ cell(Func<@string> f) { @string s = default; GoFrame ᒐ = default; try {
    defer([GoFunc("cell.func1")] () => {
        var r = recover(); if (r != nil) {
            s = "PANIC";
        }
    }, ref ᒐ);
    s = f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } return s; }

internal static partial @string elemLen(reflect.Type t) {
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Array || ᴛ == reflect.Slice || ᴛ == reflect.Pointer || ᴛ == reflect.Chan || ᴛ == reflect.Map: {
        var e = t.Elem();
        if (e.Kind() == reflect.Array) {
            return fmt.Sprint(e.Len());
        }
        if (e.Kind() == reflect.Array || e.Kind() == reflect.Slice) {
            return "-";
        }
        return "-";
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        return fmt.Sprint(t.Field(0).Type.Len());
    }
    case var ᴛ when ᴛ == reflect.Func: {
        var e = t.In(0).Elem();
        return fmt.Sprint(e.Len());
    }}

    return "-";
}

internal static partial @string deep(reflect.Type t) {
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Array: {
        if (t.Elem().Kind() == reflect.Array && t.Elem().Elem().Kind() == reflect.Array) {
            return fmt.Sprint(t.Elem().Elem().Len());
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Slice || ᴛ == reflect.Pointer || ᴛ == reflect.Chan: {
        if (t.Elem().Kind() == reflect.Slice || t.Elem().Kind() == reflect.Array && t.Elem().Elem().Kind() == reflect.Array) {
            return fmt.Sprint(t.Elem().Elem().Len());
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Map: {
        if (t.Key().Kind() == reflect.Array) {
            return fmt.Sprint(t.Key().Elem().Len());
        }
        break;
    }
    case var ᴛ when ᴛ == reflect.Struct: {
        return fmt.Sprint(t.Field(0).Type.Elem().Len());
    }}

    return "-";
}

internal static partial void show(@string shape, slice<route> rs) {
    var @base = rs[0].t();
    foreach (var (_, r) in range(rs)) {
        var t = r.t();
        fmt.Printf("%-16s %-9s"u8, shape, r.name);
        var tʗ1 = t;
        fmt.Printf(" str=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func1")] () => tʗ1.String()));
        var tʗ2 = t;
        fmt.Printf(" size=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func2")] () => fmt.Sprint(tʗ2.Size())));
        var tʗ3 = t;
        fmt.Printf(" align=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func3")] () => fmt.Sprint(tʗ3.Align())));
        var tʗ4 = t;
        fmt.Printf(" len=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func4")] () => {
            if (tʗ4.Kind() == reflect.Array) {
                return fmt.Sprint(tʗ4.Len());
            }
            return "-";
        }));
        var tʗ5 = t;
        fmt.Printf(" elen=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func5")] () => elemLen(tʗ5)));
        var tʗ6 = t;
        fmt.Printf(" deep=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func6")] () => deep(tʗ6)));
        var tʗ7 = t;
        fmt.Printf(" cmp=%s"u8, cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("show.func7")] () => fmt.Sprint(tʗ7.Comparable())));
        var tʗ8 = t;
        fmt.Printf(" zero=%s"u8, cell([GoFunc("show.func8")] () => fmt.Sprint(reflect.DeepEqual(reflect.Zero(tʗ8).Interface(), reflect.New(tʗ8).Elem().Interface()))));
        var baseʗ1 = @base;
        var tʗ9 = t;
        fmt.Printf(" eq=%s\n"u8, cell([GoFunc("show.func9")] () => fmt.Sprint(AreEqual(tʗ9, baseʗ1))));
    }
}

internal partial struct main_type /*dyn*/ {
    public array<quad> F = new(2);
}

internal partial struct main_typeᴛ1 /*dyn*/ {
    /*embed*/ public M M;
}

internal static void main() {
    var q = reflect.TypeFor<quad>();
        var qʗ1 = q;
    show("[2]quad", new route[]{
        new("TypeOf", [GoFunc("main.func1")] () => reflect.TypeOf(new quad[]{}.array(2))),
        new("ptrElem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => reflect.TypeOf(ж<array<quad>>.NilBoxOfDims(2L, 4L)).Elem()),
        new("ArrayOf", [GoFunc("main.func3")] () => reflect.ArrayOf(2, qʗ1))
    }.slice());



        var qʗ2 = q;
    show("[]quad", new route[]{
        new("TypeFor", [GoFunc("main.func4")] () => reflect.TypeFor<slice<quad>>()),
        new("TypeOf", [GoFunc("main.func5")] () => reflect.TypeOf(GoReflect.WithElemDims(new quad[]{new nint[]{1}.array(4)}.slice(), 4))),
        new("typednil", [GoFunc("main.func6")] () => reflect.TypeOf((slice<quad>)(default))),
        new("SliceOf", [GoFunc("main.func7")] () => reflect.SliceOf(qʗ2))
    }.slice());



        var qʗ3 = q;
    show("*quad", new route[]{
        new("TypeFor", [GoFunc("main.func8")] () => reflect.TypeFor<ж<quad>>()),
        new("TypeOf", [GoFunc("main.func9")] () => reflect.TypeOf(Ꮡ(new quad(new nint[4].array())))),
        new("typednil", [GoFunc("main.func10")] () => reflect.TypeOf(ж<quad>.NilBoxOfDims(4L))),
        new("PtrTo", [GoFunc("main.func11")] () => reflect.PointerTo(qʗ3))
    }.slice());

        var qʗ4 = q;
    show("map[[2]quad]int", new route[]{
        new("TypeOf", [GoFunc("main.func12")] () => reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<quad>, nint>{[new quad[]{}.array(2)] = 1}, 2, 4))),
        new("MapOf", [GoFunc("main.func13")] () => reflect.MapOf(reflect.ArrayOf(2, qʗ4), reflect.TypeFor<nint>()))
    }.slice());



        var qʗ5 = q;
    show("map[string]quad", new route[]{
        new("TypeFor", [GoFunc("main.func14")] () => reflect.TypeFor<map<@string, quad>>()),
        new("TypeOf", [GoFunc("main.func15")] () => reflect.TypeOf(GoReflect.WithMapElemDims(new map<@string, quad>{["a"] = new nint[]{}.array(4)}, 4))),
        new("typednil", [GoFunc("main.func16")] () => reflect.TypeOf((map<@string, quad>)default)),
        new("MapOf", [GoFunc("main.func17")] () => reflect.MapOf(reflect.TypeFor<@string>(), qʗ5))
    }.slice());



        var qʗ6 = q;
    show("chan quad", new route[]{
        new("TypeFor", [GoFunc("main.func18")] () => reflect.TypeFor<channel<quad>>()),
        new("TypeOf", [GoFunc("main.func19")] () => reflect.TypeOf(new channel<quad>(0, ChanCargo.Of(null, new nint[] { 4 })))),
        new("typednil", [GoFunc("main.func20")] () => reflect.TypeOf(channel<quad>.Nil(ChanCargo.Of(null, new nint[] { 4 })))),
        new("ChanOf", [GoFunc("main.func21")] () => reflect.ChanOf(reflect.BothDir, qʗ6))
    }.slice());



        var qʗ7 = q;
    show("[][]quad", new route[]{
        new("TypeFor", [GoFunc("main.func22")] () => reflect.TypeFor<slice<slice<quad>>>()),
        new("TypeOf", [GoFunc("main.func23")] () => reflect.TypeOf(slice<slice<quad>>([GoReflect.WithElemDims(new quad[]{new nint[]{1}.array(4)}.slice(), 4)]))),
        new("typednil", [GoFunc("main.func24")] () => reflect.TypeOf((slice<slice<quad>>)(default))),
        new("SliceOf2", [GoFunc("main.func25")] () => reflect.SliceOf(reflect.SliceOf(qʗ7)))
    }.slice());


        var qʗ8 = q;
    show("struct{f [2]quad}", new route[]{
        new("TypeFor", [GoFunc("main.func26")] () => reflect.TypeFor<main_type>()),
        new("TypeOf", [GoFunc("main.func27")] () => reflect.TypeOf(new main_type())),
        new("StructOf", [GoFunc("main.func28")] () => reflect.StructOf(slice<reflect.StructField>([new(Name: "F", Type: reflect.ArrayOf(2, qʗ8))])))
    }.slice());



        var qʗ9 = q;
    show("func([]quad)", new route[]{
        new("TypeFor", [GoFunc("main.func29")] () => reflect.TypeFor<Action<slice<quad>>>()),
        new("TypeOf", [GoFunc("main.func30")] () => reflect.TypeOf([GoFunc("main.func30.1")] (slice<quad> _Δp0) => {
            })),
        new("typednil", [GoFunc("main.func31")] () => reflect.TypeOf(((Action<slice<quad>>)(default)).OrTypedNilFunc())),
        new("FuncOf", [GoFunc("main.func32")] () => reflect.FuncOf(slice<reflect.Type>([reflect.SliceOf(qʗ9)]), default, false))
    }.slice());


    show("M", new route[]{
        new("TypeFor", [GoFunc("main.func33")] () => reflect.TypeFor<M>()),
        new("TypeOf", [GoFunc("main.func34")] () => reflect.TypeOf(new M(new quad[2].array()))),
        new("ptrElem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func35")] () => reflect.TypeOf(ж<M>.NilBoxOfDims(2L, 4L)).Elem())
    }.slice());



    show("[]M", new route[]{
        new("TypeFor", [GoFunc("main.func36")] () => reflect.TypeFor<slice<M>>()),
        new("TypeOf", [GoFunc("main.func37")] () => reflect.TypeOf(GoReflect.WithElemDims(new M[]{new quad[]{}.array(2)}.slice(), 2, 4))),
        new("typednil", [GoFunc("main.func38")] () => reflect.TypeOf((slice<M>)(default))),
        new("SliceOf", [GoFunc("main.func39")] () => reflect.SliceOf(reflect.TypeFor<M>()))
    }.slice());

    var p = reflect.TypeFor<pair<int32>>();



        var pʗ1 = p;
    show("[]pair[int32]", new route[]{
        new("TypeFor", [GoFunc("main.func40")] () => reflect.TypeFor<slice<pair<int32>>>()),
        new("TypeOf", [GoFunc("main.func41")] () => reflect.TypeOf(GoReflect.WithElemDims(new pair<int32>[]{new int32[]{1, 2}.array()}.slice(), 2))),
        new("typednil", [GoFunc("main.func42")] () => reflect.TypeOf((slice<pair<int32>>)(default))),
        new("SliceOf", [GoFunc("main.func43")] () => reflect.SliceOf(pʗ1))
    }.slice());


        var pʗ2 = p;
    show("[2]pair[int32]", new route[]{
        new("TypeOf", [GoFunc("main.func44")] () => reflect.TypeOf(new pair<int32>[]{}.array(2))),
        new("ptrElem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func45")] () => reflect.TypeOf(ж<array<pair<int32>>>.NilBoxOfDims(2L, 2L)).Elem()),
        new("ArrayOf", [GoFunc("main.func46")] () => reflect.ArrayOf(2, pʗ2))
    }.slice());

    ref var dst = ref heap<slice<quad>>(out var Ꮡdst, 4L);
    var qʗ10 = q;
    fmt.Println("set:", cell([GoFunc("main.func47")] () => {
        reflect.ValueOf(Ꮡdst).Elem().Set(reflect.MakeSlice(reflect.SliceOf(qʗ10), 1, 1));
        return fmt.Sprint(len(Ꮡdst.ValueSlot), /* len(dst[0]) */ (nint)4);
    }));
    var qʗ11 = q;
    fmt.Println("convert:", cell([GoFunc("main.func48")] () => {
        var v = reflect.MakeSlice(reflect.SliceOf(qʗ11), 2, 2).Convert(reflect.TypeOf(Ꮡdst.ValueSlot));
        return fmt.Sprint(v.Len(), AreEqual(v.Type(), reflect.TypeOf(Ꮡdst.ValueSlot)));
    }));
    var qʗ12 = q;
    fmt.Println("assignable:", cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func49")] () => fmt.Sprint(reflect.SliceOf(qʗ12).AssignableTo(reflect.TypeOf(Ꮡdst.ValueSlot)))));
    any ifc = GoReflect.WithElemDims(new quad[]{new nint[]{1, 2, 3, 4}.array()}.slice(), 4);
    var ifcʗ1 = ifc;
    var qʗ13 = q;
    fmt.Println("iface:", cell([GoFunc("main.func50")] () => fmt.Sprint(AreEqual(reflect.TypeOf(ifcʗ1), reflect.SliceOf(qʗ13)), AreEqual(reflect.TypeOf(ifcʗ1), reflect.TypeFor<slice<quad>>()))));

    var qʗ14 = q;
    fmt.Println("structof:", cell([GoFunc("main.func51")] () => {
        var st = reflect.StructOf(slice<reflect.StructField>([new(Name: "F", Type: reflect.ArrayOf(2, qʗ14))]));
        var (_, ok) = reflect.New(st).Elem().Interface()._<main_type>(ᐧ);
        return fmt.Sprint(AreEqual(st, reflect.TypeOf(new main_type())), ok);
    }));
    fmt.Println("structof embed:", cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func52")] () => {
        any s = new main_typeᴛ1();
        var st = reflect.StructOf(slice<reflect.StructField>([reflect.TypeOf(s).Field(0)]));
        var (_, ok) = reflect.New(st).Elem().Interface()._<main_typeᴛ1>(ᐧ);
        return fmt.Sprint(AreEqual(st, reflect.TypeOf(s)), ok);
    }));

    overNamed();
}

partial struct Triple /*[3]nint*/;

partial struct Vec /*Triple*/;

/*[2]*/ partial struct Pairs /*[]array<Vec>*/;

/*[2]*/ partial struct ByName /*map[@string, array<Vec>]*/;

partial struct Two /*[2]Vec*/;

partial struct Fields {
    public slice<Vec> S;
    public Vec V;
    public map<Vec, Vec> M;
}

internal static partial void overNamed() {
    [GoFunc("overNamed.func1")] void line(@string name, Func<any> f) {
        fmt.Println(name + ":", cell([MethodImpl(MethodImplOptions.NoInlining), GoFunc("overNamed.func1.1")] () => fmt.Sprintf("%v"u8, f())));
    }
    line("empty", [GoFunc("overNamed.func2")] () => reflect.TypeOf(new Pairs(GoReflect.WithElemDims(new array<Vec>[]{}.slice(), 2, 3))));
    line("literal", [GoFunc("overNamed.func3")] () => fmt.Sprintf("%#v"u8, new Pairs(GoReflect.WithElemDims(new array<Vec>[]{new Vec[]{new nint[]{1}.array(3)}.array(2)}.slice(), 2, 3))));
    line("map literal", [GoFunc("overNamed.func4")] () => fmt.Sprintf("%#v"u8, new ByName(new map<@string, array<Vec>>{["a"] = new Vec[]{new nint[]{1}.array(3)}.array(2)})));
    line("array", [GoFunc("overNamed.func5")] () => fmt.Sprintf("%#v %#v"u8, new Two(new Vec[]{new nint[]{1}.array(3)}.array(2)), GoReflect.WithElemDims(new array<Vec>[]{new Vec[]{new nint[]{1}.array(3)}.array(2)}.slice(), 2, 3)));
    line("len", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("overNamed.func6")] () => slice<nint>([reflect.TypeFor<Vec>().Len(), reflect.TypeFor<Two>().Elem().Len(), reflect.TypeOf(GoReflect.WithElemDims(new Vec[]{}.slice(), 3)).Elem().Len()]));
    line("size", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("overNamed.func7")] () => slice<uintptr>([reflect.TypeFor<Vec>().Size() / 3, reflect.TypeFor<Two>().Size() / 6]));
    line("zero", [GoFunc("overNamed.func8")] () => fmt.Sprintf("%#v"u8, reflect.Zero(reflect.TypeFor<Vec>())));
    line("new", [GoFunc("overNamed.func9")] () => fmt.Sprintf("%#v"u8, reflect.New(reflect.TypeFor<Vec>()).Elem()));
    line("key", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("overNamed.func10")] () => {
        var t = reflect.TypeFor<Fields>();
        return slice<nint>([t.Field(2).Type.Key().Len(), t.Field(2).Type.Elem().Len(), t.Field(0).Type.Elem().Len()]);
    });
    line("same", [GoFunc("overNamed.func11")] () => slice<bool>([AreEqual(reflect.TypeOf(GoReflect.WithElemDims(new Vec[]{}.slice(), 3)), reflect.TypeFor<slice<Vec>>()), AreEqual(reflect.TypeOf(GoReflect.WithMapElemDims(new map<nint, Vec>{}, 3)), reflect.TypeFor<map<nint, Vec>>())]));
}

} // end main_package
