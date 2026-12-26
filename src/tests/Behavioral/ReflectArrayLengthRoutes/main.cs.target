namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸreflectꓸType = variadic<reflect_package.Type>;

partial class main_package {

internal static @string lengths(reflect.Type t) {
    switch (t.Kind()) {
    case var ᴛ when ᴛ == reflect.Array: {
        return fmt.Sprintf("[%d]%s"u8, t.Len(), lengths(t.Elem()));
    }
    case var ᴛ when ᴛ == reflect.Pointer: {
        return "*"u8 + lengths(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Slice: {
        return "[]"u8 + lengths(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Chan: {
        return t.ChanDir().String() + " "u8 + lengths(t.Elem());
    }
    case var ᴛ when ᴛ == reflect.Map: {
        return "map["u8 + lengths(t.Key()) + "]"u8 + lengths(t.Elem());
    }}

    return t.Name();
}

internal static void show(@string name, reflect.Type want, params ꓸꓸꓸreflectꓸType routesʗp) { GoFrame ᒐ = default; try {
    var routes = routesʗp.sslice();

    defer([GoFunc("show.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Print(name, " ", lengths(want));
    foreach (var (_, t) in range(routes)) {
        fmt.Print(" ", AreEqual(t, want));
    }
    fmt.Println();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct part0_s /*dyn*/ {
    public array<bool> F = new(2);
}

internal partial struct part0_sᴛ1 /*dyn*/ {
    public array<bool> F = new(3);
}

internal partial struct part0_sᴛ2 /*dyn*/ {
    public map</*[4]*/ array<bool>, bool> F;
}

internal partial struct part0_sᴛ3 /*dyn*/ {
    public map</*[5]*/ ж<array<bool>>, bool> F;
}

internal partial struct part0_sᴛ4 /*dyn*/ {
    public /*[2]*/ slice<array<bool>> F;
}

internal partial struct part0_sᴛ5 /*dyn*/ {
    public /*[3]*/ slice<array<bool>> F;
}

internal partial struct part0_sᴛ6 /*dyn*/ {
    public slice<map</*[4]*/ array<bool>, bool>> F;
}

internal partial struct part0_sᴛ7 /*dyn*/ {
    public slice<map</*[5]*/ ж<array<bool>>, bool>> F;
}

internal partial struct part0_sᴛ8 /*dyn*/ {
    public array<array<bool>> F = new(2, () => new(2));
}

internal partial struct part0_sᴛ9 /*dyn*/ {
    public array<array<bool>> F = new(2, () => new(3));
}

internal partial struct part0_sᴛ10 /*dyn*/ {
    public array<array<bool>> F = new(3, () => new(2));
}

internal partial struct part0_sᴛ11 /*dyn*/ {
    public array<array<bool>> F = new(3, () => new(3));
}

internal partial struct part0_sᴛ12 /*dyn*/ {
    public /*[2]*/ ж<array<bool>> F;
}

internal partial struct part0_sᴛ13 /*dyn*/ {
    public /*[3]*/ ж<array<bool>> F;
}

internal partial struct part0_sᴛ14 /*dyn*/ {
    public ж<map</*[4]*/ array<bool>, bool>> F;
}

internal partial struct part0_sᴛ15 /*dyn*/ {
    public ж<map</*[5]*/ ж<array<bool>>, bool>> F;
}

internal partial struct part0_sᴛ16 /*dyn*/ {
    public /*[2]*/ map<@string, array<bool>> F;
}

internal partial struct part0_sᴛ17 /*dyn*/ {
    public /*[3]*/ map<@string, array<bool>> F;
}

internal partial struct part0_sᴛ18 /*dyn*/ {
    public map</*[4]*/ array<bool>, slice<bool>> F;
}

internal partial struct part0_sᴛ19 /*dyn*/ {
    public /*[2]*/ map</*[4]*/ array<bool>, array<bool>> F;
}

internal static partial void part0() {
    {
        ref var v = ref heap(new array<bool>(2), out var Ꮡv);
        any a = v.Clone();
        var s = new part0_s();
        show("[2]bool", reflect.TypeOf(ж<array<bool>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<array<bool>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(v.Clone()), reflect.TypeOf(a),
            reflect.TypeOf(new bool[]{}.array(2)), reflect.TypeOf(s.ΔClone()).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(new array<bool>(3), out var Ꮡv);
        any a = v.Clone();
        var s = new part0_sᴛ1();
        show("[3]bool", reflect.TypeOf(ж<array<bool>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(ж<array<bool>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(v.Clone()), reflect.TypeOf(a),
            reflect.TypeOf(new bool[]{}.array(3)), reflect.TypeOf(s.ΔClone()).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap<map<array<bool>, bool>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part0_sᴛ2();
        show("map[[4]bool]bool", reflect.TypeOf(ж<map<array<bool>, bool>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<map<array<bool>, bool>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<bool>, bool>{}, 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap<map<ж<array<bool>>, bool>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part0_sᴛ3();
        show("map[*[5]bool]bool", reflect.TypeOf(ж<map<ж<array<bool>>, bool>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, bool>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<ж<array<bool>>, bool>{}, 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
    {
        ref var v = ref heap<slice<array<bool>>>(out var Ꮡv, 2L);
        any a = v.OrTypedNil(2L);
        var s = new part0_sᴛ4();
        show("[][2]bool", reflect.TypeOf(ж<slice<array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<slice<array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(v.OrTypedNil(2L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemDims(new array<bool>[]{}.slice(), 2)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(2L)).Elem());
    }
    {
        ref var v = ref heap<slice<array<bool>>>(out var Ꮡv, 3L);
        any a = v.OrTypedNil(3L);
        var s = new part0_sᴛ5();
        show("[][3]bool", reflect.TypeOf(ж<slice<array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(ж<slice<array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(v.OrTypedNil(3L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemDims(new array<bool>[]{}.slice(), 3)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(3L)).Elem());
    }
    {
        ref var v = ref heap<slice<map<array<bool>, bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part0_sᴛ6();
        show("[]map[[4]bool]bool", reflect.TypeOf(ж<slice<map<array<bool>, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<slice<map<array<bool>, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemKeyDims(slice<map<array<bool>, bool>>([]), 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap<slice<map<ж<array<bool>>, bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part0_sᴛ7();
        show("[]map[*[5]bool]bool", reflect.TypeOf(ж<slice<map<ж<array<bool>>, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<slice<map<ж<array<bool>>, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemKeyDims(slice<map<ж<array<bool>>, bool>>([]), 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
    {
        ref var v = ref heap(new array<array<bool>>(2, () => new(2)), out var Ꮡv);
        any a = v.Clone();
        var s = new part0_sᴛ8();
        show("[2][2]bool", reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(2L, 2L)).Elem(), reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(2L, 2L)).Elem(), reflect.TypeOf(v.Clone()), reflect.TypeOf(a),
            reflect.TypeOf(new array<bool>[]{}.array(2, () => new(2))), reflect.TypeOf(s.ΔClone()).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(new array<array<bool>>(2, () => new(3)), out var Ꮡv);
        any a = v.Clone();
        var s = new part0_sᴛ9();
        show("[2][3]bool", reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.TypeOf(v.Clone()), reflect.TypeOf(a),
            reflect.TypeOf(new array<bool>[]{}.array(2, () => new(3))), reflect.TypeOf(s.ΔClone()).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(new array<array<bool>>(3, () => new(2)), out var Ꮡv);
        any a = v.Clone();
        var s = new part0_sᴛ10();
        show("[3][2]bool", reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(3L, 2L)).Elem(), reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(3L, 2L)).Elem(), reflect.TypeOf(v.Clone()), reflect.TypeOf(a),
            reflect.TypeOf(new array<bool>[]{}.array(3, () => new(2))), reflect.TypeOf(s.ΔClone()).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(new array<array<bool>>(3, () => new(3)), out var Ꮡv);
        any a = v.Clone();
        var s = new part0_sᴛ11();
        show("[3][3]bool", reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(3L, 3L)).Elem(), reflect.TypeOf(ж<array<array<bool>>>.NilBoxOfDims(3L, 3L)).Elem(), reflect.TypeOf(v.Clone()), reflect.TypeOf(a),
            reflect.TypeOf(new array<bool>[]{}.array(3, () => new(3))), reflect.TypeOf(s.ΔClone()).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(ж<array<bool>>.NilBoxOfDims(2L), out var Ꮡv);
        any a = v.OrTypedNil(2L);
        var s = new part0_sᴛ12();
        show("*[2]bool", reflect.TypeOf(ж<ж<array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<ж<array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(v.OrTypedNil(2L)), reflect.TypeOf(a),
            reflect.TypeOf(Ꮡ(new array<bool>(2))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(ж<array<bool>>.NilBoxOfDims(3L), out var Ꮡv);
        any a = v.OrTypedNil(3L);
        var s = new part0_sᴛ13();
        show("*[3]bool", reflect.TypeOf(ж<ж<array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(ж<ж<array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(v.OrTypedNil(3L)), reflect.TypeOf(a),
            reflect.TypeOf(Ꮡ(new array<bool>(3))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv).Elem());
    }
    {
        ref var v = ref heap(ж<map<array<bool>, bool>>.NilBoxOfKeyDims([4L]), out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part0_sᴛ14();
        show("*map[[4]bool]bool", reflect.TypeOf(ж<ж<map<array<bool>, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<ж<map<array<bool>, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(@new<map<array<bool>, bool>>().OrTypedNilKeyDims([4L])), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap(ж<map<ж<array<bool>>, bool>>.NilBoxOfKeyDims([5L]), out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part0_sᴛ15();
        show("*map[*[5]bool]bool", reflect.TypeOf(ж<ж<map<ж<array<bool>>, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<ж<map<ж<array<bool>>, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(@new<map<ж<array<bool>>, bool>>().OrTypedNilKeyDims([5L])), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
    {
        ref var v = ref heap<map<@string, array<bool>>>(out var Ꮡv, 2L);
        any a = v.OrTypedNil(2L);
        var s = new part0_sᴛ16();
        show("map[string][2]bool", reflect.TypeOf(ж<map<@string, array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<map<@string, array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(v.OrTypedNil(2L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapElemDims(new map<@string, array<bool>>{}, 2)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(2L)).Elem());
    }
    {
        ref var v = ref heap<map<@string, array<bool>>>(out var Ꮡv, 3L);
        any a = v.OrTypedNil(3L);
        var s = new part0_sᴛ17();
        show("map[string][3]bool", reflect.TypeOf(ж<map<@string, array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(ж<map<@string, array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(v.OrTypedNil(3L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapElemDims(new map<@string, array<bool>>{}, 3)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(3L)).Elem());
    }
    {
        ref var v = ref heap<map<array<bool>, slice<bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part0_sᴛ18();
        show("map[[4]bool][]bool", reflect.TypeOf(ж<map<array<bool>, slice<bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<map<array<bool>, slice<bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<bool>, slice<bool>>{}, 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap<map<array<bool>, array<bool>>>(out var Ꮡv, 2L);
        any a = v.OrTypedNilKeyDims([4L], 2L);
        var s = new part0_sᴛ19();
        show("map[[4]bool][2]bool", reflect.TypeOf(ж<map<array<bool>, array<bool>>>.NilBoxOfKeyDims([4L], 2L)).Elem(), reflect.TypeOf(ж<map<array<bool>, array<bool>>>.NilBoxOfKeyDims([4L], 2L)).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L], 2L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<bool>, array<bool>>{}, 2), 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L], 2L)).Elem());
    }
}

internal partial struct part1_s /*dyn*/ {
    public /*[3]*/ map</*[4]*/ array<bool>, array<bool>> F;
}

internal partial struct part1_sᴛ1 /*dyn*/ {
    public map</*[4]*/ array<bool>, ж<bool>> F;
}

internal partial struct part1_sᴛ2 /*dyn*/ {
    public map</*[4]*/ array<bool>, map<@string, bool>> F;
}

internal partial struct part1_sᴛ3 /*dyn*/ {
    public map</*[4]*/ array<bool>, channel<bool>> F;
}

internal partial struct part1_sᴛ4 /*dyn*/ {
    public map</*[5]*/ ж<array<bool>>, slice<bool>> F;
}

internal partial struct part1_sᴛ5 /*dyn*/ {
    public /*[2]*/ map</*[5]*/ ж<array<bool>>, array<bool>> F;
}

internal partial struct part1_sᴛ6 /*dyn*/ {
    public /*[3]*/ map</*[5]*/ ж<array<bool>>, array<bool>> F;
}

internal partial struct part1_sᴛ7 /*dyn*/ {
    public map</*[5]*/ ж<array<bool>>, ж<bool>> F;
}

internal partial struct part1_sᴛ8 /*dyn*/ {
    public map</*[5]*/ ж<array<bool>>, map<@string, bool>> F;
}

internal partial struct part1_sᴛ9 /*dyn*/ {
    public map</*[5]*/ ж<array<bool>>, channel<bool>> F;
}

internal partial struct part1_sᴛ10 /*dyn*/ {
    public /*[2]*/ channel<array<bool>> F = channel<array<bool>>.Nil(ChanCargo.Of(null, new nint[] { 2 }));
}

internal partial struct part1_sᴛ11 /*dyn*/ {
    public /*[3]*/ channel<array<bool>> F = channel<array<bool>>.Nil(ChanCargo.Of(null, new nint[] { 3 }));
}

internal partial struct part1_sᴛ12 /*dyn*/ {
    public channel<map</*[4]*/ array<bool>, bool>> F = channel<map<array<bool>, bool>>.Nil(ChanCargo.Of(null, null, new nint[] { 4 }));
}

internal partial struct part1_sᴛ13 /*dyn*/ {
    public channel<map</*[5]*/ ж<array<bool>>, bool>> F = channel<map<ж<array<bool>>, bool>>.Nil(ChanCargo.Of(null, null, new nint[] { 5 }));
}

internal partial struct part1_sᴛ14 /*dyn*/ {
    public /*<-*/channel<map</*[4]*/ array<bool>, bool>> F = /*<-*/channel<map<array<bool>, bool>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 }));
}

internal partial struct part1_sᴛ15 /*dyn*/ {
    public /*<-*/channel<map</*[5]*/ ж<array<bool>>, bool>> F = /*<-*/channel<map<ж<array<bool>>, bool>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 }));
}

internal static partial void part1() {
    {
        ref var v = ref heap<map<array<bool>, array<bool>>>(out var Ꮡv, 3L);
        any a = v.OrTypedNilKeyDims([4L], 3L);
        var s = new part1_s();
        show("map[[4]bool][3]bool", reflect.TypeOf(ж<map<array<bool>, array<bool>>>.NilBoxOfKeyDims([4L], 3L)).Elem(), reflect.TypeOf(ж<map<array<bool>, array<bool>>>.NilBoxOfKeyDims([4L], 3L)).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L], 3L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<bool>, array<bool>>{}, 3), 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L], 3L)).Elem());
    }
    {
        ref var v = ref heap<map<array<bool>, ж<bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part1_sᴛ1();
        show("map[[4]bool]*bool", reflect.TypeOf(ж<map<array<bool>, ж<bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<map<array<bool>, ж<bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<bool>, ж<bool>>{}, 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap<map<array<bool>, map<@string, bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part1_sᴛ2();
        show("map[[4]bool]map[string]bool", reflect.TypeOf(ж<map<array<bool>, map<@string, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<map<array<bool>, map<@string, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<bool>, map<@string, bool>>{}, 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap<map<array<bool>, channel<bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([4L]);
        var s = new part1_sᴛ3();
        show("map[[4]bool]chan bool", reflect.TypeOf(ж<map<array<bool>, channel<bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<map<array<bool>, channel<bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<array<bool>, channel<bool>>{}, 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }

    {
        ref var v = ref heap<map<ж<array<bool>>, slice<bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part1_sᴛ4();
        show("map[*[5]bool][]bool", reflect.TypeOf(ж<map<ж<array<bool>>, slice<bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, slice<bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<ж<array<bool>>, slice<bool>>{}, 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
    {
        ref var v = ref heap<map<ж<array<bool>>, array<bool>>>(out var Ꮡv, 2L);
        any a = v.OrTypedNilKeyDims([5L], 2L);
        var s = new part1_sᴛ5();
        show("map[*[5]bool][2]bool", reflect.TypeOf(ж<map<ж<array<bool>>, array<bool>>>.NilBoxOfKeyDims([5L], 2L)).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, array<bool>>>.NilBoxOfKeyDims([5L], 2L)).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L], 2L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<ж<array<bool>>, array<bool>>{}, 2), 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L], 2L)).Elem());
    }
    {
        ref var v = ref heap<map<ж<array<bool>>, array<bool>>>(out var Ꮡv, 3L);
        any a = v.OrTypedNilKeyDims([5L], 3L);
        var s = new part1_sᴛ6();
        show("map[*[5]bool][3]bool", reflect.TypeOf(ж<map<ж<array<bool>>, array<bool>>>.NilBoxOfKeyDims([5L], 3L)).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, array<bool>>>.NilBoxOfKeyDims([5L], 3L)).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L], 3L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<ж<array<bool>>, array<bool>>{}, 3), 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L], 3L)).Elem());
    }
    {
        ref var v = ref heap<map<ж<array<bool>>, ж<bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part1_sᴛ7();
        show("map[*[5]bool]*bool", reflect.TypeOf(ж<map<ж<array<bool>>, ж<bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, ж<bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<ж<array<bool>>, ж<bool>>{}, 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
    {
        ref var v = ref heap<map<ж<array<bool>>, map<@string, bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part1_sᴛ8();
        show("map[*[5]bool]map[string]bool", reflect.TypeOf(ж<map<ж<array<bool>>, map<@string, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, map<@string, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<ж<array<bool>>, map<@string, bool>>{}, 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
    {
        ref var v = ref heap<map<ж<array<bool>>, channel<bool>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([5L]);
        var s = new part1_sᴛ9();
        show("map[*[5]bool]chan bool", reflect.TypeOf(ж<map<ж<array<bool>>, channel<bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<map<ж<array<bool>>, channel<bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([5L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(new map<ж<array<bool>>, channel<bool>>{}, 5)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }

    {
        ref var v = ref heap<channel<array<bool>>>(out var Ꮡv, 2L);
        any a = v.WithCargo(ChanCargo.Of(null, new nint[] { 2 }));
        var s = new part1_sᴛ10();
        show("chan [2]bool", reflect.TypeOf(ж<channel<array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(ж<channel<array<bool>>>.NilBoxOfDims(2L)).Elem(), reflect.TypeOf(v.WithCargo(ChanCargo.Of(null, new nint[] { 2 }))), reflect.TypeOf(a),
            reflect.TypeOf(new channel<array<bool>>(0, ChanCargo.Of(null, new nint[] { 2 }))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(2L)).Elem());
    }
    {
        ref var v = ref heap<channel<array<bool>>>(out var Ꮡv, 3L);
        any a = v.WithCargo(ChanCargo.Of(null, new nint[] { 3 }));
        var s = new part1_sᴛ11();
        show("chan [3]bool", reflect.TypeOf(ж<channel<array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(ж<channel<array<bool>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(v.WithCargo(ChanCargo.Of(null, new nint[] { 3 }))), reflect.TypeOf(a),
            reflect.TypeOf(new channel<array<bool>>(0, ChanCargo.Of(null, new nint[] { 3 }))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(3L)).Elem());
    }
    {
        ref var v = ref heap(channel<map<array<bool>, bool>>.Nil(ChanCargo.Of(null, null, new nint[] { 4 })), out var Ꮡv);
        any a = v.WithCargo(ChanCargo.Of(null, null, new nint[] { 4 }));
        var s = new part1_sᴛ12();
        show("chan map[[4]bool]bool", reflect.TypeOf(ж<channel<map<array<bool>, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(ж<channel<map<array<bool>, bool>>>.NilBoxOfKeyDims([4L])).Elem(), reflect.TypeOf(v.WithCargo(ChanCargo.Of(null, null, new nint[] { 4 }))), reflect.TypeOf(a),
            reflect.TypeOf(new channel<map<array<bool>, bool>>(0, ChanCargo.Of(null, null, new nint[] { 4 }))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap(channel<map<ж<array<bool>>, bool>>.Nil(ChanCargo.Of(null, null, new nint[] { 5 })), out var Ꮡv);
        any a = v.WithCargo(ChanCargo.Of(null, null, new nint[] { 5 }));
        var s = new part1_sᴛ13();
        show("chan map[*[5]bool]bool", reflect.TypeOf(ж<channel<map<ж<array<bool>>, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(ж<channel<map<ж<array<bool>>, bool>>>.NilBoxOfKeyDims([5L])).Elem(), reflect.TypeOf(v.WithCargo(ChanCargo.Of(null, null, new nint[] { 5 }))), reflect.TypeOf(a),
            reflect.TypeOf(new channel<map<ж<array<bool>>, bool>>(0, ChanCargo.Of(null, null, new nint[] { 5 }))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }

    {
        ref var v = ref heap(/*<-*/channel<map<array<bool>, bool>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 })), out var Ꮡv);
        any a = v.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 }));
        var s = new part1_sᴛ14();
        show("<-chan map[[4]bool]bool", reflect.TypeOf(ж</*<-*/channel<map<array<bool>, bool>>>.NilBoxOfChan(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 }))).Elem(), reflect.TypeOf(ж</*<-*/channel<map<array<bool>, bool>>>.NilBoxOfChan(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 }))).Elem(), reflect.TypeOf(v.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 }))), reflect.TypeOf(a),
            reflect.TypeOf(new /*<-*/channel<map<array<bool>, bool>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 4 }))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L])).Elem());
    }
    {
        ref var v = ref heap(/*<-*/channel<map<ж<array<bool>>, bool>>.Nil(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 })), out var Ꮡv);
        any a = v.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 }));
        var s = new part1_sᴛ15();
        show("<-chan map[*[5]bool]bool", reflect.TypeOf(ж</*<-*/channel<map<ж<array<bool>>, bool>>>.NilBoxOfChan(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 }))).Elem(), reflect.TypeOf(ж</*<-*/channel<map<ж<array<bool>>, bool>>>.NilBoxOfChan(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 }))).Elem(), reflect.TypeOf(v.WithCargo(ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 }))), reflect.TypeOf(a),
            reflect.TypeOf(new /*<-*/channel<map<ж<array<bool>>, bool>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Recv }, null, new nint[] { 5 }))), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([5L])).Elem());
    }
}

internal partial struct part2_s /*dyn*/ {
    public /*[5][5]*/ slice<array<slice<map</*[4]*/ array<bool>, array<ж<int64>>>>>> F;
}

internal partial struct part2_sᴛ1 /*dyn*/ {
    public /*[5][3]*/ slice<array<slice<array<uint8>>>> F;
}

internal partial struct part2_sᴛ2 /*dyn*/ {
    public slice<channel<map</*[8]*/ array<@string>, float64>>> F;
}

internal partial struct part2_sᴛ3 /*dyn*/ {
    public /*[3][2]*/ map<@string, slice<array<channel<array<nint>>>>> F;
}

internal partial struct part2_sᴛ4 /*dyn*/ {
    public /*[2][3]*/ ж<slice<ж<array<array<@string>>>>> F;
}

internal partial struct part2_sᴛ5 /*dyn*/ {
    public /*[3]*/ slice<map<@string, array<slice<nint>>>> F;
}

internal partial struct part2_sᴛ6 /*dyn*/ {
    public /*[4]*/ map</*[2][3]*/ array<array<nint>>, array<@string>> F;
}

internal static partial void part2() {
    {
        ref var v = ref heap<slice<array<slice<map<array<bool>, array<ж<int64>>>>>>>(out var Ꮡv, 5L, 5L);
        any a = v.OrTypedNilKeyDims([4L], 5L, 5L);
        var s = new part2_s();
        show("[][5][]map[[4]bool][5]*int64", reflect.TypeOf(ж<slice<array<slice<map<array<bool>, array<ж<int64>>>>>>>.NilBoxOfKeyDims([4L], 5L, 5L)).Elem(), reflect.TypeOf(ж<slice<array<slice<map<array<bool>, array<ж<int64>>>>>>>.NilBoxOfKeyDims([4L], 5L, 5L)).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([4L], 5L, 5L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemKeyDims(GoReflect.WithElemDims(new array<slice<map<array<bool>, array<ж<int64>>>>>[]{}.slice(), 5, 5), 4)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([4L], 5L, 5L)).Elem());
    }
    {
        ref var v = ref heap<slice<array<slice<array<uint8>>>>>(out var Ꮡv, 5L, 3L);
        any a = v.OrTypedNil(5L, 3L);
        var s = new part2_sᴛ1();
        show("[][5][][3]uint8", reflect.TypeOf(ж<slice<array<slice<array<uint8>>>>>.NilBoxOfDims(5L, 3L)).Elem(), reflect.TypeOf(ж<slice<array<slice<array<uint8>>>>>.NilBoxOfDims(5L, 3L)).Elem(), reflect.TypeOf(v.OrTypedNil(5L, 3L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemDims(new array<slice<array<uint8>>>[]{}.slice(), 5, 3)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(5L, 3L)).Elem());
    }
    {
        ref var v = ref heap<slice<channel<map<array<@string>, float64>>>>(out var Ꮡv);
        any a = v.OrTypedNilKeyDims([8L]);
        var s = new part2_sᴛ2();
        show("[]chan map[[8]string]float64", reflect.TypeOf(ж<slice<channel<map<array<@string>, float64>>>>.NilBoxOfKeyDims([8L])).Elem(), reflect.TypeOf(ж<slice<channel<map<array<@string>, float64>>>>.NilBoxOfKeyDims([8L])).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([8L])), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemKeyDims(slice<channel<map<array<@string>, float64>>>([]), 8)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([8L])).Elem());
    }
    {
        ref var v = ref heap<map<@string, slice<array<channel<array<nint>>>>>>(out var Ꮡv, 3L, 2L);
        any a = v.OrTypedNil(3L, 2L);
        var s = new part2_sᴛ3();
        show("map[string][][3]chan [2]int", reflect.TypeOf(ж<map<@string, slice<array<channel<array<nint>>>>>>.NilBoxOfDims(3L, 2L)).Elem(), reflect.TypeOf(ж<map<@string, slice<array<channel<array<nint>>>>>>.NilBoxOfDims(3L, 2L)).Elem(), reflect.TypeOf(v.OrTypedNil(3L, 2L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapElemDims(new map<@string, slice<array<channel<array<nint>>>>>{}, 3, 2)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(3L, 2L)).Elem());
    }
    {
        ref var v = ref heap(ж<slice<ж<array<array<@string>>>>>.NilBoxOfDims(2L, 3L), out var Ꮡv);
        any a = v.OrTypedNil(2L, 3L);
        var s = new part2_sᴛ4();
        show("*[]*[2][3]string", reflect.TypeOf(ж<ж<slice<ж<array<array<@string>>>>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.TypeOf(ж<ж<slice<ж<array<array<@string>>>>>>.NilBoxOfDims(2L, 3L)).Elem(), reflect.TypeOf(v.OrTypedNil(2L, 3L)), reflect.TypeOf(a),
            reflect.TypeOf(@newOfDims<slice<ж<array<array<@string>>>>>(2L, 3L)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(2L, 3L)).Elem());
    }

    {
        ref var v = ref heap<slice<map<@string, array<slice<nint>>>>>(out var Ꮡv, 3L);
        any a = v.OrTypedNil(3L);
        var s = new part2_sᴛ5();
        show("[]map[string][3][]int", reflect.TypeOf(ж<slice<map<@string, array<slice<nint>>>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(ж<slice<map<@string, array<slice<nint>>>>>.NilBoxOfDims(3L)).Elem(), reflect.TypeOf(v.OrTypedNil(3L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithElemDims(slice<map<@string, array<slice<nint>>>>([]), 3)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNil(3L)).Elem());
    }
    {
        ref var v = ref heap<map<array<array<nint>>, array<@string>>>(out var Ꮡv, 4L);
        any a = v.OrTypedNilKeyDims([2L, 3L], 4L);
        var s = new part2_sᴛ6();
        show("map[[2][3]int][4]string", reflect.TypeOf(ж<map<array<array<nint>>, array<@string>>>.NilBoxOfKeyDims([2L, 3L], 4L)).Elem(), reflect.TypeOf(ж<map<array<array<nint>>, array<@string>>>.NilBoxOfKeyDims([2L, 3L], 4L)).Elem(), reflect.TypeOf(v.OrTypedNilKeyDims([2L, 3L], 4L)), reflect.TypeOf(a),
            reflect.TypeOf(GoReflect.WithMapKeyDims(GoReflect.WithMapElemDims(new map<array<array<nint>>, array<@string>>{}, 4), 2, 3)), reflect.TypeOf(s).Field(0).Type, reflect.TypeOf(Ꮡv.OrTypedNilKeyDims([2L, 3L], 4L)).Elem());
    }
}

internal static void main() {
    part0();
    part1();
    part2();
}

} // end main_package
