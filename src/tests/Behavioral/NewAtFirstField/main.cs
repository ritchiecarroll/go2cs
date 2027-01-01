namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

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

public partial struct vec {
    public nint X;
    public nint Y;
}

partial struct ovec {
    public vec V;
    public nint W;
}

partial struct named {
    public @string Name;
    public nint N;
}

public partial struct label {
    public @string Text;
    public nint Count;
}

public partial struct message {
    public ж<nint> ID;
    public slice<@string> Tags;
    public ж<label> Next;
}

partial struct holder {
    public @string Name;
    public message Msg;
    public slice<nint> Tail;
}

internal static partial void @try(@string name, Func<@string> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Printf("%s: panic: %v\n"u8, name, r);
        }
    }, ref ᒐ);
    fmt.Printf("%s: %s\n"u8, name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var p = ref heap<point>(new point(A: 3, B: 4), out var Ꮡp);
    ref var o = ref heap<outer>(new outer(In: new point(A: 5, B: 6), Z: 7), out var Ꮡo);
    ref var s = ref heap<fpair>(new fpair(F: 1.5D, G: 2D), out var Ꮡs);
    ref var n = ref heap<named>(new named(Name: "go", N: 5), out var Ꮡn);
    var (pt, ot, st, nt) = (reflect.TypeOf(p), reflect.TypeOf(o), reflect.TypeOf(s), reflect.TypeOf(n));
    var (vt, ovt, lt) = (reflect.TypeOf(new vec()), reflect.TypeOf(new ovec()), reflect.TypeOf(new label()));

    var ptʗ1 = pt;
    @try("first field as its struct", [GoFunc("main.func1")] () => fmt.Sprint(reflect.NewAt(ptʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡp.ᏑA)).Elem().Interface()));
    var ptʗ2 = pt;
    @try("first field as its struct via Data", [GoFunc("main.func2")] () => fmt.Sprint(reflect.NewAt(ptʗ2, dataOf(Ꮡp.ᏑA)).Elem().Interface()));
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
    var vtʗ1 = vt;
    @try("first field as a struct of the same fields", [GoFunc("main.func10")] () => {
        var v = reflect.NewAt(vtʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡp.ᏑA)).Elem();
        v.Field(1).SetInt(4);
        return fmt.Sprint(v.Interface(), " ", Ꮡp.Value);
    });
    var ovtʗ1 = ovt;
    @try("nested first field as an outer of the same fields", [GoFunc("main.func11")] () => {
        var v = reflect.NewAt(ovtʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡo.ᏑIn.ᏑA)).Elem();
        v.Field(1).SetInt(7);
        return fmt.Sprint(v.Interface(), " ", Ꮡo.Value);
    });
    var ntʗ1 = nt;
    @try("string first field as its struct", [GoFunc("main.func12")] () => {
        var v = reflect.NewAt(ntʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡn.ᏑName));
        return fmt.Sprint(v.Elem().Interface(), " ", v.Interface()._<ж<named>>() == Ꮡn);
    });
    var ltʗ1 = lt;
    @try("string first field as a struct of the same fields", [GoFunc("main.func13")] () => {
        var v = reflect.NewAt(ltʗ1, @unsafe.Pointer.FromPinnedBox(Ꮡn.ᏑName)).Elem();
        v.Field(1).SetInt(6);
        return fmt.Sprint(v.Interface(), " ", Ꮡn.Value);
    });

    ref var id = ref heap<nint>(7, out var Ꮡid);
    var h = Ꮡ(new holder(Name: "h", Msg: new message(ID: Ꮡid, Tags: ["a", "b"], Next: Ꮡ(new label(Text: "t", Count: 1)))));
    var hʗ1 = h;
    @try("fields of a struct held by value", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func14")] () => {
        var mt = reflect.TypeOf(hʗ1.Msg);
        @unsafe.Pointer @base = @unsafe.Pointer.FromPinnedBox(hʗ1.ᏑMsg);
        @string @out = "";
        for (nint i = 0; i < mt.NumField(); i++) {
            var f = mt.Field(i);
            var v = reflect.NewAt(f.Type, @unsafe.Add(@base, f.Offset)).Elem();
            @out += fmt.Sprint(f.Name, " ", v.IsNil(), " ");
            if (f.Name == "Tags"u8) {
                v.Set(reflect.Append(v, reflect.ValueOf("c")));
            }
        }
        return @out + fmt.Sprint(hʗ1.Msg.Tags);
    });
}

} // end main_package
