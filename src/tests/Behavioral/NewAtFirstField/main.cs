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

public partial struct point {
    public nint A;
    public nint B;
}

partial struct outer {
    public point In;
    public nint Z;
}

partial struct fpair {
    public float64 F;
    public float64 G;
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
    ref var p = ref heap<point>(new point(A: 3, B: 4), out var Ꮡp);
    ref var o = ref heap<outer>(new outer(In: new point(A: 5, B: 6), Z: 7), out var Ꮡo);
    ref var s = ref heap<fpair>(new fpair(F: 1.5D, G: 2D), out var Ꮡs);
    var (pt, ot, st) = (reflect.TypeOf(p), reflect.TypeOf(o), reflect.TypeOf(s));

    var ptʗ1 = pt;
    @try("first field as its struct", [GoFunc("main.func1")] () => fmt.Sprint(reflect.NewAt(ptʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡp.ᏑA)).Elem().Interface()));
    var ptʗ2 = pt;
    @try("first field as its struct via Data", [GoFunc("main.func2")] () => {
        var evalᴛ1 = dataOf(Ꮡp.ᏑA);
        return fmt.Sprint(reflect.NewAt(ptʗ2, evalᴛ1).Elem().Interface());
    });
    var ptʗ3 = pt;
    @try("first field as its struct is the struct", [GoFunc("main.func3")] () => fmt.Sprint(reflect.NewAt(ptʗ3, @unsafe.Pointer.FromPinnedBox(Ꮡp.ᏑA)).Interface()._<ж<point>>() == Ꮡp));
    var ptʗ4 = pt;
    @try("write through the struct read", [GoFunc("main.func4")] () => {
        reflect.NewAt(ptʗ4, @unsafe.Pointer.FromPinnedBox(Ꮡp.ᏑA)).Elem().Field(1).SetInt(9);
        return fmt.Sprint(Ꮡp.Value);
    });
    var ptʗ5 = pt;
    @try("nested first field as the inner struct", [GoFunc("main.func5")] () => {
        var v = reflect.NewAt(ptʗ5, @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑIn.ᏑA));
        return fmt.Sprint(v.Elem().Interface(), " ", v.Interface()._<ж<point>>() == Ꮡo.ᏑIn);
    });
    var otʗ1 = ot;
    @try("nested first field as the outer struct", [GoFunc("main.func6")] () => {
        var v = reflect.NewAt(otʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑIn.ᏑA));
        return fmt.Sprint(v.Elem().Interface(), " ", v.Interface()._<ж<outer>>() == Ꮡo);
    });
    var otʗ2 = ot;
    @try("inner struct as the outer struct", [GoFunc("main.func7")] () => {
        var v = reflect.NewAt(otʗ2, @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑIn));
        v.Elem().Field(1).SetInt(8);
        return fmt.Sprint(Ꮡo.Value);
    });
    @try("float first field as uint64 is the field", [GoFunc("main.func8")] () => fmt.Sprintf("%#x"u8, reflect.NewAt(reflect.TypeOf((uint64)0), @unsafe.Pointer.FromPinnedBox(Ꮡs.ᏑF)).Elem().Uint()));
    var stʗ1 = st;
    @try("float first field as its struct", [GoFunc("main.func9")] () => fmt.Sprint(reflect.NewAt(stʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡs.ᏑF)).Elem().Interface()));
}

} // end main_package
