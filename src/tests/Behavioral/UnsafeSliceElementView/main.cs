namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using slices = slices_package;
using sort = sort_package;
using strings = strings_package;
using @unsafe = unsafe_package;
using System.Runtime.InteropServices;
using go.arrays;
using go.golib;

partial class main_package {

partial struct EnvA {
    public @string Name, Value;
}
partial struct EnvB {
    public @string Name, Value;
}

partial struct NumA {
    public int32 N;
    public float64 F;
}
partial struct NumB {
    public int32 N;
    public float64 F;
}

partial struct TreeA {
    public @string Name;
    public slice<TreeA> Kids;
}
partial struct TreeB {
    public @string Name;
    public slice<TreeB> Kids;
}

partial struct Str /*@string*/;

partial struct HeadA {
    public int32 A, B;
    public int64 C;
}
partial struct HeadB {
    public int64 C;
    public int32 A, B;
}
partial struct PadA {
    public int32 A;
    public int64 B;
}
partial struct PadB {
    public int64 B;
    public int32 A;
}
partial struct SwapA {
    public @string First, Second;
}
partial struct SwapB {
    public @string Second, First;
}

partial struct KeyA {
    public array<byte> K = new(3);
    public @string N;
}
partial struct KeyB {
    public array<byte> K = new(3);
    public @string N;
}

[global::go.golib.GoInlineLayout(Size = 3, Align = 1), StructLayout(LayoutKind.Explicit, Size = 3)] partial struct Key3 {
    [FieldOffset(0)] public array3<byte> K;
}
[global::go.golib.GoInlineLayout(Size = 4, Align = 1), StructLayout(LayoutKind.Explicit, Size = 4)] partial struct Key4 {
    [FieldOffset(0)] public array4<byte> K;
}

[global::go.golib.GoInlineLayout(Size = 6, Align = 1), StructLayout(LayoutKind.Explicit, Size = 6)] partial struct Grid23 {
    [FieldOffset(0)] [GoInlineArrayNamed<array<array<byte>>>] public array2<array3<byte>> K;
}
[global::go.golib.GoInlineLayout(Size = 8, Align = 1), StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Grid24 {
    [FieldOffset(0)] [GoInlineArrayNamed<array<array<byte>>>] public array2<array4<byte>> K;
}
partial struct Grid32 {
    public array<array<byte>> K = new(3, () => new(2));
}
partial struct Grid42 {
    public array<array<byte>> K = new(4, () => new(2));
}

partial struct ConfigA {
    public @string Command;
    public slice<@string> Args;
    public slice<EnvA> Env;
    public slice<slice<EnvA>> Deep;
    public array<EnvA> Pair = new(2);
}
partial struct ConfigB {
    public @string Command;
    public slice<@string> Args;
    public slice<EnvB> Env;
    public slice<slice<EnvB>> Deep;
    public array<EnvB> Pair = new(2);
}

internal static partial void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(name, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial @string fourOrRefused(Func<nint> f) { return wantOrRefused(4, f); }

internal static partial @string /*s*/ wantOrRefused(nint want, Func<nint> f) { @string s = default; GoFrame ᒐ = default; try {
    @string same = fmt.Sprintf("%d or refused"u8, want);
    defer([GoFunc("wantOrRefused.func1")] () => {
        var r = recover(); if (r != nil) {
            s = same;
            if (strings.Contains(fmt.Sprint(r), "index out of range")) {
                s = "index out of range";
            }
        }
    }, ref ᒐ);
    nint n = f(); if (n != want) {
        s = fmt.Sprint(n); goto ᒐdone;
    }
    s = same;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } ᒐdone: return s; }

internal static slice<EnvA> live() {
    var s = new slice<EnvA>(2, 4);
    (s[0], s[1]) = (new EnvA("a", "1"), new EnvA("b", "2"));
    return s;
}

internal static void main() {
    @try("nil", [GoFunc("main.func1")] () => {
        ref var @in = ref heap(new ConfigA(), out var Ꮡin);
        var @out = ~Ꮡin.ᏑEnv.Reinterpret<slice<EnvA>, slice<EnvB>>();
        return fmt.Sprint(@out == nil, len(@out), cap(@out));
    });
    @try("empty", [GoFunc("main.func2")] () => {
        ref var @in = ref heap<ConfigA>(new ConfigA(Env: []), out var Ꮡin);
        var @out = ~Ꮡin.ᏑEnv.Reinterpret<slice<EnvA>, slice<EnvB>>();
        return fmt.Sprint(@out == nil, len(@out));
    });
    @try("read", [GoFunc("main.func3")] () => {
        ref var @in = ref heap<ConfigA>(new ConfigA(Env: live()), out var Ꮡin);
        var @out = ~Ꮡin.ᏑEnv.Reinterpret<slice<EnvA>, slice<EnvB>>();
        return fmt.Sprint(@out, len(@out), cap(@out));
    });
    @try("stored pointer", [GoFunc("main.func4")] () => {
        ref var @in = ref heap<ConfigA>(new ConfigA(Env: live()), out var Ꮡin);
        @unsafe.Pointer p = @unsafe.Pointer.FromPinnedBox(Ꮡin.ᏑEnv);
        var v = @unsafe.Pointer.To<slice<EnvB>>(p);
        (v.ValueSlot)[0].Name = "stored";
        v.ValueSlot = append(v.ValueSlot, new EnvB("c", "3"));
        return fmt.Sprint(@in.Env);
    });
    @try("write both ways", [GoFunc("main.func5")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        v[0].Value = "view";
        s[1] = new EnvA("c", "source");
        return fmt.Sprint(s, v);
    });
    @try("pointer to element", [GoFunc("main.func6")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var p = Ꮡ(v, 1);
        p.Name = "through";
        return fmt.Sprint(s);
    });
    @try("append within capacity", [GoFunc("main.func7")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        v = append(v, new EnvB("c", "3"));
        return fmt.Sprint(s[..3], len(s), v);
    });
    @try("append within capacity, through the source", [GoFunc("main.func8")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        s = append(s, new EnvA("c", "source"));
        return fmt.Sprint(v[..3], len(v), cap(v));
    });
    @try("append past capacity", [GoFunc("main.func9")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        v = append(v, new EnvB("c", "3"), new EnvB("d", "4"), new EnvB("e", "5"));
        v[0].Name = "moved";
        return fmt.Sprint(s, v);
    });
    @try("store through the pointer", [GoFunc("main.func10")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var p = Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        p.ValueSlot = append(p.ValueSlot, new EnvB("c", "3"));
        p.ValueSlot = (p.ValueSlot)[1..];
        return fmt.Sprint(s, len(s), cap(s));
    });
    @try("store an ordinary slice", [GoFunc("main.func11")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        (Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>()).ValueSlot = [new("x", "y")];
        s = append(s, new EnvA("z", "w"));
        return fmt.Sprint(s);
    });
    @try("copy", [GoFunc("main.func12")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var own = new slice<EnvB>(2);
        nint n = copy(own, v);
        own[0].Name = "own";
        nint m = copy(v, own);
        return fmt.Sprint(n, m, s, own);
    });
    @try("range and reslice", [GoFunc("main.func13")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = (~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>())[1..];
        @string r = "";
        foreach (var (i, e) in range(v)) {
            r += fmt.Sprint(i, e.Name, e.Value);
        }
        return r;
    });
    @try("sub-slice shares", [GoFunc("main.func14")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = (~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>()).slice(1, 2, 3);
        v[0].Name = "sub";
        @string first = fmt.Sprint(s);
        s[1..][0].Value = "source";
        v = append(v, new EnvB("c", "3"));
        v = append(v[1..], new EnvB("own", "array"));
        v[0].Name = "apart";
        return fmt.Sprint(first, s[..3], v);
    });
    @try("slices and sort", [GoFunc("main.func15")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var c = slices.Clone<slice<EnvB>, EnvB>(v);
        var vʗ1 = v;
        sort.Slice(v, [GoFunc("main.func15.1")] (nint i, nint j) => vʗ1[i].Name > vʗ1[j].Name);
        slices.Reverse<slice<EnvB>, EnvB>(c);
        var evalᴛ1 = slices.Equal<slice<EnvB>, EnvB>(v, c);
        var evalᴛ2 = slices.Contains(v, new EnvB("a", "1"));
        return fmt.Sprint(s, c, evalᴛ1, evalᴛ2);
    });
    @try("reflect", [GoFunc("main.func16")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = reflect.ValueOf(~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>());
        v.Index(0).Field(1).SetString("set");
        var w = reflect.Append(v, reflect.ValueOf(new EnvB("r", "r")));
        var evalᴛ3 = v.Type();
        var evalᴛ4 = v.Len();
        var evalᴛ5 = w.Len();
        var evalᴛ6 = w.Interface();
        var evalᴛ7 = evalᴛ6._<slice<EnvB>>();
        var evalᴛ8 = v.Interface();
        var evalᴛ9 = reflect.DeepEqual(evalᴛ8, slice<EnvB>([new("a", "set"), new("b", "2")]));
        return fmt.Sprint(evalᴛ3, evalᴛ4, s, evalᴛ5, evalᴛ7[2], evalᴛ9);
    });
    @try("data pointer", [GoFunc("main.func17")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        return @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData(s)) == @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData(v));
    });
    @try("interface", [GoFunc("main.func18")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        any i = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var (_, isA) = i._<slice<EnvA>>(ᐧ);
        var (b, isB) = i._<slice<EnvB>>(ᐧ);
        return fmt.Sprintf("%v %v %T %v"u8, isA, isB, i, b);
    });
    @try("collected", [GoFunc("main.func19")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        s = default;
        slice<slice<byte>> keep = default;
        foreach (var i in range(2000)) {
            v[i % 2].Value = fmt.Sprint("v", i);
            keep = append(keep, new slice<byte>(4096));
        }
        runtime.GC();
        return fmt.Sprint(v, len(keep));
    });
    @try("numbers", [GoFunc("main.func20")] () => {
        ref var s = ref heap<slice<NumA>>(slice<NumA>([new(1, 1.5D), new(2, 2.5D)]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<NumA>, slice<NumB>>();
        v[1].N = 9;
        return fmt.Sprint(s, v);
    });
    @try("other offsets", [GoFunc("main.func21")] () => {
        ref var s = ref heap<slice<HeadA>>(slice<HeadA>([new(1, 2, 3), new(-4, 5, -6)]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<HeadA>, slice<HeadB>>();
        @string read = fmt.Sprint(v);
        v[0].C = 30064771080L;
        s[1].C = 38654705674L;
        return fmt.Sprint(read, s, v);
    });
    @try("other offsets, padded", [GoFunc("main.func22")] () => {
        ref var s = ref heap<slice<PadA>>(slice<PadA>([new(1, 2), new(-3, 21474836484L)]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<PadA>, slice<PadB>>();
        @string read = fmt.Sprint((int32)v[0].B, v[0].A, (int32)v[1].B, v[1].A);
        v[0].A = 6;
        return fmt.Sprint(read, (int32)s[0].B);
    });
    @try("other names", [GoFunc("main.func23")] () => {
        ref var s = ref heap<slice<SwapA>>(slice<SwapA>([new("1st", "2nd")]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<SwapA>, slice<SwapB>>();
        v[0].First = "last";
        return fmt.Sprintf("%+v %+v"u8, s, v);
    });
    @try("array field", [GoFunc("main.func24")] () => {
        ref var s = ref heap<slice<KeyA>>(new slice<KeyA>(2, () => new()), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<KeyA>, slice<KeyB>>();
        v[0].K[1] = 7;
        s[1].K[2] = 8;
        var e = v[1].ΔClone();
        e.K[0] = 9;
        return fmt.Sprint(s, v, e);
    });
    @try("strings", [GoFunc("main.func25")] () => {
        ref var s = ref heap<slice<Str>>(slice<Str>([(@string)"a", (@string)"b"]), out var Ꮡs);
        ref var v = ref heap<slice<@string>>(~Ꮡs.Reinterpret<slice<Str>, slice<@string>>(), out var Ꮡv);
        v[0] = "x";
        var w = ~Ꮡv.Reinterpret<slice<@string>, slice<Str>>();
        w[1] = (@string)"y";
        return fmt.Sprint(s, v, w);
    });
    @try("signs", [GoFunc("main.func26")] () => {
        ref var s = ref heap<slice<int32>>(slice<int32>([-1, 2]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<int32>, slice<uint32>>();
        v[1] = (uint32)1 << 31;
        return fmt.Sprint(s, v);
    });
    @try("recursive", [GoFunc("main.func27")] () => {
        ref var s = ref heap<slice<TreeA>>(slice<TreeA>([new("root", [new("kid", default)])]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<TreeA>, slice<TreeB>>();
        v[0].Kids[0].Name = "renamed";
        return fmt.Sprint(s, v);
    });
    @try("whole struct", [GoFunc("main.func28")] () => {
        ref var @in = ref heap<ConfigA>(new ConfigA("run", ["-v"], live(), slice<slice<EnvA>>([live()]), array<EnvA>(2, [new("p", "q")])), out var Ꮡin);
        var @out = (Ꮡin.Reinterpret<ConfigA, ConfigB>()).GoValue().ΔClone();
        @out.Env[0].Name = "shared";
        @out.Deep[0][1].Value = "deep";
        @out.Pair[0].Name = "copied";
        return fmt.Sprint(@in, @out);
    });
    @try("pointer form, another length", [GoFunc("main.func29")] () => {
        ref var k = ref heap<Key3>(new Key3(K: new array3<byte>(1, 2, 3)), out var Ꮡk);
        var v = Ꮡk.Reinterpret<Key3, Key4>();
        nint count = 0;
            var vʗ2 = v;

            var vʗ3 = v;

            var vʗ4 = v;

            var vʗ5 = v;
        return fmt.Sprintf("%s, %s, %s, %s"u8,
            fourOrRefused([GoFunc("main.func29.1")] () => len(vʗ2.ᏑK.ΔInlineSlice<byte>()[..])),
            fourOrRefused([GoFunc("main.func29.2")] () => {
                foreach (var _ᴛ1 in range(len(vʗ3.ᏑK.ΔInlineSlice<byte>()[..]))) {
                    count++;
                }
                return count;
            }),
            fourOrRefused([GoFunc("main.func29.3")] () => {
                var a = vʗ4.K.ΔCopy();
                return len(a[..]);
            }),
            fourOrRefused([GoFunc("main.func29.4")] () => {
                nint i = 3;
                _ = vʗ5.K[i];
                return 4;
            }));
    });
    @try("many dimensions, another length", [GoFunc("main.func30")] () => {
        ref var g = ref heap<Grid23>(new Grid23(K: new array2<array3<byte>>(new array3<byte>(1, 2, 3), new array3<byte>(5, 6, 7))), out var Ꮡg);
        var v = Ꮡg.Reinterpret<Grid23, Grid24>();
        ref var h = ref heap<Grid32>(new Grid32(K: new array<byte>[]{array<byte>([1, 2]), array<byte>([3, 4]), array<byte>([5, 6])}.array()), out var Ꮡh);
        var w = Ꮡh.Reinterpret<Grid32, Grid42>();
            var vʗ6 = v;

            var vʗ7 = v;

            var wʗ1 = w;
        return fmt.Sprintf("%s, %s, %s"u8,
            fourOrRefused([GoFunc("main.func30.1")] () => len(vʗ6.ᏑK.ΔInlineArray<array4<byte>>().at<array4<byte>>(0).ΔInlineSlice<byte>()[..])),
            wantOrRefused(6, [GoFunc("main.func30.2")] () => (nint)vʗ7.K[1][0]),
            fourOrRefused([GoFunc("main.func30.3")] () => len(GoReflect.WithElemDims(wʗ1.of(Grid42.ᏑK).slice(), 2))));
    });
    maps();
}

} // end main_package
