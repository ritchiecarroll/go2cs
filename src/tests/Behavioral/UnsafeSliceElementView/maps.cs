namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using @unsafe = unsafe_package;

partial class main_package {

partial struct NameA /*@string*/;
partial struct NameB /*@string*/;

partial struct Quantity {
    public int64 I;
    public ж<nint> F;
    public @string U;
}

partial struct ListA /*map[NameA, Quantity]*/;
partial struct ListB /*map[NameB, Quantity]*/;

partial struct LimitsA {
    public NameA Name;
    public ListA List;
}
partial struct LimitsB {
    public NameB Name;
    public ListB List;
}

partial struct PairKeyA {
    public NameA K;
    public nint N;
}
partial struct PairKeyB {
    public NameB K;
    public nint N;
}

partial struct SignedA {
    public map<@string, nint> M;
    public int32 N;
}
partial struct SignedB {
    public map<@string, nint> M;
    public uint32 N;
}

partial struct EnvsB /*[]EnvB*/;
partial struct Strs /*[]Str*/;

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string cpuˢ = "cpu"u8;
private static readonly @string newˢ = "new"u8;
private static readonly @string backˢ = "back"u8;
private static readonly @string memˢ = "mem"u8;
private static readonly @string diskˢ = "disk"u8;
private static readonly @string renamedˢ = "renamed"u8;

internal static void maps() {
    @try("map", [GoFunc("maps.func1")] () => {
        ref var m = ref heap<map<NameA, Quantity>>(new map<NameA, Quantity>{[(@string)"cpu"] = new(I: 1, U: "m"), [(@string)"mem"] = new(I: 2)}, out var Ꮡm);
        var v = ~Ꮡm.Reinterpret<map<NameA, Quantity>, map<NameB, Quantity>>();
        @string read = fmt.Sprint(len(v), v[cpuˢ].I, v[cpuˢ].U, v[(@string)"no"].I);
        v[newˢ] = new Quantity(I: 3);
        delete(v, "mem"u8);
        m[backˢ] = new Quantity(I: 4);
        var (_, mem) = m[memˢ, ꟷ];
        return fmt.Sprint(read, " ", len(m), len(v), m[newˢ].I, v[backˢ].I, mem);
    });
    @try("map, grown", [GoFunc("maps.func2")] () => {
        ref var m = ref heap<map<NameA, nint>>(new map<NameA, nint>{}, out var Ꮡm);
        var v = ~Ꮡm.Reinterpret<map<NameA, nint>, map<NameB, nint>>();
        foreach (var i in range(1000)) {
            if (i % 2 == 0) {
                var evalᴛ1 = fmt.Sprint("k", i);
                m[((NameA)evalᴛ1)] = i;
            } else {
                v[((NameB)fmt.Sprint("k", i))] = i;
            }
        }
        nint same = 0;
        foreach (var (k, n) in m) {
            if (v[((NameB)(@string)k)] == n) {
                same++;
            }
        }
        clear(v);
        return fmt.Sprint(same, len(m), len(v));
    });
    @try("map, deleted in a range", [GoFunc("maps.func3")] () => {
        ref var m = ref heap<map<NameA, nint>>(new map<NameA, nint>{[(@string)"a"] = 1, [(@string)"b"] = 2, [(@string)"c"] = 3}, out var Ꮡm);
        var v = ~Ꮡm.Reinterpret<map<NameA, nint>, map<NameB, nint>>();
        nint n = 0;
        foreach (var (k, _) in v) {
            n++;
            foreach (var (o, _) in m) {
                if (((@string)o) != ((@string)k)) {
                    delete(m, o);
                }
            }
        }
        return fmt.Sprint(n, len(v));
    });
    @try("map, nil and through the pointer", [GoFunc("maps.func4")] () => {
        ref var m = ref heap<map<NameA, nint>>(out var Ꮡm);
        var p = Ꮡm.Reinterpret<map<NameA, nint>, map<NameB, nint>>();
        @string read = fmt.Sprint(p.ValueSlot == nil, len(p.ValueSlot), (p.ValueSlot)[(@string)"a"]);
        p.ValueSlot = new map<NameB, nint>{[(@string)"z"] = 5};
        m[(@string)"y"] = 6;
        return fmt.Sprint(read, m[(@string)"z"], (p.ValueSlot)[(@string)"y"]);
    });
    @try("map, key and element types", [GoFunc("maps.func5")] () => {
        ref var a = ref heap<map<PairKeyA, EnvA>>(new map<PairKeyA, EnvA>{[new((@string)"a", 1)] = new("x", "1")}, out var Ꮡa);
        var b = ~Ꮡa.Reinterpret<map<PairKeyA, EnvA>, map<PairKeyB, EnvB>>();
        b[new PairKeyB((@string)"b", 2)] = new EnvB("y", "2");
        ref var c = ref heap<map<@string, slice<EnvA>>>(new map<@string, slice<EnvA>>{["a"] = live()}, out var Ꮡc);
        var d = ~Ꮡc.Reinterpret<map<@string, slice<EnvA>>, map<Str, slice<EnvB>>>();
        d[(@string)"a"][0].Name = "shared";
        ref var e = ref heap<map<int64, bool>>(new map<int64, bool>{[-1] = true}, out var Ꮡe);
        var f = ~Ꮡe.Reinterpret<map<int64, bool>, map<uint64, bool>>();
        return fmt.Sprint(b[new PairKeyB((@string)"a", 1)], a[new PairKeyA((@string)"b", 2)], c, f[18446744073709551615UL]);
    });
    @try("map, two steps", [GoFunc("maps.func6")] () => {
        ref var m = ref heap<map<NameA, nint>>(new map<NameA, nint>{[(@string)"a"] = 1}, out var Ꮡm);
        ref var v = ref heap<map<@string, nint>>(~Ꮡm.Reinterpret<map<NameA, nint>, map<@string, nint>>(), out var Ꮡv);
        ref var w = ref heap<map<NameB, nint>>(~Ꮡv.Reinterpret<map<@string, nint>, map<NameB, nint>>(), out var Ꮡw);
        var x = ~Ꮡw.Reinterpret<map<NameB, nint>, map<NameA, nint>>();
        (w[(@string)"b"], x[(@string)"c"]) = (2, 3);
        return fmt.Sprint(m, v, w, x);
    });
    @try("map in a struct", [GoFunc("maps.func7")] () => {
        ref var @in = ref heap<LimitsA>(new LimitsA((@string)"n", new ListA(new map<NameA, Quantity>{[(@string)"cpu"] = new(I: 1)})), out var Ꮡin);
        LimitsB @out = default;
        @out.List = ~Ꮡin.ᏑList.Reinterpret<ListA, ListB>();
        @out.List[memˢ] = new Quantity(I: 2);
        var whole = Ꮡin.Reinterpret<LimitsA, LimitsB>();
        whole.List[diskˢ] = new Quantity(I: 3);
        whole.Name = renamedˢ;
        return fmt.Sprint(@in.Name, @in.List[memˢ].I, @out.List[diskˢ].I, len(@in.List));
    });
    @try("slice of structs with a map", [GoFunc("maps.func8")] () => {
        ref var s = ref heap<slice<LimitsA>>(slice<LimitsA>([new((@string)"n", new ListA(new map<NameA, Quantity>{[(@string)"cpu"] = new(I: 1)})), new()]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<LimitsA>, slice<LimitsB>>();
        v[0].List[memˢ] = new Quantity(I: 2);
        v[1].List = new ListB(new map<NameB, Quantity>{[(@string)"new"] = new(I: 3)});
        return fmt.Sprint(s[0].List[memˢ].I, s[1].List[newˢ].I, v[0].Name);
    });
    @try("map and reflect", [GoFunc("maps.func9")] () => {
        ref var m = ref heap<map<NameA, nint>>(new map<NameA, nint>{[(@string)"a"] = 1}, out var Ꮡm);
        var v = ~Ꮡm.Reinterpret<map<NameA, nint>, map<NameB, nint>>();
        var r = reflect.ValueOf(v);
        r.SetMapIndex(reflect.ValueOf((NameB)(@string)"b"), reflect.ValueOf((nint)2));
        var evalᴛ2 = r.Type();
        var evalᴛ3 = r.Len();
        var evalᴛ4 = reflect.ValueOf((NameB)(@string)"a");
        var evalᴛ5 = r.MapIndex(evalᴛ4);
        var evalᴛ6 = r.Pointer();
        var evalᴛ7 = reflect.ValueOf(m);
        var evalᴛ8 = evalᴛ7.Pointer();
        var evalᴛ9 = evalᴛ6 == evalᴛ8;
        var evalᴛ10 = reflect.DeepEqual(v, new map<NameB, nint>{[(@string)"a"] = 1, [(@string)"b"] = 2});
        var evalᴛ11 = reflect.DeepEqual(v, new map<NameB, nint>{[(@string)"a"] = 1, [(@string)"b"] = 3});
        return fmt.Sprint(evalᴛ2, evalᴛ3, m[(@string)"b"], evalᴛ5, evalᴛ9,
            evalᴛ10, evalᴛ11);
    });
    @try("map in an interface", [GoFunc("maps.func10")] () => {
        ref var m = ref heap<map<NameA, nint>>(new map<NameA, nint>{[(@string)"a"] = 1}, out var Ꮡm);
        any i = ~Ꮡm.Reinterpret<map<NameA, nint>, map<NameB, nint>>();
        var (_, isA) = i._<map<NameA, nint>>(ᐧ);
        var (b, isB) = i._<map<NameB, nint>>(ᐧ);
        return fmt.Sprintf("%v %v %T %v"u8, isA, isB, i, b);
    });
    @try("a number beside a map", [GoFunc("maps.func11")] () => {
        ref var s = ref heap<slice<SignedA>>(slice<SignedA>([new(new map<@string, nint>{["a"] = 1}, -1)]), out var Ꮡs);
        var v = ~Ꮡs.Reinterpret<slice<SignedA>, slice<SignedB>>();
        var read = v[0].N;
        v[0].N = 5;
        return fmt.Sprint(read, v[0].M["a"], s[0].N);
    });
    @try("a defined slice type", [GoFunc("maps.func12")] () => {
        ref var s = ref heap<slice<EnvA>>(out var Ꮡs);
        s = live();
        ref var t = ref heap<slice<@string>>(out var Ꮡt);
        t = slice<@string>(["a"]);
        var v = ~Ꮡs.Reinterpret<slice<EnvA>, EnvsB>();
        v[0].Name = "defined";
        var w = ~Ꮡt.Reinterpret<slice<@string>, Strs>();
        w[0] = (@string)"b";
        return fmt.Sprint(s, t);
    });
    func([GoFunc("maps.func13")] () => { GoFrame ᒐ = default; try {
        defer([GoFunc("maps.func13.1")] () => {
            var r = recover(); if (r != nil && !strings.Contains(fmt.Sprint(r), "managed pointer with no address")) {
                fmt.Println("map of pointers", r);
            }
        }, ref ᒐ);
        ref var m = ref heap<map<@string, ж<EnvA>>>(new map<@string, ж<EnvA>>{["a"] = Ꮡ(new EnvA("x", "1"))}, out var Ꮡm);
        var v = ~Ꮡm.Reinterpret<map<@string, ж<EnvA>>, map<@string, ж<EnvB>>>();
        if (v["a"].Name != "x"u8) {
            fmt.Println("map of pointers", v["a"].Name);
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } })();
}

} // end main_package
