namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using runtime = runtime_package;
using slices = slices_package;
using sort = sort_package;
using @unsafe = unsafe_package;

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

internal static void @try(@string name, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(name, "PANIC", r);
        }
    }, ref ᒐ);
    var evalᴛ1 = f();
    fmt.Println(name, evalᴛ1);
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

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
    @try("append past capacity", [GoFunc("main.func8")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        v = append(v, new EnvB("c", "3"), new EnvB("d", "4"), new EnvB("e", "5"));
        v[0].Name = "moved";
        return fmt.Sprint(s, v);
    });
    @try("store through the pointer", [GoFunc("main.func9")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var p = Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        p.ValueSlot = append(p.ValueSlot, new EnvB("c", "3"));
        p.ValueSlot = (p.ValueSlot)[1..];
        return fmt.Sprint(s, len(s), cap(s));
    });
    @try("store an ordinary slice", [GoFunc("main.func10")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        (Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>()).ValueSlot = [new("x", "y")];
        s = append(s, new EnvA("z", "w"));
        return fmt.Sprint(s);
    });
    @try("copy", [GoFunc("main.func11")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var own = new slice<EnvB>(2);
        nint n = copy(own, v);
        own[0].Name = "own";
        nint m = copy(v, own);
        return fmt.Sprint(n, m, s, own);
    });
    @try("range and reslice", [GoFunc("main.func12")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = (~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>())[1..];
        @string r = "";
        foreach (var (i, e) in range(v)) {
            r += fmt.Sprint(i, e.Name, e.Value);
        }
        return r;
    });
    @try("slices and sort", [GoFunc("main.func13")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var c = slices.Clone<slice<EnvB>, EnvB>(v);
        var vʗ1 = v;
        sort.Slice(v, [GoFunc("main.func13.1")] (nint i, nint j) => vʗ1[i].Name > vʗ1[j].Name);
        slices.Reverse<slice<EnvB>, EnvB>(c);
        var evalᴛ1 = slices.Equal<slice<EnvB>, EnvB>(v, c);
        var evalᴛ2 = slices.Contains(v, new EnvB("a", "1"));
        return fmt.Sprint(s, c, evalᴛ1, evalᴛ2);
    });
    @try("reflect", [GoFunc("main.func14")] () => {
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
    @try("data pointer", [GoFunc("main.func15")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        return @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData(s)) == @unsafe.Pointer.FromPinnedBox(@unsafe.SliceData(v));
    });
    @try("interface", [GoFunc("main.func16")] () => {
        ref var s = ref heap<slice<EnvA>>(live(), out var Ꮡs);
        any i = ~Ꮡs.Reinterpret<slice<EnvA>, slice<EnvB>>();
        var (_, isA) = i._<slice<EnvA>>(ᐧ);
        var (b, isB) = i._<slice<EnvB>>(ᐧ);
        return fmt.Sprintf("%v %v %T %v"u8, isA, isB, i, b);
    });
    @try("collected", [GoFunc("main.func17")] () => {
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
    @try("numbers", [GoFunc("main.func18")] () => {
        ref var s = ref heap<slice<NumA>>(slice<NumA>([new(1, 1.5D), new(2, 2.5D)]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<NumA>, slice<NumB>>();
        v[1].N = 9;
        return fmt.Sprint(s, v);
    });
    @try("strings", [GoFunc("main.func19")] () => {
        ref var s = ref heap<slice<Str>>(slice<Str>([(@string)"a", (@string)"b"]), out var Ꮡs);
        ref var v = ref heap<slice<@string>>(~Ꮡs.Reinterpret<slice<Str>, slice<@string>>(), out var Ꮡv);
        v[0] = "x";
        var w = ~Ꮡv.Reinterpret<slice<@string>, slice<Str>>();
        w[1] = (@string)"y";
        return fmt.Sprint(s, v, w);
    });
    @try("signs", [GoFunc("main.func20")] () => {
        ref var s = ref heap<slice<int32>>(slice<int32>([-1, 2]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<int32>, slice<uint32>>();
        v[1] = (uint32)1 << 31;
        return fmt.Sprint(s, v);
    });
    @try("recursive", [GoFunc("main.func21")] () => {
        ref var s = ref heap<slice<TreeA>>(slice<TreeA>([new("root", [new("kid", default)])]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<TreeA>, slice<TreeB>>();
        v[0].Kids[0].Name = "renamed";
        return fmt.Sprint(s, v);
    });
    @try("whole struct", [GoFunc("main.func22")] () => {
        ref var @in = ref heap<ConfigA>(new ConfigA("run", ["-v"], live(), slice<slice<EnvA>>([live()]), array<EnvA>(2, [new("p", "q")])), out var Ꮡin);
        var @out = (Ꮡin.Reinterpret<ConfigA, ConfigB>()).GoValue().ΔClone();
        @out.Env[0].Name = "shared";
        @out.Deep[0][1].Value = "deep";
        @out.Pair[0].Name = "copied";
        return fmt.Sprint(@in, @out);
    });
}

} // end main_package
