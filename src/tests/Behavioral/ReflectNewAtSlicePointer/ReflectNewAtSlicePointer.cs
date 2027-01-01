namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

partial struct node {
    internal ж<node> next;
    internal nint v;
}

partial struct names /*[]@string*/;
partial struct text /*@string*/;
partial struct flat {
    internal int32 a, b;
}

internal static partial any first(any s) {
    var v = reflect.ValueOf(s);
    return reflect.NewAt(v.Type().Elem(), v.UnsafePointer()).Elem().Interface();
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "panic:", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string abcˢ = "abc"u8;

internal partial struct main_w /*dyn*/ {
    internal ж<nint> p;
    internal array<int32> a = new(4);
}

internal partial struct main_wᴛ1 /*dyn*/ {
    public slice<@string> S;
}

internal static partial void main() {
    ref var x = ref heap<nint>(7, out var Ꮡx);
    var evalᴛ1 = first(slice<nint>([5, 6]));
    var evalᴛ2 = first(slice<@string>(["a"]));
    var evalᴛ3 = first(slice<ж<nint>>([Ꮡx]));
    var evalᴛ4 = first(slice<node>([new(nil, 3)]));
    var evalᴛ5 = evalᴛ4._<node>();
    var evalᴛ6 = first(slice<any>([(@string)"q"]));
    var evalᴛ7 = slice<byte>("h"u8);
    var evalᴛ8 = first(evalᴛ7);
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3._<ж<nint>>().Value, evalᴛ5.v, evalᴛ6, evalᴛ8);
    foreach (var (_, sΔ1) in range(slice<any>([slice<ж<nint>>(default), slice<ж<nint>>([]), slice<@string>([]), slice<node>([]), slice<nint>([]), new slice<node>(0, 3), slice<ж<nint>>([Ꮡx])[..0], slice<ж<nint>>([Ꮡx])[1..]]))) {
        var vΔ1 = reflect.ValueOf(sΔ1);
        var pΔ1 = reflect.NewAt(vΔ1.Type().Elem(), vΔ1.UnsafePointer());
        fmt.Println(pΔ1.Type(), pΔ1.IsNil(), vΔ1.Len(), vΔ1.Cap());
    }
    var s = slice<nint>([5, 6]);
    var v = reflect.ValueOf(s);
    reflect.NewAt(v.Type().Elem(), @unsafe.Add(v.UnsafePointer(), 8)).Elem().SetInt(9);
    fmt.Println(s);
    var n = slice<node>([new(nil, 3)]);
    reflect.NewAt(reflect.TypeOf(new node()), reflect.ValueOf(n).UnsafePointer()).Interface()._<ж<node>>().v = 8;
    fmt.Println(n[0].v);

    var sʗ1 = s;
    @try("conv int", [GoFunc("main.func1")] () => {
        var pΔ2 = @unsafe.Pointer.To<nint>(reflect.ValueOf(sʗ1).UnsafePointer());
        pΔ2.Value = 4;
        return sʗ1;
    });
    var nʗ1 = n;
    @try("conv node", [GoFunc("main.func2")] () => {
        var pΔ3 = @unsafe.Pointer.To<node>(reflect.ValueOf(nʗ1).UnsafePointer());
        pΔ3.v++;
        return nʗ1[0].v;
    });
    var m = slice<node>([new(nil, 1), new(nil, 2), new(nil, 3)]);
    var mʗ1 = m;
    @try("step node", [GoFunc("main.func3")] () => {
        var pΔ4 = @unsafe.Pointer.To<node>(@unsafe.Add(reflect.ValueOf(mʗ1).UnsafePointer(), 2 * /* unsafe.Sizeof(node{}) */ (uintptr)16));
        pΔ4.v = 30;
        return mʗ1[2].v;
    });
    var mʗ2 = m;
    @try("step newat node", [GoFunc("main.func4")] () => {
        var pΔ5 = reflect.NewAt(reflect.TypeOf(new node()), @unsafe.Add(reflect.ValueOf(mʗ2).UnsafePointer(), /* unsafe.Sizeof(node{}) */ (uintptr)16));
        pΔ5.Elem().Field(1);
        pΔ5.Interface()._<ж<node>>().v = 20;
        return mʗ2[1].v;
    });
    var q = new names(new @string[]{"a", "b", "c"}.slice());
    var qʗ1 = q;
    @try("named", [GoFunc("main.func5")] () => {
        (@unsafe.Pointer.To<@string>(reflect.ValueOf(qʗ1[1..]).UnsafePointer())).Value = "B";
        return qʗ1;
    });
    var qʗ2 = q;
    @try("named newat", [GoFunc("main.func6")] () => {
        reflect.NewAt(reflect.TypeFor<@string>(), reflect.ValueOf(qʗ2[2..]).UnsafePointer()).Elem().SetString("C");
        return qʗ2;
    });
    ref var a = ref heap<array<int32>>(array<int32>([1, 2, 3, 4]), out var Ꮡa);
    var aʗ1 = a;
    @try("array", [GoFunc("main.func7")] () => {
        (@unsafe.Pointer.To<int32>(reflect.ValueOf(aʗ1[2..]).UnsafePointer())).Value = 33;
        return aʗ1.Clone();
    });
    @try("array field", [GoFunc("main.func8")] () => {
        main_w w = new();
        (@unsafe.Pointer.To<int32>(reflect.ValueOf(w.a[1..]).UnsafePointer())).Value = 7;
        return w.a.Clone();
    });
    @try("addressable", [GoFunc("main.func9")] () => {
        ref var w = ref heap<main_wᴛ1>(new main_wᴛ1(["x", "y"]), out var Ꮡw);
        (@unsafe.Pointer.To<@string>(reflect.ValueOf(Ꮡw).Elem().Field(0).UnsafePointer())).Value = "X";
        return Ꮡw.Value.S;
    });
    var b = slice<byte>("hello"u8);
    var bʗ1 = b;
    @try("bytes", [GoFunc("main.func10")] () => @unsafe.String(@unsafe.Pointer.To<byte>(reflect.ValueOf(bʗ1).UnsafePointer()), 3));
    var bʗ2 = b;
    @try("bytes slice", [GoFunc("main.func11")] () => {
        @unsafe.Slice(@unsafe.Pointer.To<byte>(reflect.ValueOf(bʗ2).UnsafePointer()), 5)[1] = (byte)'E';
        return (@string)bʗ2;
    });
    var bʗ3 = b;
    @try("bytes array", [GoFunc("main.func12")] () => @unsafe.Pointer.LoadArray<byte>(reflect.ValueOf(bʗ3).UnsafePointer(), 4));
    var bʗ4 = b;
    @try("bytes u32", [GoFunc("main.func13")] () => ~@unsafe.Pointer.To<uint32>(reflect.ValueOf(bʗ4).UnsafePointer()));
    var f = slice<flat>([new(1, 2), new(3, 4)]);
    var fʗ1 = f;
    @try("flat", [GoFunc("main.func14")] () => ~@unsafe.Pointer.To<int32>(@unsafe.Add(reflect.ValueOf(fʗ1).UnsafePointer(), 12)));
    var fʗ2 = f;
    @try("flat newat", [GoFunc("main.func15")] () => reflect.NewAt(reflect.TypeFor<int32>(), @unsafe.Add(reflect.ValueOf(fʗ2).UnsafePointer(), 4)).Elem().Int());
    var mʗ3 = m;
    @try("node first field", [GoFunc("main.func16")] () => ~@unsafe.Pointer.To<ж<node>>(reflect.ValueOf(mʗ3).UnsafePointer()) == nil);

    @string h = "hello";
    @try("string byte", [GoFunc("main.func17")] () => ~@unsafe.Pointer.To<byte>(reflect.ValueOf(h).UnsafePointer()));
    @try("string newat", [GoFunc("main.func18")] () => first2(h));
    @try("string step", [GoFunc("main.func19")] () => ~@unsafe.Pointer.To<byte>(@unsafe.Add(reflect.ValueOf(h).UnsafePointer(), 4)));
    @try("string text", [GoFunc("main.func20")] () => @unsafe.String(@unsafe.Pointer.To<byte>(reflect.ValueOf((text)(@string)abcˢ).UnsafePointer()), 3));
    @try("string sub", [GoFunc("main.func21")] () => ~@unsafe.Pointer.To<byte>(reflect.ValueOf(h[1..]).UnsafePointer()));
    @try("string empty", [GoFunc("main.func22")] () => reflect.NewAt(reflect.TypeFor<byte>(), reflect.ValueOf("").UnsafePointer()).Type());
    @try("string data", [GoFunc("main.func23")] () => reflect.ValueOf(h).UnsafePointer() == @unsafe.Pointer.FromPinnedBox(@unsafe.StringData(h)));

    foreach (var (_, e) in range(slice<any>([s, n, q, b, slice<any>([(nint)1]), slice<ж<nint>>([Ꮡx]), f]))) {
        var vΔ2 = reflect.ValueOf(e);
        fmt.Println((uintptr)vΔ2.UnsafePointer() == vΔ2.Pointer(), vΔ2.UnsafePointer() == vΔ2.UnsafePointer(), vΔ2.UnsafePointer() == vΔ2.Index(0).Addr().UnsafePointer(), vΔ2.UnsafePointer() == vΔ2.Slice(0, 1).UnsafePointer());
    }
    fmt.Println(reflect.ValueOf(s).UnsafePointer() == @unsafe.Pointer.FromPinnedBox(Ꮡ(s, 0)), reflect.ValueOf(n).UnsafePointer() == @unsafe.Pointer.FromPinnedBox(Ꮡ(n, 0)), reflect.ValueOf(q).UnsafePointer() == @unsafe.Pointer.FromPinnedBox(Ꮡ(q, 0)));
    fmt.Println(reflect.ValueOf(slice<nint>(default)).UnsafePointer() == nil, reflect.ValueOf(slice<node>(default)).UnsafePointer() == nil, reflect.ValueOf(slice<nint>([])).UnsafePointer() == nil);

    @unsafe.Pointer p = func([GoFunc("main.func24")] @unsafe.Pointer () => {
        return reflect.ValueOf(slice<node>([new(nil, 11), new(nil, 12)])).UnsafePointer();
    })();
    @unsafe.Pointer i = func([GoFunc("main.func25")] @unsafe.Pointer () => {
        return reflect.ValueOf(slice<nint>([21, 22])).UnsafePointer();
    })();
    foreach (var _ᴛ1 in range(3)) {
        runtime.GC();
        _ = new slice<byte>((1 << 20));
    }
    @try("kept", [GoFunc("main.func26")] () => slice<nint>([(@unsafe.Pointer.To<node>(p)).v, ~@unsafe.Pointer.To<nint>(i), ~@unsafe.Pointer.To<nint>(@unsafe.Add(i, 8))]));

    @try("arrays", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func27")] () => {
        var w = GoReflect.WithElemDims(new array<nint>[]{array<nint>([1, 2]), array<nint>([3, 4])}.slice(), 2);
        @unsafe.Pointer.ElementRef<nint>(@unsafe.Add(reflect.ValueOf(w.OrTypedNil(2L)).UnsafePointer(), 16), 1, 2) = 40;
        reflect.NewAt(reflect.TypeOf(w.OrTypedNil(2L)).Elem(), reflect.ValueOf(w.OrTypedNil(2L)).UnsafePointer()).Elem().Index(0).SetInt(10);
        return w.OrTypedNil(2L);
    });
    @try("slices", [GoFunc("main.func28")] () => {
        var w = slice<slice<nint>>([[1], [2]]);
        (@unsafe.Pointer.To<slice<nint>>(@unsafe.Add(reflect.ValueOf(w).UnsafePointer(), /* unsafe.Sizeof(w[0]) */ (uintptr)24))).ValueSlot = [3, 4];
        return w;
    });
    @try("anys", [GoFunc("main.func29")] () => {
        var w = slice<any>([(nint)1, (@string)"b"]);
        (@unsafe.Pointer.To<any>(reflect.ValueOf(w).UnsafePointer())).ValueSlot = 2.5D;
        return w;
    });
    @try("funcs", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func30")] () => {
        var w = new Func<nint>[]{[GoFunc("main.func30.1")] () => 3}.slice();
        return (@unsafe.Pointer.To<Func<nint>>(reflect.ValueOf(w).UnsafePointer())).ValueSlot();
    });
    @try("no size", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func31")] () => first(slice<EmptyStruct>([new(), new()])));

    var seen = new map<@unsafe.Pointer, nint>{[reflect.ValueOf(m).UnsafePointer()] = 1};
    var evalᴛ9 = reflect.ValueOf(m);
    var evalᴛ10 = evalᴛ9.UnsafePointer();
    var evalᴛ11 = m[1..];
    var evalᴛ12 = reflect.ValueOf(evalᴛ11);
    var evalᴛ13 = evalᴛ12.UnsafePointer();
    fmt.Println(seen[evalᴛ10], seen[evalᴛ13]);

    var z = new slice<node>(0, 3);
    var zʗ1 = z;
    @try("len 0", [GoFunc("main.func32")] () => {
        (@unsafe.Pointer.To<node>(reflect.ValueOf(zʗ1).UnsafePointer())).v = 5;
        return zʗ1[..1][0].v;
    });
    var zi = new slice<nint>(0, 3);
    var ziʗ1 = zi;
    @try("len 0 int", [GoFunc("main.func33")] () => {
        reflect.NewAt(reflect.TypeFor<nint>(), reflect.ValueOf(ziʗ1).UnsafePointer()).Elem().SetInt(6);
        return ziʗ1[..1];
    });
    var zʗ2 = z;
    @try("number", [GoFunc("main.func34")] () => reflect.NewAt(reflect.TypeFor<node>(), (@unsafe.Pointer)reflect.ValueOf(zʗ2.slice(0, 0, 0)).Pointer()).Type());
    @try("number int", [GoFunc("main.func35")] () => reflect.NewAt(reflect.TypeFor<nint>(), (@unsafe.Pointer)reflect.ValueOf(slice<nint>([])).Pointer()).Type());
    var nʗ2 = n;
    @try("number node", [GoFunc("main.func36")] () => reflect.NewAt(reflect.TypeFor<node>(), (@unsafe.Pointer)reflect.ValueOf(nʗ2).Pointer()).Type());
    runtime.KeepAlive(z);
}

internal static any first2(@string s) {
    return reflect.NewAt(reflect.TypeFor<byte>(), reflect.ValueOf(s).UnsafePointer()).Elem().Interface();
}

} // end main_package
