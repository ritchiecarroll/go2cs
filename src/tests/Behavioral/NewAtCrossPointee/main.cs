namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct eface {
    internal @unsafe.Pointer rtype;
    internal @unsafe.Pointer data;
}

internal static ж<eface> unpackEFace(any objʗp) {
    ref var obj = ref heap(objʗp, out var Ꮡobj);

    return Ꮡobj.Reinterpret<any, eface>();
}

internal static @unsafe.Pointer dataOf(any obj) {
    return unpackEFace(obj).data;
}

partial struct myInt /*num:nint*/;

partial struct point {
    public nint A;
    public nint B;
}

partial struct vec {
    public nint X;
    public nint Y;
}

partial struct named {
    public @string Name;
    public nint N;
}

partial struct label {
    public @string Text;
    public nint Count;
}

internal static void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Printf("%s: %s\n"u8, name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var x = ref heap<nint>(42, out var Ꮡx);
    ref var f = ref heap<float64>(1.5D, out var Ꮡf);
    ref var w = ref heap<int64>((int64)0x100000002L, out var Ꮡw);
    ref var p = ref heap<point>(new point(A: 3, B: 4), out var Ꮡp);
    ref var s = ref heap<named>(new named(Name: "go", N: 5), out var Ꮡs);

    @try("int read as myInt", [GoFunc("main.func1")] () => {
        var v = reflect.NewAt(reflect.TypeOf((myInt)0), @unsafe.Pointer.FromPinnedBox(Ꮡx)).Elem();
        return fmt.Sprintf("%v %v"u8, v.Interface(), v.Type());
    });
    @try("int written as myInt", [GoFunc("main.func2")] () => {
        reflect.NewAt(reflect.TypeOf((myInt)0), @unsafe.Pointer.FromPinnedBox(Ꮡx)).Elem().SetInt(7);
        return fmt.Sprint(Ꮡx.Value);
    });
    @try("float64 bits as uint64", [GoFunc("main.func3")] () => fmt.Sprintf("%#x"u8, reflect.NewAt(reflect.TypeOf((uint64)0), @unsafe.Pointer.FromPinnedBox(Ꮡf)).Elem().Uint()));
    @try("int64 low half as int32", [GoFunc("main.func4")] () => fmt.Sprint(reflect.NewAt(reflect.TypeOf((int32)0), @unsafe.Pointer.FromPinnedBox(Ꮡw)).Elem().Int()));
    @try("struct read as a struct of the same fields", [GoFunc("main.func5")] () => {
        var v = reflect.NewAt(reflect.TypeOf(new vec()), @unsafe.Pointer.FromPinnedBox(Ꮡp)).Elem();
        return fmt.Sprint(v.Field(0).Int(), v.Field(1).Int(), v.Type());
    });
    @try("struct written as a struct of the same fields", [GoFunc("main.func6")] () => {
        reflect.NewAt(reflect.TypeOf(new vec()), @unsafe.Pointer.FromPinnedBox(Ꮡp)).Elem().Field(1).SetInt(9);
        return fmt.Sprint(Ꮡp.Value.A, Ꮡp.Value.B);
    });
    @try("string-holding struct as a struct of the same fields", [GoFunc("main.func7")] () => {
        var v = reflect.NewAt(reflect.TypeOf(new label()), @unsafe.Pointer.FromPinnedBox(Ꮡs)).Elem();
        v.Field(1).SetInt(6);
        return fmt.Sprint(v.Field(0).String(), v.Field(1).Int(), Ꮡs.Value.N);
    });
    @try("int via a Data word read as myInt", [GoFunc("main.func8")] () => fmt.Sprint(reflect.NewAt(reflect.TypeOf((myInt)0), dataOf(Ꮡx)).Elem().Int()));
}

} // end main_package
