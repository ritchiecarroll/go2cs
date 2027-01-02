namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using Δio = io_package;

partial class main_package {

partial struct quad /*[4]int32*/;

partial struct box {
    internal array<int32> a = new(4);
}

partial struct holder {
    internal /*[4]*/ ж<map<@string, array<int32>>> m;
}

internal static partial @string chain(reflect.Type t) {
    ref var b = ref heap(new strings.Builder(), out var Ꮡb);
    for (nint depth = 0; depth < 8; depth++) {
        switch (t.Kind()) {
        case var ᴛ when ᴛ == reflect.Array: {
            fmt.Fprintf(new strings_BuilderжWriter(Ꮡb), "[%d]"u8, t.Len());
            break;
        }
        case var ᴛ when ᴛ == reflect.Pointer: {
            Ꮡb.WriteString("*");
            break;
        }
        case var ᴛ when ᴛ == reflect.Slice: {
            Ꮡb.WriteString("[]");
            break;
        }
        case var ᴛ when ᴛ == reflect.Map: {
            fmt.Fprintf(new strings_BuilderжWriter(Ꮡb), "map[%s]"u8, t.Key());
            break;
        }
        case var ᴛ when ᴛ == reflect.Chan: {
            Ꮡb.WriteString("chan ");
            break;
        }
        default: {
            Ꮡb.WriteString(t.Kind().String());
            return b.String();
        }}

        t = t.Elem();
    }
    return b.String();
}

internal static partial reflect.Type innermostArray(reflect.Type t) {
    for (nint depth = 0; depth < 8; depth++) {
        switch (t.Kind()) {
        case var ᴛ when ᴛ == reflect.Array: {
            return t;
        }
        case var ᴛ when ᴛ == reflect.Pointer || ᴛ == reflect.Slice || ᴛ == reflect.Map || ᴛ == reflect.Chan: {
            t = t.Elem();
            break;
        }
        default: {
            return default;
        }}

    }
    return default;
}

internal static partial void show(@string name, reflect.Type t, reflect.Type want) { GoFrame ᒐ = default; try {
    defer([GoFunc("show.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%-30s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var size = (uintptr)0;
    var a = innermostArray(t); if (a != nil) {
        size = a.Size();
    }
    fmt.Printf("%-30s %-24s %-28s size %d same %v\n"u8, name, t, chain(t), size, AreEqual(t, want));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static reflect.Type i32 = reflect.TypeOf((int32)0);
internal static reflect.Type str = reflect.TypeOf("");
internal static reflect.Type a4 = reflect.ArrayOf(4, i32);

internal static ж<slice<array<int32>>> retSliceArray() { return ж<slice<array<int32>>>.NilBoxOfDims(4L); }

internal static ж<map<@string, ж<array<int32>>>> retMapPtrArray() { return ж<map<@string, ж<array<int32>>>>.NilBoxOfDims(4L); }

internal static reflect.Type argChanArray(ж<channel<array<byte>>> p) { return reflect.TypeOf(p.OrTypedNil(5L)); }

internal static reflect.Type argSliceArray(ж<slice<array<int32>>> p) { return reflect.TypeOf(p.OrTypedNil(4L)); }

internal static partial void lenOrRefusal(@string name, nint want, Func<nint> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("lenOrRefusal.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            if (strings.HasPrefix(s, "runtime error: ") && strings.Contains(s, "is not known")) {
                fmt.Printf("%-44s ok\n"u8, name);
                return;
            }
            fmt.Printf("%-44s panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    nint n = f(); if (n != want) {
        fmt.Printf("%-44s WRONG: len %d, want %d\n"u8, name, n, want);
        return;
    }
    fmt.Printf("%-44s ok\n"u8, name);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void main() {
    var sliceA4 = reflect.PointerTo(reflect.SliceOf(a4));
    var mapA4 = reflect.PointerTo(reflect.MapOf(str, a4));
    var evalᴛ1 = reflect.PointerTo(a4);
    var mapPA4 = reflect.PointerTo(reflect.MapOf(str, evalᴛ1));
    var chanA5 = reflect.PointerTo(reflect.ChanOf(reflect.BothDir, reflect.ArrayOf(5, reflect.TypeOf((byte)0))));
    var sliceSliceA4 = reflect.PointerTo(reflect.SliceOf(reflect.SliceOf(a4)));
    var ptrPtrSlice = reflect.PointerTo(reflect.PointerTo(reflect.SliceOf(reflect.ArrayOf(2, a4))));

    fmt.Println("conversion:");
    show("(*[][4]int32)(nil)", reflect.TypeOf(ж<slice<array<int32>>>.NilBoxOfDims(4L)), sliceA4);
    show("(*map[string][4]int32)(nil)", reflect.TypeOf(ж<map<@string, array<int32>>>.NilBoxOfDims(4L)), mapA4);
    show("(*map[string]*[4]int32)(nil)", reflect.TypeOf(ж<map<@string, ж<array<int32>>>>.NilBoxOfDims(4L)), mapPA4);
    show("(*chan [5]byte)(nil)", reflect.TypeOf(ж<channel<array<byte>>>.NilBoxOfDims(5L)), chanA5);
    show("(*[][][4]int32)(nil)", reflect.TypeOf(ж<slice<slice<array<int32>>>>.NilBoxOfDims(4L)), sliceSliceA4);
    show("(**[][2][4]int32)(nil)", reflect.TypeOf(ж<ж<slice<array<array<int32>>>>>.NilBoxOfDims(2L, 4L)), ptrPtrSlice);

    fmt.Println("assign, field, return, argument:");
    holder h = default;
    h.m = ж<map<@string, array<int32>>>.NilBoxOfDims(4L);
    show("field assign", reflect.TypeOf(h.m.OrTypedNil(4L)), mapA4);
    ж<slice<slice<array<int32>>>> w = ж<slice<slice<array<int32>>>>.NilBoxOfDims(4L);
    w = ж<slice<slice<array<int32>>>>.NilBoxOfDims(4L);
    show("assign", reflect.TypeOf(w.OrTypedNil(4L)), sliceSliceA4);
    show("return *[][4]int32", reflect.TypeOf(retSliceArray().OrTypedNil(4L)), sliceA4);
    show("return *map[..]*[4]", reflect.TypeOf(retMapPtrArray().OrTypedNil(4L)), mapPA4);
    show("argument *chan [5]byte", argChanArray(ж<channel<array<byte>>>.NilBoxOfDims(5L)), chanA5);
    show("argument *[][4]int32", argSliceArray(ж<slice<array<int32>>>.NilBoxOfDims(4L)), sliceA4);

    fmt.Println("controls:");
    show("(*[4]int32)(nil)", reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)), reflect.PointerTo(a4));
    show("(*[]quad)(nil)", reflect.TypeOf(ж<slice<quad>>.NilBoxOfDims(4L)), reflect.PointerTo(reflect.SliceOf(reflect.TypeOf(new quad(new int32[4].array())))));
    show("(*[]box)(nil)", reflect.TypeOf((ж<slice<box>>)nil), reflect.PointerTo(reflect.SliceOf(reflect.TypeOf(new box()))));
    fmt.Println("box field:", chain(reflect.TypeOf((ж<slice<box>>)nil).Elem().Elem().Field(0).Type));

    fmt.Println("New and Zero of an array type:");
    lenOrRefusal("New(TypeFor[[4]int32]()).Elem().Len()", 4, [GoFunc("main.func1")] () => reflect.New(reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()).Elem().Len());
    lenOrRefusal("Zero(TypeFor[[4]int32]()).Len()", 4, [GoFunc("main.func2")] () => reflect.Zero(reflect.TypeOf(ж<array<int32>>.NilBoxOfDims(4L)).Elem()).Len());
    lenOrRefusal("Zero(TypeFor[[2][4]int32]()).Len()", 2, [GoFunc("main.func3")] () => reflect.Zero(reflect.TypeOf(ж<array<array<int32>>>.NilBoxOfDims(2L, 4L)).Elem()).Len());
    lenOrRefusal("New(ArrayOf(4, int32)).Elem().Len()", 4, [GoFunc("main.func4")] () => reflect.New(a4).Elem().Len());
    lenOrRefusal("Zero(TypeOf([4]int32{})).Len()", 4, [GoFunc("main.func5")] () => reflect.Zero(reflect.TypeOf(new int32[]{}.array(4))).Len());
    lenOrRefusal("Zero(TypeFor[quad]()).Len()", 4, [GoFunc("main.func6")] () => reflect.Zero(reflect.TypeFor<quad>()).Len());
}

} // end main_package
