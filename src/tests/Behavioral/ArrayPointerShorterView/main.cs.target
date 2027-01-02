global using up = go.unsafe_package.Pointer;

namespace go;

using fmt = fmt_package;
using @unsafe = unsafe_package;
using System.Runtime.CompilerServices;

partial class main_package {

internal static partial void @try(@string n, Action f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            @string s = fmt.Sprint(r);
            if (len(s) > 90) {
                s = s[..90];
            }
            fmt.Println(n, "PANIC", s);
        }
    }, ref ᒐ);
    f();
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

partial struct H /*[32]byte*/;
partial struct G /*[16]byte*/;
partial struct S {
    public nint N;
    public array<byte> A = new(32);
    public ж<nint> P;
}
partial struct F {
    public array<byte> A = new(32);
    public @string Z;
}
partial struct R {
    internal @string s;
    internal nint n;
}

internal static nint /*s*/ sum(this ref G g) {
    nint s = default;

    foreach (var (_, x) in range(g.Value)) {
        s += (nint)x;
    }
    return s;
}
internal static /*[32]*/ array<byte> /*k*/ fill() {
    array<byte> k = new(32);

    foreach (var i in range(len(k))) {
        k[i] = (byte)i;
    }
    return k;
}
internal static nint ln(/*[16]*/ ж<array<byte>> p) { return len(p.slice()) + /* len(*p) */ 16; }
internal static /*[16]*/ ж<array<byte>> conv(up p) { return @unsafe.Pointer.ToArray<byte>(p, 16); }

internal static readonly ж<array<byte>> Ꮡglob = new StaticBox<array<byte>>(fill());
internal static ref array<byte> glob => ref ((StaticBox<array<byte>>)Ꮡglob).ValueSlot;

internal static void main() {
    ref var k = ref heap<array<byte>>(fill(), out var Ꮡk);
    @try("alias", [GoFunc("main.func1")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        v.ElementRef(3) = 77;
        Ꮡk.Value[4] = 88;
        fmt.Println("alias", Ꮡk.Value[3], v.ElementRef(4), len(v.slice()), cap(v.slice()));
    });
    @try("whole", [GoFunc("main.func2")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        Ꮡk.Value.Assign(fill());
        v.ElementRef(0) = 9;
        fmt.Println("whole", Ꮡk.Value[0], v.ElementRef(5));
    });
    @try("store", [GoFunc("main.func3")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        v.Assign(array<byte>(16, [1, 2]));
        fmt.Println("store", Ꮡk.Value);
    });
    @try("oob", [GoFunc("main.func4")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        nint i = 16;
        v.ElementRef(i) = 1;
        fmt.Println("oob", Ꮡk.Value[16]);
    });
    @try("var", [GoFunc("main.func5")] () => {
        up p = up.FromPinnedBox(Ꮡk);
        var v = @unsafe.Pointer.ToArray<byte>(p, 16);
        fmt.Println("var", /* len(*v) */ (nint)16, ln(v), ln(conv(p)));
    });
    @try("uptr", [GoFunc("main.func6")] () => {
        up p = (up)(uintptr)Ꮡk;
        var v = @unsafe.Pointer.ToArray<byte>(p, 16);
        fmt.Println("uptr", len(v.slice()), /* len(*v) */ (nint)16);
    });
    @try("add", [GoFunc("main.func7")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(@unsafe.Add(up.FromPinnedBox(Ꮡk), 8), 16);
        fmt.Println("add", len(v.slice()), v.ElementRef(0));
    });
    @try("glob", [GoFunc("main.func8")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡglob), 16);
        v.ElementRef(1) = 5;
        fmt.Println("glob", /* len(*v) */ (nint)16, glob[1], v.Value == new array<byte>(glob[..16], 16));
    });
    @try("field", [GoFunc("main.func9")] () => {
        var s = Ꮡ(new S(A: fill()));
        var v = @unsafe.ArrayPointer<byte>.Of(s.ᏑA, 16);
        v.ElementRef(2) = 200;
        fmt.Println("field", len(v.slice()), /* len(*v) */ (nint)16, s.A[2]);
    });
    @try("ptr", [GoFunc("main.func10")] () => {
        var q = Ꮡk;
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(q), 16);
        fmt.Println("ptr", len(v.slice()), /* len(*v) */ (nint)16);
    });
    @try("first", [GoFunc("main.func11")] () => {
        var s = Ꮡ(new F(A: fill()));
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(s), 16);
        fmt.Println("first", len(v.slice()), v.ElementRef(7));
    });
    @try("defsrc", [GoFunc("main.func12")] () => {
        ref var h = ref heap<H>((H)fill(), out var Ꮡh);
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡh), 16);
        v.ElementRef(0) = 3;
        fmt.Println("defsrc", len(v.slice()), /* len(*v) */ (nint)16, h[0]);
    });
    @try("defdst", [GoFunc("main.func13")] () => {
        var v = @unsafe.Pointer.To<G>(up.FromPinnedBox(Ꮡk));
        fmt.Println("defdst", len(v.Value[..]), /* len(*v) */ (nint)16, v.sum());
        v.Value[1] = 60;
        fmt.Println("defdst", Ꮡk.Value[1]);
    });
    @try("defboth", [GoFunc("main.func14")] () => {
        ref var h = ref heap<H>((H)fill(), out var Ꮡh);
        var v = @unsafe.Pointer.To<G>(up.FromPinnedBox(Ꮡh));
        fmt.Println("defboth", len(v.Value[..]), /* len(*v) */ (nint)16, v.sum());
        v.Value[1] = 60;
        fmt.Println("defboth", h[1]);
    });
    @try("defval", [GoFunc("main.func15")] () => {
        var g = (G)@unsafe.Pointer.LoadArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        fmt.Println("defval", len(g), g);
    });
    @try("typed", [GoFunc("main.func16")] () => {
        ref var h = ref heap<H>((H)fill(), out var Ꮡh);
        var v = Ꮡh.Reinterpret<H, array<byte>>();
        var w = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 8);
        fmt.Println("typed", /* len(*w) */ (nint)8, len(w.slice()));
    });
    @try("again", [GoFunc("main.func17")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        var w = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 4);
        var x = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 32);
        fmt.Println("again", /* len(*w) */ (nint)4, len(w.slice()), /* len(*x) */ (nint)32, x.ElementRef(20));
    });
    @try("same", [GoFunc("main.func18")] () => {
        var v = Ꮡk;
        fmt.Println("same", v == Ꮡk, /* len(*v) */ (nint)32);
    });
    @try("eq", [GoFunc("main.func19")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        var w = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        fmt.Println("eq", v == w, up.FromPinnedBox(v) == up.FromPinnedBox(Ꮡk), (uintptr)v == (uintptr)Ꮡk, v.Ꮡelem<byte>(1) == Ꮡk.Ꮡelem<byte>(1));
    });
    @try("strs", [GoFunc("main.func20")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2);
        var c = v.Value.Clone();
        v.Value[1] = "z";
        fmt.Println("strs", len(c), c, a, len(v.slice()));
    });
    @try("strrange", [GoFunc("main.func21")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2);
        foreach (var (i, s) in range(v.Value)) {
            fmt.Print(i, s, " ");
        }
        fmt.Println();
    });
    @try("strval", [GoFunc("main.func22")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        var c = (~@unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2)).Clone();
        fmt.Println("strval", len(c), c);
    });
    @try("strassign", [GoFunc("main.func23")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        (@unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2)).Assign(array<@string>(["x", "y"]));
        fmt.Println("strassign", a);
    });
    @try("strslice", [GoFunc("main.func24")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        var s = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2).slice();
        fmt.Println("strslice", len(s), cap(s), s);
    });
    @try("stridx", [GoFunc("main.func25")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        nint i = 2;
        fmt.Println("stridx", (@unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2)).Value[i]);
    });
    @try("strelem", [GoFunc("main.func26")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        var v = array<@string>.AliasPointer(Ꮡa.at<@string>(1), 2);
        fmt.Println("strelem", /* len(*v) */ (nint)2, v.Value[0]);
    });
    @try("ptrs", [GoFunc("main.func27")] () => {
        ref var x = ref heap<nint>(out var Ꮡx);
        x = 1;
        ref var y = ref heap<nint>(out var Ꮡy);
        y = 2;
        ref var a = ref heap<array<ж<nint>>>(array<ж<nint>>(4, [Ꮡx, Ꮡy]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArrayOf<ж<nint>>(up.FromPinnedBox(Ꮡa), 2);
        fmt.Println("ptrs", /* len(*v) */ (nint)2, v.Value[1].Value, v.Value[1] == Ꮡy);
    });
    @try("structs", [GoFunc("main.func28")] () => {
        ref var a = ref heap<array<R>>(array<R>([new("a", 1), new("b", 2), new("c", 3)]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArrayOf<R>(up.FromPinnedBox(Ꮡa), 2);
        v.Value[0].n = 5;
        fmt.Println("structs", /* len(*v) */ (nint)2, v.Value, a[0]);
    });
    @try("ifaces", [GoFunc("main.func29")] () => {
        ref var a = ref heap<array<any>>(array<any>([(nint)1, (@string)"b", default]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArrayOf<any>(up.FromPinnedBox(Ꮡa), 2);
        fmt.Println("ifaces", /* len(*v) */ (nint)2, v.Value.Clone());
    });
    @try("nils", [GoFunc("main.func30")] () => {
        ж<array<@string>> a = ж<array<@string>>.NilBoxOfDims(3L);
        var v = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(a), 2);
        fmt.Println("nils", v == nil, /* len(v) */ (nint)2);
        nint n = 0;
        foreach (var _ᴛ1 in range(v, 2)) {
            n++;
        }
        fmt.Println("nils", n);
    });
    @try("nilb", [GoFunc("main.func31")] () => {
        ж<array<byte>> a = ж<array<byte>>.NilBoxOfDims(32L);
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(a), 16);
        fmt.Println("nilb", v == nil, /* len(v) */ (nint)16);
    });
    @try("anyT", [GoFunc("main.func32")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        any i = v.OrTypedNil(16L);
        var (_, ok) = i._<ж<array<byte>>>(ᐧ, 16);
        var (_, whole) = i._<ж<array<byte>>>(ᐧ, 32);
        fmt.Printf("anyT %T %v %v\n"u8, i, ok, whole);
    });
    @try("anyV", [GoFunc("main.func33")] () => {
        var v = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡ(array<@string>(["q", "r", "s"]))), 2);
        fmt.Printf("anyV %T %v %T\n"u8, v.OrTypedNil(2L), v.Value, v.Value);
    });
    @try("zero", [GoFunc("main.func34")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 0);
        fmt.Println("zero", /* len(*v) */ (nint)0, len(v.slice()), v != nil);
    });
    @try("zerostore", [GoFunc("main.func35")] () => {
        ref var q = ref heap(new array<byte>(32), out var Ꮡq);
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡq), 16);
        v.ElementRef(15) = 4;
        var w = array<byte>.AliasPointer(Ꮡq.at<byte>(16), 16);
        w.Value[0] = 6;
        fmt.Println("zerostore", q);
    });
    @try("chain", [GoFunc("main.func36")] () => {
        var (a, b) = (@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16), array<byte>.AliasPointer(Ꮡk.at<byte>(16), 16));
        var aᴛ1 = a;
        var bᴛ1 = b;
        (var aᴛ2, var bᴛ2) = (b.Value.Clone(), a.Value.Clone());
        aᴛ1.Assign(aᴛ2);
        bᴛ1.Assign(bᴛ2);
        fmt.Println("chain", Ꮡk.Value[0], Ꮡk.Value[16]);
    });
    @try("ret", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("main.func37")] () => {
        [GoFunc("main.func37.1")] [return: GoSigDims("func()([8])")] ж<array<byte>> f() {
            ref var t = ref heap<array<byte>>(fill(), out var Ꮡt);
            return @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡt), 8);
        }
        var r = f();
        fmt.Println("ret", r.Value, len(r.slice()));
    });
    @try("copy", [GoFunc("main.func38")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        fmt.Println("copy", copy(v.slice(), fill2()));
    });
    @try("map", [GoFunc("main.func39")] () => {
        var m = GoReflect.WithMapKeyDims(new map<array<byte>, nint>{[(~@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16)).Clone()] = 1}, 16);
        fmt.Println("map", m[~@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16)], len(m));
    });
    definedAndBack();
    arrays();
    @try("bool", [GoFunc("main.func40")] () => {
        ref var a = ref heap<array<bool>>(array<bool>(4, [true]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArray<bool>(up.FromPinnedBox(Ꮡa), 2);
        fmt.Println("bool", v.Value, /* len(*v) */ (nint)2);
    });
}
internal static slice<byte> fill2() { return new slice<byte>(40); }

/*[2][4]*/ partial struct Q /*[2]array<byte>*/;

internal static void definedAndBack() {
    ref var k = ref heap<array<byte>>(fill(), out var Ꮡk);
    @try("g1", [GoFunc("definedAndBack.func1")] () => {
        up p = up.FromPinnedBox(Ꮡk);
        var v = @unsafe.Pointer.To<G>(p);
        v.Value[2] = 99;
        fmt.Println("g1", Ꮡk.Value[2], /* len(v) */ (nint)16, v == @unsafe.Pointer.To<G>(up.FromPinnedBox(Ꮡk)), up.FromPinnedBox(v) == p);
    });
    @try("g2", [GoFunc("definedAndBack.func2")] () => {
        var v = @unsafe.Pointer.To<G>(up.FromPinnedBox(Ꮡk));
        v.Value.Assign(new G(new byte[]{1}.array(16)));
        fmt.Println("g2", Ꮡk.Value);
    });
    @try("g3", [GoFunc("definedAndBack.func3")] () => {
        var v = @unsafe.Pointer.To<G>(up.FromPinnedBox(Ꮡk));
        var w = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 32);
        fmt.Println("g3", w == Ꮡk, /* len(*w) */ (nint)32);
    });
    @try("g4", [GoFunc("definedAndBack.func4")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16);
        var w = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 32);
        var m = GoReflect.WithMapKeyDims(new map<ж<array<byte>>, nint>{[v] = 1}, 16);
        fmt.Println("g4", w == Ꮡk, m[@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 16)]);
    });
    @try("g5", [GoFunc("definedAndBack.func5")] () => {
        ref var h = ref heap<H>((H)fill(), out var Ꮡh);
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡh), 16);
        var w = @unsafe.Pointer.To<H>(up.FromPinnedBox(v));
        fmt.Println("g5", w == Ꮡh, /* len(*w) */ (nint)32, w.Value[31]);
    });
    @try("g6", [GoFunc("definedAndBack.func6")] () => {
        ref var z = ref heap<array<array<byte>>>(new array<byte>[]{array<byte>(4, [1]), array<byte>(4, [2]), array<byte>(4, [3])}.array(), out var Ꮡz);
        var v = @unsafe.Pointer.To<Q>(up.FromPinnedBox(Ꮡz));
        v.Value[1][1] = 9;
        fmt.Println("g6", /* len(v) */ (nint)2, v.Value, z);
    });
    @try("g7", [GoFunc("definedAndBack.func7")] () => {
        ref var a = ref heap<array<@string>>(array<@string>(["a", "b", "c"]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡa), 2);
        v.Assign(array<@string>(["x", "y"]));
        var w = @unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(v), 3);
        fmt.Println("g7", w.Value, w == Ꮡa);
    });
    @try("g8", [GoFunc("definedAndBack.func8")] () => {
        var b = fill();
        var s = b[..];
        var v = Ꮡ(array<byte>.Alias(s, 8));
        var w = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 4);
        w.ElementRef(0) = 50;
        fmt.Println("g8", b[0], /* len(*w) */ (nint)4);
    });
    @try("g9", [GoFunc("definedAndBack.func9")] () => {
        var p = Ꮡ(new array<byte>(32));
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(p), 16);
        p.Assign(fill());
        fmt.Println("g9", v.ElementRef(9), v.Value == array<byte>([0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15]));
    });
    @try("g10", [GoFunc("definedAndBack.func10")] () => {
        ref var a = ref heap<array<uint32>>(array<uint32>([1, 2, 3, 4]), out var Ꮡa);
        var v = @unsafe.Pointer.ToArray<uint32>(up.FromPinnedBox(Ꮡa), 2);
        var b = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(v), 8);
        b.ElementRef(0) = 7;
        fmt.Println("g10", a[0], /* len(b) */ (nint)8);
    });
}

internal static void arrays() {
    ref var k = ref heap<array<array<byte>>>(new array<byte>[]{array<byte>([1, 2, 3]), array<byte>([4, 5, 6]), array<byte>([7, 8, 9])}.array(), out var Ꮡk);
    @try("outer", [GoFunc("arrays.func1")] () => {
        var v = @unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(Ꮡk), 2, 3);
        v.Value[1][0] = 50;
        fmt.Println("outer", /* len(v) */ (nint)2, v.Value, Ꮡk.Value);
    });
    @try("outerval", [GoFunc("arrays.func2")] () => {
        var v = (~@unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(Ꮡk), 1, 3)).Clone();
        v[0][0] = 60;
        fmt.Println("outerval", v, Ꮡk.Value[0]);
    });
    @try("inner", [GoFunc("arrays.func3")] () => {
        var v = @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 2);
        var w = Ꮡk.at<array<byte>>(1);
        fmt.Println("inner", v.Value, w.Value, w == Ꮡk.at<array<byte>>(1));
    });
    @try("row", [GoFunc("arrays.func4")] () => {
        var v = array<byte>.AliasPointer(Ꮡk.at<array<byte>>(1).at<byte>(1), 2);
        v.Value[0] = 70;
        fmt.Println("row", v.Value, Ꮡk.Value[1]);
    });
    @try("deep", [GoFunc("arrays.func5")] () => {
        ref var c = ref heap<array<array<array<@string>>>>(new array<array<@string>>[]{new array<@string>[]{array<@string>(2, ["a"])}.array(2, () => new(2)), new array<@string>[]{array<@string>(2, ["b"])}.array(2, () => new(2))}.array(), out var Ꮡc);
        var v = @unsafe.Pointer.ToArrayOf<array<array<@string>>>(up.FromPinnedBox(Ꮡc), 1, 2, 2);
        fmt.Println("deep", /* len(v[0]) */ (nint)2, v.Value);
    });
    @try("slices", [GoFunc("arrays.func6")] () => {
        ref var s = ref heap<slice<array<byte>>>(GoReflect.WithElemDims(new array<byte>[]{array<byte>(3, [1]), array<byte>(3, [2])}.slice(), 3), out var Ꮡs);
        var v = ~Ꮡs;
        v[0][0] = 5;
        fmt.Println("slices", v.OrTypedNil(3L), s.OrTypedNil(3L));
    });
    @try("nilinner", [GoFunc("arrays.func7")] () => {
        ж<array<array<byte>>> nΔ1 = ж<array<array<byte>>>.NilBoxOfDims(2L, 3L);
        var v = @unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(nΔ1), 3, 2);
        fmt.Println("nilinner", v == nil, /* len(v) */ (nint)3, /* len(v[0]) */ (nint)2);
    });

    nint i = 1;
    nint n = 2;
    var sl = GoReflect.WithElemDims(new array<byte>[]{array<byte>([1, 2, 3]), array<byte>([4, 5, 6])}.slice(), 3);
    var slʗ1 = sl;
    @try("promise", [GoFunc("arrays.func8")] () => {
        fmt.Println("promise", array<byte>.AliasPointer(Ꮡk.at<array<byte>>(i).at<byte>(0), 65536).slice(0, n, n), array<byte>.AliasPointer(Ꮡ(slʗ1, i).at<byte>(1), 65536).slice(0, n));
    });
    @try("bounded", [GoFunc("arrays.func9")] () => {
        fmt.Println("bounded", array<byte>.AliasPointer(Ꮡk.at<array<byte>>(0).at<byte>(0), 6).slice(0, n), (array<byte>.AliasPointer(Ꮡk.at<array<byte>>(0).at<byte>(0), 6)).Value[i]);
    });
    var slʗ2 = sl;
    @try("promiserow", [GoFunc("arrays.func10")] () => {
        var (p, q) = (@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡ(slʗ2, 0)), 65536), @unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 65536));
        fmt.Println("promiserow", p.slice(0, n, n), q.slice(0, n, n));
    });

    samePlace();
}

internal static void samePlace() {
    ref var k = ref heap<array<array<byte>>>(new array<byte>[]{array<byte>([1, 2, 3]), array<byte>([4, 5, 6])}.array(), out var Ꮡk);
    var (a, b) = (@unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(Ꮡk), 3, 2), @unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(Ꮡk), 3, 2));
    var (c, back) = (@unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(Ꮡk), 2, 2), @unsafe.Pointer.ToArrayOf<array<byte>>(up.FromPinnedBox(a), 2, 3));
    var (flat, flat2, row) = (@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡk), 6), array<byte>.AliasPointer(Ꮡk.at<array<byte>>(0).at<byte>(0), 6, outer: 2), Ꮡk.at<array<byte>>(0));
    fmt.Println("same type", a == b, back == Ꮡk, flat == flat2, AreEqual(((any)a.OrTypedNil(3L, 2L)), ((any)b.OrTypedNil(3L, 2L))), AreEqual(((any)back.OrTypedNil(2L, 3L)), ((any)(Ꮡk))), AreEqual(((any)flat.OrTypedNil(6L)), ((any)flat2.OrTypedNil(6L))));
    fmt.Println("two types", AreEqual(((any)a.OrTypedNil(3L, 2L)), ((any)(Ꮡk))), AreEqual(((any)(Ꮡk)), ((any)a.OrTypedNil(3L, 2L))), AreEqual(((any)c.OrTypedNil(2L, 2L)), ((any)(Ꮡk))), AreEqual(((any)(Ꮡk)), ((any)c.OrTypedNil(2L, 2L))), AreEqual(((any)a.OrTypedNil(3L, 2L)), ((any)c.OrTypedNil(2L, 2L))), AreEqual(((any)flat.OrTypedNil(6L)), ((any)row.OrTypedNil(3L))), AreEqual(((any)row.OrTypedNil(3L)), ((any)flat2.OrTypedNil(6L))));
    var m = new map<any, nint>{[a.OrTypedNil(3L, 2L)] = 1, [c.OrTypedNil(2L, 2L)] = 2, [Ꮡk] = 3, [flat.OrTypedNil(6L)] = 4, [row.OrTypedNil(3L)] = 5};
    fmt.Println("keys", len(m), m[b.OrTypedNil(3L, 2L)], m[back.OrTypedNil(2L, 3L)], m[c.OrTypedNil(2L, 2L)], m[flat2.OrTypedNil(6L)], m[Ꮡk.at<array<byte>>(0)]);

    ref var s = ref heap<array<byte>>(new byte[]{}.array(32), out var Ꮡs);
    var (x, y) = (@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(Ꮡs), 16), Ꮡ(array<byte>.Alias(s[..], 16)));
    fmt.Println("shorter", x == y, AreEqual(((any)x.OrTypedNil(16L)), ((any)y.OrTypedNil(16L))), AreEqual(((any)x.OrTypedNil(16L)), ((any)(Ꮡs))), AreEqual(((any)(Ꮡs)), ((any)x.OrTypedNil(16L))), AreEqual(((any)@unsafe.Pointer.ToArray<byte>(up.FromPinnedBox(x), 32).OrTypedNil(32L)), ((any)(Ꮡs))));
    ref var w = ref heap<array<@string>>(array<@string>(["a", "b", "c", "d"]), out var Ꮡw);
    var (p, q) = (@unsafe.Pointer.ToArrayOf<@string>(up.FromPinnedBox(Ꮡw), 2), Ꮡ(array<@string>.Alias(w[..], 2)));
    fmt.Println("strings", p == q, AreEqual(((any)p.OrTypedNil(2L)), ((any)q.OrTypedNil(2L))), AreEqual(((any)p.OrTypedNil(2L)), ((any)(Ꮡw))), len(new map<any, bool>{[p.OrTypedNil(2L)] = true, [q.OrTypedNil(2L)] = true, [Ꮡw] = true}));
}

} // end main_package
