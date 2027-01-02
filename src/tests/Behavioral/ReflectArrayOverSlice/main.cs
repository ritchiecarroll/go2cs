namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct S {
    public int32 A;
    public @string B;
}

internal static partial void @try(@string name, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            fmt.Println("PANIC", s.slice(0, min(len(s), 200)));
        }
    }, ref ᒐ);
    fmt.Print(name, ": ");
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void number<T, Tᴺ>(@string name, slice<T> s, T w) {
    w = w.ΔCopy();

    var sʗ1 = s;
    @try(name + " number"u8, [GoFunc("number[...].func1")] () => {
        var t = reflect.TypeFor<Tᴺ>();
        var p = reflect.NewAt(t, (@unsafe.Pointer)reflect.ValueOf(sʗ1).Pointer());
        fmt.Println(p.Elem().Interface());
        p.Elem().Set(reflect.ValueOf((w.ΔCopy()).OrTypedNilOf()));
        var evalᴛ1 = p.Interface();
        fmt.Println((sʗ1[0].ΔCopy()).OrTypedNilOf(), AreEqual(evalᴛ1, ((any)(Ꮡ(sʗ1, 0)))));
    });
    var sʗ2 = s;
    @try(name + " number, direct"u8, [GoFunc("number[...].func2")] () => {
        var p = @unsafe.Pointer.To<T>((@unsafe.Pointer)reflect.ValueOf(sʗ2).Pointer());
        fmt.Println((p.ValueSlot.ΔCopy()).OrTypedNilOf(), p == Ꮡ(sʗ2, 0));
    });
    var sʗ3 = s;
    @try(name + " next"u8, [GoFunc("number[...].func3")] () => {
        var p = @unsafe.Pointer.To<T>((@unsafe.Pointer)(reflect.ValueOf(sʗ3).Pointer() + @unsafe.Sizeof(sʗ3[0])));
        fmt.Println((p.ValueSlot.ΔCopy()).OrTypedNilOf(), p == Ꮡ(sʗ3, 1));
    });
    var sʗ4 = s;
    @try(name + " pointer's number"u8, [GoFunc("number[...].func4")] () => {
        var p = reflect.NewAt(reflect.TypeFor<Tᴺ>(), (@unsafe.Pointer)reflect.ValueOf(Ꮡ(sʗ4, 1)).Pointer());
        fmt.Println(p.Elem().Interface());
    });
    var sʗ5 = s;
    @try(name + " UnsafeAddr"u8, [GoFunc("number[...].func5")] () => {
        var p = reflect.NewAt(reflect.TypeFor<Tᴺ>(), (@unsafe.Pointer)reflect.ValueOf(sʗ5).Index(1).UnsafeAddr());
        fmt.Println(p.Elem().Interface());
    });
}

internal static void views(@string name, any s, reflect.Type t, any w) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(s), out var Ꮡv);
    var vʗ1 = v;
    @try(name + " pointer"u8, [GoFunc("views.func1")] () => {
        var a = reflect.NewAt(t, vʗ1.UnsafePointer()).Elem();
        fmt.Println(a.Interface(), a.Len());
        a.Index(1).Set(reflect.ValueOf(w));
        fmt.Println(s);
    });
    var vʗ2 = v;
    @try(name + " element"u8, [GoFunc("views.func2")] () => {
        var a = reflect.NewAt(t, vʗ2.Index(1).Addr().UnsafePointer()).Elem();
        fmt.Println(a.Interface(), a.Len());
        a.Index(1).Set(reflect.ValueOf(w));
        fmt.Println(s);
    });
    var vʗ3 = v;
    @try(name + " convert"u8, [GoFunc("views.func3")] () => {
        var a = vʗ3.Slice(0, 2).Convert(reflect.PointerTo(t)).Elem();
        a.Index(0).Set(reflect.ValueOf(w));
        fmt.Println(s, a.Interface());
    });
    var vʗ4 = v;
    @try(name + " array of the slice"u8, [GoFunc("views.func4")] () => {
        var a = vʗ4.Slice(1, 3).Convert(t);
        fmt.Println(a.Interface());
    });
}

internal partial struct main_h /*dyn*/ {
    public nint N;
    public array<@string> A = new(3);
}

internal static void main() {
    number<nint, nint>("int", slice<nint>([1, 2, 3]), 9);
    number<byte, byte>("byte", slice<byte>([1, 2, 3]), (byte)9);
    number<float64, float64>("float", slice<float64>([1D, 2D, 3D]), (float64)9D);
    number<@string, @string>("string", slice<@string>(["a", "b", "c"]), (@string)"z");
    number<S, S>("struct", slice<S>([new(1, "a"), new(2, "b"), new(3, "c")]), new S(9, "z"));
    @try("string's bytes", [GoFunc("main.func1")] () => {
        @string s = "hello";
        var p = reflect.NewAt(reflect.TypeFor<byte>(), (@unsafe.Pointer)reflect.ValueOf(s).Pointer());
        fmt.Println(p.Elem().Interface());
    });
    views("int", slice<nint>([1, 2, 3]), reflect.TypeOf(new nint[]{}.array(2)), (nint)9);
    views("byte", slice<byte>([1, 2, 3]), reflect.TypeOf(new byte[]{}.array(2)), (byte)9);
    views("string", slice<@string>(["a", "b", "c"]), reflect.TypeOf(new @string[]{}.array(2)), "z");
    views("struct", slice<S>([new(1, "a"), new(2, "b"), new(3, "c")]), reflect.TypeOf(new S[]{}.array(2)), new S(9, "z"));
    ref var x = ref heap<nint>(out var Ꮡx);
    x = 1;
    ref var y = ref heap<nint>(out var Ꮡy);
    y = 2;
    @try("pointers", [GoFunc("main.func2")] () => {
        var s = slice<ж<nint>>([Ꮡx, Ꮡy]);
        var a = reflect.NewAt(reflect.TypeOf(new ж<nint>[]{}.array(2)), reflect.ValueOf(s).UnsafePointer()).Elem();
        a.Index(1).Interface()._<ж<nint>>().Value = 5;
        fmt.Println(Ꮡx.Value, Ꮡy.Value);
    });
    @try("TypeFor", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func3")] () => {
        var s = slice<nint>([1, 2, 3]);
        var t = reflect.TypeOf(ж<array<nint>>.NilBoxOfDims(3L)).Elem();
        fmt.Println(t, t.Len());
        fmt.Println(reflect.NewAt(t, reflect.ValueOf(s).UnsafePointer()).Elem().Interface());
    });
    @try("ArrayOf", [GoFunc("main.func4")] () => {
        var s = slice<nint>([1, 2, 3]);
        var t = reflect.ArrayOf(3, reflect.TypeFor<nint>());
        fmt.Println(reflect.NewAt(t, @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0))).Elem().Interface());
    });
    @try("direct", [GoFunc("main.func5")] () => {
        var s = slice<@string>(["a", "b"]);
        var p = array<@string>.AliasPointer(Ꮡ(s, 0), 2);
        p.Value[1] = "q";
        var q = @unsafe.Pointer.ToArrayOf<@string>(reflect.ValueOf(s).UnsafePointer(), 2);
        q.Value[0] = "r";
        fmt.Println(s, p.Value);
    });
    @try("other length", [GoFunc("main.func6")] () => {
        ref var a = ref heap<array<nint>>(array<nint>([1, 2, 3, 4]), out var Ꮡa);
        var v = reflect.NewAt(reflect.TypeOf(new nint[]{}.array(2)), @unsafe.Pointer.FromPinnedBox(Ꮡa)).Elem();
        fmt.Println(v.Interface(), v.Len());
        ref var b = ref heap<array<@string>>(array<@string>(["a", "b", "c", "d"]), out var Ꮡb);
        var w = reflect.NewAt(reflect.TypeOf(new @string[]{}.array(2)), @unsafe.Pointer.FromPinnedBox(Ꮡb)).Elem();
        fmt.Println(w.Interface(), w.Len());
        w.Set(reflect.ValueOf(array<@string>(["y", "z"])));
        fmt.Println(Ꮡb.Value);
    });
    @try("named", [GoFunc("main.func7")] () => {
        var s = slice<@string>(["a", "b", "c"]);
        var v = reflect.NewAt(reflect.TypeOf(new pair(new @string[2].array())), reflect.ValueOf(s).Index(1).Addr().UnsafePointer());
        var p = v.Interface()._<ж<pair>>();
        p.Value[1] = "q";
        fmt.Println(s, v.Type(), p.Value.Clone());
        var n = slice<nint>([1, 2, 3]);
        var m = reflect.NewAt(reflect.TypeOf(new ints(new nint[2].array())), reflect.ValueOf(n).UnsafePointer()).Interface()._<ж<ints>>();
        m.Value[1] = 7;
        fmt.Println(n, m.Value);
    });
    @try("nested", [GoFunc("main.func8")] () => {
        var s = GoReflect.WithElemDims(new array<@string>[]{array<@string>(["a", "b"]), array<@string>(["c", "d"]), array<@string>(["e", "f"])}.slice(), 2);
        var v = reflect.NewAt(reflect.TypeOf(new array<@string>[]{}.array(2, () => new(2))), reflect.ValueOf(s.OrTypedNil(2L)).UnsafePointer()).Elem();
        v.Index(1).Index(0).SetString("q");
        fmt.Println(s.OrTypedNil(2L), v.Interface());
        var w = reflect.NewAt(reflect.TypeOf(new @string[]{}.array(2)), reflect.ValueOf(s.OrTypedNil(2L)).UnsafePointer()).Elem();
        w.Index(1).SetString("r");
        fmt.Println(s.OrTypedNil(2L), w.Interface());
        var xΔ1 = @unsafe.Pointer.ToArrayOf<array<@string>>(reflect.ValueOf(s.OrTypedNil(2L)).UnsafePointer(), 2, 2);
        xΔ1.Value[0][0] = "t";
        fmt.Println(s.OrTypedNil(2L));
    });
    @try("stepped", [GoFunc("main.func9")] () => {
        var s = slice<@string>(["a", "b", "c", "d"]);
        @unsafe.Pointer p = @unsafe.Add(reflect.ValueOf(s).UnsafePointer(), /* unsafe.Sizeof(s[0]) */ (uintptr)16);
        var a = @unsafe.Pointer.ToArrayOf<@string>(p, 2);
        a.Value[1] = "q";
        var v = reflect.NewAt(reflect.TypeOf(new @string[]{}.array(2)), p).Elem();
        v.Index(0).SetString("r");
        var evalᴛ1 = v.Interface();
        fmt.Println(s, a.Value.Clone(), evalᴛ1);
        var n = slice<int32>([1, 2, 3, 4]);
        p = @unsafe.Add(reflect.ValueOf(n).UnsafePointer(), 4);
        var b = @unsafe.Pointer.ToArray<int32>(p, 2);
        b.ElementRef(1) = 9;
        v = reflect.NewAt(reflect.TypeOf(new int32[]{}.array(2)), p).Elem();
        v.Index(0).SetInt(8);
        var evalᴛ2 = v.Interface();
        fmt.Println(n, b.Value.Clone(), evalᴛ2);
    });
    @try("number", [GoFunc("main.func10")] () => {
        var s = slice<@string>(["a", "b", "c", "d"]);
        var a = @unsafe.Pointer.ToArrayOf<@string>((@unsafe.Pointer)reflect.ValueOf(s).Pointer(), 2);
        a.Value[1] = "q";
        var v = reflect.NewAt(reflect.TypeOf(new @string[]{}.array(2)), (@unsafe.Pointer)(reflect.ValueOf(s).Pointer() + 2 * /* unsafe.Sizeof(s[0]) */ (uintptr)16)).Elem();
        v.Index(1).SetString("r");
        var evalᴛ3 = v.Interface();
        fmt.Println(s, a.Value.Clone(), evalᴛ3);
        var n = slice<int32>([1, 2, 3, 4]);
        var b = @unsafe.Pointer.ToArray<int32>((@unsafe.Pointer)(reflect.ValueOf(n).Pointer() + 4), 2);
        b.ElementRef(1) = 9;
        v = reflect.NewAt(reflect.TypeOf(new int32[]{}.array(2)), (@unsafe.Pointer)reflect.ValueOf(n).Pointer()).Elem();
        v.Index(0).SetInt(8);
        var evalᴛ4 = v.Interface();
        fmt.Println(n, b.Value.Clone(), evalᴛ4);
        var c = @unsafe.Pointer.View<int32>((@unsafe.Pointer)reflect.ValueOf(n).Pointer(), 0, 4, 4, 1048576);
        c[3] = 5;
        fmt.Println(n, c);
    });
    @try("empty", [GoFunc("main.func11")] () => {
        var s = slice<@string>([]);
        fmt.Println(reflect.NewAt(reflect.TypeOf(new @string[]{}.array()), reflect.ValueOf(s).UnsafePointer()).Elem().Len());
        fmt.Println(reflect.NewAt(reflect.TypeOf(new @string[]{}.array(2)), nil).IsNil());
    });
    @try("field", [GoFunc("main.func12")] () => {
        ref var h = ref heap<main_h>(new main_h(1, array<@string>(["a", "b", "c"])), out var Ꮡh);
        @unsafe.Pointer p = reflect.ValueOf(Ꮡh).Elem().Field(1).Index(1).Addr().UnsafePointer();
        var v = reflect.NewAt(reflect.TypeOf(new @string[]{}.array(2)), p).Elem();
        v.Index(1).SetString("z");
        var evalᴛ5 = v.Interface();
        fmt.Println(Ꮡh.Value.ΔClone(), evalᴛ5);
    });
    @try("laid", laid);
    @try("rows", rows);
    @try("longer", longer);
    @try("moved", moved);
    @try("places", places);
    @try("crew", crew);
    @try("named", named);
}

partial struct pair /*[2]@string*/;
partial struct ints /*[2]nint*/;

} // end main_package
