namespace go;

using bytes = bytes_package;
using gob = encoding.gob_package;
using fmt = fmt_package;
using reflect = reflect_package;
using System.Runtime.CompilerServices;
using encoding;
using Δio = io_package;

partial class main_package {

partial struct Holder {
    public /*[4]*/ slice<array<int32>> A;
    public nint N;
}

/*[4]*/ partial struct Named /*[]array<int32>*/;

internal static void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%-36s PANIC %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Printf("%-36s %s\n"u8, name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial ж<bytes.Buffer> enc(any v) {
    ref var buf = ref heap(new bytes.Buffer(), out var Ꮡbuf);
    var err = gob.NewEncoder(new bytes_BufferжWriter(Ꮡbuf)).Encode(v); if (err != nil) {
        throw panic("enc: " + err.Error());
    }
    return Ꮡbuf;
}

internal static partial @string dec(ж<bytes.Buffer> buf, any @out) {
    var err = gob.NewDecoder(new bytes_BufferжReader(buf)).Decode(@out); if (err != nil) {
        return "dec err: "u8 + err.Error();
    }
    return fmt.Sprint(reflect.ValueOf(@out).Elem().Interface());
}

internal static partial @string lenOf(reflect.Type t) { return fmt.Sprint(t.Len(), " ", t.Size()); }

internal static void main() {
    ref var s = ref heap<slice<array<int32>>>(out var Ꮡs, 4L);
    @try("&s nil var Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func1")] () => lenOf(reflect.TypeOf(Ꮡs.OrTypedNil(4L)).Elem().Elem()));
    ref var s2 = ref heap<slice<array<int32>>>(GoReflect.WithElemDims(new array<int32>[]{}.slice(), 4), out var Ꮡs2);
    @try("&s2 empty literal Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => lenOf(reflect.TypeOf(Ꮡs2.OrTypedNil(4L)).Elem().Elem()));
    ref var s3 = ref heap<slice<array<int32>>>(GoReflect.WithElemDims(new slice<array<int32>>(2, () => new(4)), 4), out var Ꮡs3);
    @try("&s3 make Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => lenOf(reflect.TypeOf(Ꮡs3.OrTypedNil(4L)).Elem().Elem()));
    ref var s4 = ref heap<slice<array<int32>>>(GoReflect.WithElemDims(new array<int32>[]{array<int32>(4, [1, 2])}.slice(), 4), out var Ꮡs4);
    @try("&s4 literal Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func4")] () => lenOf(reflect.TypeOf(Ꮡs4.OrTypedNil(4L)).Elem().Elem()));
    ref var s5 = ref heap<slice<array<int32>>>(out var Ꮡs5, 4L);
    s5 = append(s5, array<int32>(4, [7]));
    @try("&s5 appended Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func5")] () => lenOf(reflect.TypeOf(Ꮡs5.OrTypedNil(4L)).Elem().Elem()));
    @try("s3 value Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func6")] () => lenOf(reflect.TypeOf(Ꮡs3.ValueSlot.OrTypedNil(4L)).Elem()));
    ref var m = ref heap<map<@string, array<int32>>>(out var Ꮡm, 4L);
    @try("&m nil map Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func7")] () => lenOf(reflect.TypeOf(Ꮡm.OrTypedNil(4L)).Elem().Elem()));
    ж<slice<array<int32>>> pp = Ꮡs3;
    var ppʗ1 = pp;
    @try("pp := &s3 Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func8")] () => lenOf(reflect.TypeOf(ppʗ1.OrTypedNil(4L)).Elem().Elem()));
    var h = @newOfDims<slice<array<int32>>>(4L);
    var hʗ1 = h;
    @try("new([][4]int32) Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func9")] () => lenOf(reflect.TypeOf(hʗ1.OrTypedNil(4L)).Elem().Elem()));
    ref var n = ref heap<Named>(out var Ꮡn, 4L);
    @try("&n named Elem.Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func10")] () => lenOf(reflect.TypeOf(Ꮡn).Elem().Elem()));
    @try("Holder field A Elem", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func11")] () => lenOf(reflect.TypeOf(new Holder()).Field(0).Type.Elem()));

    var data = GoReflect.WithElemDims(new array<int32>[]{array<int32>([1, 2, 3, 4]), array<int32>([5, 6, 7, 8])}.slice(), 4);
    ref var g1 = ref heap<slice<array<int32>>>(out var Ꮡg1, 4L);
    var dataʗ1 = data;
    @try("gob [][4]int32 into nil var", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func12")] () => dec(enc(dataʗ1.OrTypedNil(4L)), Ꮡg1.OrTypedNil(4L)));
    ref var g2 = ref heap<slice<array<int32>>>(GoReflect.WithElemDims(new array<int32>[]{}.slice(), 4), out var Ꮡg2);
    var dataʗ2 = data;
    @try("gob [][4]int32 into empty literal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func13")] () => dec(enc(dataʗ2.OrTypedNil(4L)), Ꮡg2.OrTypedNil(4L)));
    ref var g3 = ref heap<slice<array<int32>>>(out var Ꮡg3, 4L);
    @try("gob empty into nil var", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => dec(enc(GoReflect.WithElemDims(new array<int32>[]{}.slice(), 4)), Ꮡg3.OrTypedNil(4L)));
    ref var g4 = ref heap(new Holder(), out var Ꮡg4);
    @try("gob Holder empty A into struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func15")] () => dec(enc(new Holder(N: 3)), Ꮡg4));
    ref var g5 = ref heap(new Holder(), out var Ꮡg5);
    var dataʗ3 = data;
    @try("gob Holder into struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func16")] () => dec(enc(new Holder(A: dataʗ3, N: 3)), Ꮡg5));
    var g6 = Ꮡ(new Holder());
    var dataʗ4 = data;
    var g6ʗ1 = g6;
    @try("gob Holder into *struct field", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func17")] () => dec(enc(new Holder(A: dataʗ4, N: 3)), g6ʗ1.OrTypedNil()));
    ref var g7 = ref heap<Named>(out var Ꮡg7, 4L);
    var dataʗ5 = data;
    @try("gob Named into named var", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func18")] () => dec(enc((Named)dataʗ5), Ꮡg7));
    ref var g8 = ref heap(new array<int32>(4), out var Ꮡg8);
    @try("gob [4]int32 into var", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func19")] () => dec(enc(array<int32>([9, 8, 7, 6])), Ꮡg8));
    ref var g9 = ref heap<map<@string, array<int32>>>(out var Ꮡg9, 4L);
    @try("gob map[string][4]int32 into var", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func20")] () => dec(enc(GoReflect.WithMapElemDims(new map<@string, array<int32>>{["k"] = array<int32>([1, 2, 3, 4])}, 4)), Ꮡg9.OrTypedNil(4L)));

    ref var r = ref heap(new Holder(), out var Ꮡr);
    var dataʗ6 = data;
    @try("reflect Set field A", [GoFunc("main.func21")] () => {
        var v = reflect.ValueOf(Ꮡr).Elem().Field(0);
        v.Set(reflect.ValueOf(dataʗ6.OrTypedNil(4L)));
        return fmt.Sprint(Ꮡr.Value.A.OrTypedNil(4L));
    });
    ref var r2 = ref heap(new Holder(), out var Ꮡr2);
    @try("reflect MakeSlice+Index.Set into A", [GoFunc("main.func22")] () => {
        var v = reflect.ValueOf(Ꮡr2).Elem().Field(0);
        v.Set(reflect.MakeSlice(v.Type(), 2, 2));
        v.Index(1).Set(reflect.ValueOf(array<int32>([5, 6, 7, 8])));
        v.Index(0).Index(2).SetInt(3);
        var evalᴛ1 = v.Index(0);
        var evalᴛ2 = evalᴛ1.CanAddr();
        var evalᴛ3 = v.Index(0);
        var evalᴛ4 = evalᴛ3.Index(2);
        var evalᴛ5 = evalᴛ4.CanAddr();
        return fmt.Sprint(Ꮡr2.Value.A.OrTypedNil(4L), evalᴛ2, evalᴛ5);
    });
    ref var r3 = ref heap<slice<array<int32>>>(out var Ꮡr3, 4L);
    @try("reflect MakeSlice+Index.Set into &var", [GoFunc("main.func23")] () => {
        var v = reflect.ValueOf(Ꮡr3.OrTypedNil(4L)).Elem();
        v.Set(reflect.MakeSlice(v.Type(), 2, 2));
        v.Index(1).Index(3).SetInt(4);
        var evalᴛ6 = v.Index(1);
        var evalᴛ7 = evalᴛ6.CanAddr();
        return fmt.Sprint(Ꮡr3.ValueSlot.OrTypedNil(4L), evalᴛ7);
    });
}

} // end main_package
