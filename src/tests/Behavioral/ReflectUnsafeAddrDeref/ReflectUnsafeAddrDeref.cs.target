namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct opcode /*num:nint*/;

partial struct code {
    internal any v;
    internal opcode op;
}

partial struct codeInt {
    internal any v;
    internal nint op;
}

partial struct plainNamed {
    internal nint a;
    internal opcode op;
}

partial struct plain {
    internal nint a;
    internal nint b;
}

partial struct bits {
    internal nint n;
    internal float64 f;
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    ref var p = ref heap<plain>(new plain(4, 5), out var Ꮡp);
    @try("plain int as *int", [GoFunc("main.func1")] () => ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(Ꮡp).Elem().Field(1).UnsafeAddr()));
    ref var pn = ref heap<plainNamed>(new plainNamed(4, 6), out var Ꮡpn);
    @try("plain opcode as *int", [GoFunc("main.func2")] () => ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(Ꮡpn).Elem().Field(1).UnsafeAddr()));
    @try("plain opcode as *opcode", [GoFunc("main.func3")] () => (nint)(~@unsafe.Pointer.To<opcode>((@unsafe.Pointer)reflect.ValueOf(Ꮡpn).Elem().Field(1).UnsafeAddr())));
    var ci = Ꮡ(new codeInt(v: (nint)7, op: 3));
    var ciʗ1 = ci;
    @try("refbearing int as *int", [GoFunc("main.func4")] () => ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(ciʗ1.OrTypedNil()).Elem().Field(1).UnsafeAddr()));
    var c = Ꮡ(new code(v: (nint)7, op: 3));
    var cʗ1 = c;
    @try("refbearing opcode as *int", [GoFunc("main.func5")] () => ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(cʗ1.OrTypedNil()).Elem().Field(1).UnsafeAddr()));
    var cʗ2 = c;
    @try("refbearing opcode as *opcode", [GoFunc("main.func6")] () => (nint)(~@unsafe.Pointer.To<opcode>((@unsafe.Pointer)reflect.ValueOf(cʗ2.OrTypedNil()).Elem().Field(1).UnsafeAddr())));
    var codes = slice<ж<code>>([Ꮡ(new code(v: (nint)7, op: 3)), Ꮡ(new code(v: (@string)"s", op: 11))]);
    var codesʗ1 = codes;
    @try("slice elem opcode as *int", [GoFunc("main.func7")] () => ~@unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(codesʗ1).Index(1).Elem().FieldByName("op").UnsafeAddr()));
    var cʗ3 = c;
    @try("write opcode via *int", [GoFunc("main.func8")] () => {
        (@unsafe.Pointer.To<nint>((@unsafe.Pointer)reflect.ValueOf(cʗ3.OrTypedNil()).Elem().Field(1).UnsafeAddr())).Value = 42;
        return (nint)cʗ3.op;
    });
    var cʗ4 = c;
    @try("interface field as *any", [GoFunc("main.func9")] () => ~@unsafe.Pointer.To<any>((@unsafe.Pointer)reflect.ValueOf(cʗ4.OrTypedNil()).Elem().Field(0).UnsafeAddr()));
    ref var bs = ref heap<bits>(new bits(-3, 1.5D), out var Ꮡbs);
    ref var bv = ref heap<reflect.Value>(reflect.ValueOf(Ꮡbs).Elem(), out var Ꮡbv);
    var bvʗ1 = bv;
    @try("int as *uint", [GoFunc("main.func10")] () => ~@unsafe.Pointer.To<nuint>((@unsafe.Pointer)bvʗ1.Field(0).UnsafeAddr()));
    var bvʗ2 = bv;
    @try("float64 as *uint64", [GoFunc("main.func11")] () => ~@unsafe.Pointer.To<uint64>((@unsafe.Pointer)bvʗ2.Field(1).UnsafeAddr()));

    oneNumberEach();
}

partial struct rec {
    internal nint a, b;
}

internal static slice<slice<byte>> junk;

internal static partial uintptr addressOf(slice<rec> sʗp) {
    ref var s = ref heap(sʗp, out var Ꮡs);

    return reflect.ValueOf(Ꮡs).Elem().Index(0).UnsafeAddr();
}

internal static void oneNumberEach() {
    var (live, seen) = (slice<slice<rec>>([]), new map<uintptr, nint>{});
    nint twice = 0;
    nint changed = 0;
    foreach (var i in range(3000)) {
        foreach (var _ᴛ1 in range(6)) {
            junk = append(junk, new slice<byte>(40 + i % 200));
        }
        live = append(live, slice<rec>([new(i, i)]));
        var n = addressOf(live[i]);
        var (_, ok) = seen[n, ꟷ]; if (ok) {
            twice++;
        }
        seen[n] = i;
        if (i % 500 == 499) {
            foreach (var j in range(len(junk))) {
                if (j % 2 == 0) {
                    junk[j] = default;
                }
            }
            junk = junk.slice(len(junk) / 2);
            runtime.GC();
        }
    }
    foreach (var (n, i) in seen) {
        if (addressOf(live[i]) != n) {
            changed++;
        }
    }
    fmt.Println("one number each:", len(seen), twice, changed);
}

} // end main_package
