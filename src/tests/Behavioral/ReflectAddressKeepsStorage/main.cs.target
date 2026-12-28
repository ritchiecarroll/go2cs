namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct pair {
    public nint A, B;
}

partial struct rec {
    public nint N;
    public @string Name;
}

partial struct sliceHeader {
    internal @unsafe.Pointer data;
    internal nint len;
    internal nint cap;
}

internal static any sink;

internal static void churn() {
    for (nint i = 0; i < 2000; i++) {
        var x = Ꮡ(new array<nint>(8));
        x.Value[0] = -1;
        sink = x.OrTypedNil(8L);
    }
    sink = default;
    runtime.GC();
    runtime.GC();
}

internal static @unsafe.Pointer held<T>(T x) {
    x = x.ΔCopy();

    var v = reflect.New(reflect.TypeOf((x.ΔCopy()).OrTypedNilOf()));
    v.Elem().Set(reflect.ValueOf((x).OrTypedNilOf()));
    return v.UnsafePointer();
}

internal static @unsafe.Pointer heldField<T>(T x, nint i) {
    x = x.ΔCopy();

    var v = reflect.New(reflect.TypeOf((x.ΔCopy()).OrTypedNilOf()));
    v.Elem().Set(reflect.ValueOf((x).OrTypedNilOf()));
    return v.Elem().Field(i).UnsafeAddrPointer();
}

internal static sliceHeader Δarray(nint n) {
    var a = reflect.New(reflect.ArrayOf(n, reflect.TypeOf("")));
    return new sliceHeader(data: a.UnsafePointer(), len: 0, cap: n);
}

internal static void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct main_x /*dyn*/ {
    internal nint a;
    internal @string b;
}

internal static void main() {
    @try("write through", [GoFunc("main.func1")] () => {
        @unsafe.Pointer p = held(new pair());
        churn();
        (@unsafe.Pointer.To<pair>(p)).A = 13;
        array<ж<pair>> keep = new(64);
        foreach (var iᴛ1 in range(len(keep))) {
            ref var i = ref heap(new nint(), out var Ꮡi);
            i = iᴛ1;

            keep[i] = Ꮡ(new pair(i, i));
        }
        (@unsafe.Pointer.To<pair>(p)).B = 14;
        nint changed = 0;
        foreach (var i in range(len(keep))) {
            if (keep[i].A != i || keep[i].B != i) {
                changed++;
            }
        }
        return fmt.Sprint(~@unsafe.Pointer.To<pair>(p), " changed=", changed);
    });
    @try("read a struct with a string", [GoFunc("main.func2")] () => {
        @unsafe.Pointer p = held(new rec(9, "nine"));
        churn();
        return ~@unsafe.Pointer.To<rec>(p);
    });
    @try("read a field by UnsafeAddr", [GoFunc("main.func3")] () => {
        @unsafe.Pointer p = heldField(new pair(0, 10), 1);
        churn();
        return ~@unsafe.Pointer.To<nint>(p);
    });
    @try("read a string field by UnsafeAddr", [GoFunc("main.func4")] () => {
        @unsafe.Pointer p = heldField(new rec(0, "eleven"), 1);
        churn();
        return ~@unsafe.Pointer.To<@string>(p);
    });
    @try("grow a slice by its header", [GoFunc("main.func5")] () => {
        ref var s = ref heap<slice<@string>>(out var Ꮡs);
        var h = Δarray(3);
        churn();
        global::go.golib.HeaderStore.Store(Ꮡs.Reinterpret<slice<@string>, sliceHeader>(), h);
        s = append(s, (@string)"a", (@string)"b");
        return fmt.Sprint(s, len(s), cap(s));
    });
    @try("the numbers", [GoFunc("main.func6")] () => {
        ref var x = ref heap<pair>(new pair(1, 2), out var Ꮡx);
        var v = reflect.ValueOf(Ꮡx).Elem();
        var f = v.Field(1);
        var same = slice<bool>([
            (uintptr)f.UnsafeAddrPointer() == f.UnsafeAddr(),
            f.UnsafeAddrPointer() == @unsafe.Pointer.FromPinnedBox(Ꮡx.ᏑB),
            (uintptr)v.Addr().UnsafePointer() == v.Addr().Pointer(),
            v.Addr().UnsafePointer() == @unsafe.Pointer.FromPinnedBox(Ꮡx),
            f.UnsafeAddr() - v.UnsafeAddr() == /* unsafe.Offsetof(x.B) */ (uintptr)8
        ]);
        (@unsafe.Pointer.To<nint>(f.UnsafeAddrPointer())).Value = 20;
        reflect.NewAt(f.Type(), f.UnsafeAddrPointer()).Elem().SetInt(21);
        return fmt.Sprint(same, Ꮡx.Value);
    });
    @try("unexported through its offset", [GoFunc("main.func7")] () => {
        ref var x = ref heap<main_x>(new main_x(1, "b"), out var Ꮡx);
        var v = reflect.ValueOf(Ꮡx).Elem();
        var sf = v.Type().Field(1);
        @unsafe.Pointer p = @unsafe.Add(v.UnsafeAddrPointer(), sf.Offset);
        reflect.NewAt(sf.Type, p).Elem().SetString("c");
        return fmt.Sprint(Ꮡx.Value);
    });
    @try("a slice and a map", [GoFunc("main.func8")] () => {
        var s = slice<nint>([4, 5]);
        var m = new map<nint, nint>{[1] = 1};
        var first = @unsafe.Pointer.To<nint>(reflect.ValueOf(s).UnsafePointer());
        first.Value = 6;
        return fmt.Sprint(s, first == Ꮡ(s, 0), (uintptr)reflect.ValueOf(m).UnsafePointer() == reflect.ValueOf(m).Pointer());
    });
    @try("nil", [GoFunc("main.func9")] () => {
        ж<pair> p = default;
        return reflect.ValueOf(p.OrTypedNil()).UnsafePointer() == nil;
    });
    @try("not addressable", [GoFunc("main.func10")] () => reflect.ValueOf((nint)1).UnsafeAddrPointer());
}

} // end main_package
