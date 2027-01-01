namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct pair {
    public nint A, B;
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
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
    @try("the numbers", [GoFunc("main.func1")] () => {
        ref var x = ref heap<pair>(new pair(1, 2), out var Ꮡx);
        var v = reflect.ValueOf(Ꮡx).Elem();
        var f = v.Field(1);
        var same = slice<bool>([
            (uintptr)(@unsafe.Pointer)f.UnsafeAddr() == f.UnsafeAddr(),
            (@unsafe.Pointer)f.UnsafeAddr() == @unsafe.Pointer.FromPinnedBox(Ꮡx.ᏑB),
            (uintptr)(@unsafe.Pointer)v.Addr().Pointer() == v.Addr().Pointer(),
            (@unsafe.Pointer)v.Addr().Pointer() == @unsafe.Pointer.FromPinnedBox(Ꮡx),
            f.UnsafeAddr() - v.UnsafeAddr() == /* unsafe.Offsetof(x.B) */ (uintptr)8
        ]);
        (@unsafe.Pointer.To<nint>((@unsafe.Pointer)f.UnsafeAddr())).Value = 20;
        reflect.NewAt(f.Type(), (@unsafe.Pointer)f.UnsafeAddr()).Elem().SetInt(21);
        return fmt.Sprint(same, Ꮡx.Value);
    });
    @try("unexported through its offset", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func2")] () => {
        ref var x = ref heap<main_x>(new main_x(1, "b"), out var Ꮡx);
        var v = reflect.ValueOf(Ꮡx).Elem();
        var sf = v.Type().Field(1);
        @unsafe.Pointer p = @unsafe.Add((@unsafe.Pointer)v.UnsafeAddr(), sf.Offset);
        reflect.NewAt(sf.Type, p).Elem().SetString("c");
        return fmt.Sprint(Ꮡx.Value);
    });
    @try("a slice and a map", [GoFunc("main.func3")] () => {
        var s = slice<nint>([4, 5]);
        var m = new map<nint, nint>{[1] = 1};
        var first = @unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(s).Pointer());
        first.Value = 6;
        return fmt.Sprint(s, first == Ꮡ(s, 0), (uintptr)(@unsafe.Pointer)reflect.ValueOf(m).Pointer() == reflect.ValueOf(m).Pointer());
    });
    @try("moved by unsafe.Add, against the variable's number", [GoFunc("main.func4")] () => {
        ref var x = ref heap(new array<int32>(4), out var Ꮡx);
        var number = (uintptr)Ꮡx;
        var q = @unsafe.Pointer.To<int32>((@unsafe.Pointer)(number + 4));
        var v = reflect.ValueOf(Ꮡx).Elem();
        var same = slice<bool>([]);
        foreach (var (_, p) in range(slice<ж<int32>>([
            @unsafe.Pointer.To<int32>(@unsafe.Add(v.Index(3).Addr().UnsafePointer(), -8)),
            @unsafe.Pointer.To<int32>(@unsafe.Add((@unsafe.Pointer)v.Index(3).Addr().Pointer(), -8)),
            @unsafe.Pointer.To<int32>(@unsafe.Add(v.Addr().UnsafePointer(), 4))
        ]))) {
            same = append(same, p == q, new map<ж<int32>, bool>{[p] = true}[q], @unsafe.Pointer.FromPinnedBox(p) == @unsafe.Pointer.FromPinnedBox(q),
                new map<@unsafe.Pointer, bool>{[@unsafe.Pointer.FromPinnedBox(p)] = true}[@unsafe.Pointer.FromPinnedBox(q)]);
        }
        return fmt.Sprint(same);
    });
    @try("nil", [GoFunc("main.func5")] () => {
        ж<pair> p = default;
        return (@unsafe.Pointer)reflect.ValueOf(p.OrTypedNil()).Pointer() == nil;
    });
    @try("not addressable", [GoFunc("main.func6")] () => (@unsafe.Pointer)reflect.ValueOf((nint)1).UnsafeAddr());
    refusals();
}

partial struct named /*@string*/;

internal static void refusals() {
    ref var x = ref heap<pair>(new pair(1, 2), out var Ꮡx);
    ref var held = ref heap<any>(out var Ꮡheld);
    held = (nint)1;
    var values = slice<reflect.Value>([
        new(), reflect.ValueOf(true), reflect.ValueOf((nint)7), reflect.ValueOf((int8)7), reflect.ValueOf((int16)7), reflect.ValueOf((int32)7),
        reflect.ValueOf((int64)7), reflect.ValueOf((nuint)7), reflect.ValueOf((uint8)7), reflect.ValueOf((uint16)7), reflect.ValueOf((uint32)7),
        reflect.ValueOf((uint64)7), reflect.ValueOf((uintptr)7), reflect.ValueOf((float32)7F), reflect.ValueOf(7.5D), reflect.ValueOf((complex64)7F),
        reflect.ValueOf(7D.i()), reflect.ValueOf(array<nint>([1, 2])), reflect.ValueOf(new channel<nint>(0)), reflect.ValueOf(main), reflect.ValueOf(Ꮡheld).Elem(),
        reflect.ValueOf(new map<nint, nint>{[1] = 1}), reflect.ValueOf(Ꮡx), reflect.ValueOf(slice<nint>([1])), reflect.ValueOf("s"), reflect.ValueOf(x),
        reflect.ValueOf(@unsafe.Pointer.FromPinnedBox(Ꮡx)), reflect.ValueOf((named)(@string)"n"), reflect.ValueOf(Ꮡx).Elem().Field(0),
        reflect.ValueOf((channel<nint>)(default)), reflect.ValueOf(((Action)(default)).OrTypedNilFunc()), reflect.ValueOf((map<nint, nint>)default), reflect.ValueOf(slice<nint>(default)),
        reflect.ValueOf(@unsafe.Pointer.OrTypedNil((@unsafe.Pointer)default))
    ]);
    foreach (var (_, vᴛ1) in range(values)) {
        ref var v = ref heap(new reflect.Value(), out var Ꮡv);
        v = vᴛ1;

        @string kind = v.Kind().String();
        var vʗ1 = v;
        @try(kind + " Pointer"u8, [GoFunc("refusals.func1")] () => vʗ1.Pointer() != 0);
        var vʗ2 = v;
        @try(kind + " UnsafePointer"u8, [GoFunc("refusals.func2")] () => vʗ2.UnsafePointer() != nil);
        var vʗ3 = v;
        @try(kind + " unsafe.Pointer(Pointer)"u8, [GoFunc("refusals.func3")] () => (@unsafe.Pointer)vʗ3.Pointer() != nil);
    }
}

} // end main_package
