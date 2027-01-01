global using Any = object;
global using Named = go.main_package.Namer;
global using Other = object;

namespace go;

using crypto = crypto_package;
using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using strings = strings_package;
using System.Runtime.CompilerServices;
using encoding;

partial class main_package {

partial interface Namer {
    @string Name();
}

partial struct user {
    public nint N;
}

internal static @string Name(this user u) { return fmt.Sprint("user", u.N); }

partial struct Δrecord {
    public Any A;
    public Named R;
    public cryptoꓸPublicKey K;
    public any P;
}

internal static reflect.Type typeOf<T, Tᴺ>() { return reflect.TypeFor<Tᴺ>(); }

internal static partial void @try(@string what, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(" ", what, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(" ", what, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void uses(reflect.Type t, any x) {
    ref var v = ref heap<reflect.Value>(reflect.ValueOf(x), out var Ꮡv);
    var vʗ1 = v;
    @try("asks", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("uses.func1")] () => {
        var empty = reflect.TypeFor<any>();
        return fmt.Sprint(t.Kind(), t.NumMethod(), vʗ1.Type().AssignableTo(t), vʗ1.Type().Implements(t), vʗ1.CanConvert(t), t.Implements(t), t.AssignableTo(empty), empty.AssignableTo(t));
    });
    var vʗ2 = v;
    @try("new", [GoFunc("uses.func2")] () => {
        var (p, q) = (reflect.New(t).Elem(), reflect.New(t).Elem());
        p.Set(vʗ2);
        q.Set(p);
        p.Set(reflect.Zero(t));
        return fmt.Sprint(q, " ", q.Elem().Type(), " ", p.IsNil(), " ", AreEqual(p.Type(), t));
    });
    var vʗ3 = v;
    @try("convert", [GoFunc("uses.func3")] () => {
        var w = vʗ3.Convert(t);
        return fmt.Sprint(w.Kind(), " ", w.Elem().Kind(), " ", w);
    });
    var vʗ4 = v;
    @try("map", [GoFunc("uses.func4")] () => {
        var m = reflect.MakeMap(reflect.MapOf(t, t));
        m.SetMapIndex(vʗ4, vʗ4);
        return fmt.Sprint(m.Len(), " ", m.MapIndex(vʗ4), " ", m.MapKeys()[0]);
    });
    var vʗ5 = v;
    @try("slice", [GoFunc("uses.func5")] () => {
        var s = reflect.Append(reflect.MakeSlice(reflect.SliceOf(t), 1, 2), vʗ5);
        s.Index(0).Set(vʗ5);
        return s;
    });
    var vʗ6 = v;
    @try("array", [GoFunc("uses.func6")] () => {
        var a = reflect.New(reflect.ArrayOf(2, t)).Elem();
        a.Index(1).Set(vʗ6);
        return a.Index(1);
    });
    var vʗ7 = v;
    @try("chan", [GoFunc("uses.func7")] () => {
        var c = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1);
        c.Send(vʗ7);
        var (r, ok) = c.Recv();
        return fmt.Sprint(r, " ", ok);
    });
    var vʗ8 = v;
    @try("func", [GoFunc("uses.func8")] () => {
        var f = reflect.MakeFunc(reflect.FuncOf([t], [t], false), [GoFunc("uses.func8.1")] (slice<reflect.Value> a) => a);
        return f.Call([vʗ8])[0];
    });
    var vʗ9 = v;
    @try("struct", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("uses.func9")] () => {
        var s = reflect.New(reflect.StructOf([new(Name: "F", Type: t, Tag: (@string)@"k:""v""")])).Elem();
        s.Field(0).Set(vʗ9);
        return fmt.Sprint(s, " ", s.Type().Field(0).Tag.Get("k"));
    });
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object storedˢ = (@string)"stored"u8;

internal partial struct main_i /*dyn*/ {
    public Any A;
}

internal partial struct main_iᴛ1 /*dyn*/ {
    public any A;
}

internal static partial void main() {
    var rt = reflect.TypeFor<Δrecord>();
    for (nint i = 0; i < rt.NumField(); i++) {
        fmt.Println(rt.Field(i).Name, rt.Field(i).Type, rt.Field(i).Type.Name());
        uses(rt.Field(i).Type, new user(i));
    }
    fmt.Println("type parameter");
    uses(typeOf<Any, Anyᴅ>(), (nint)7);
    uses(typeOf<Named, Namedᴅ>(), new user(7));

    var named = rt.Field(1).Type;
    fmt.Println(reflect.TypeFor<nint>().AssignableTo(named), reflect.TypeFor<nint>().Implements(named), reflect.ValueOf((nint)5).CanConvert(named), named.Method(0).Name);
    var namedʗ1 = named;
    @try("refused", [GoFunc("main.func1")] () => {
        reflect.New(namedʗ1).Elem().Set(reflect.ValueOf((nint)5));
        return storedˢ;
    });

    var st = reflect.StructOf(slice<reflect.StructField>([new(Name: "A", Type: rt.Field(0).Type)]));
    var plain = reflect.StructOf(slice<reflect.StructField>([new(Name: "A", Type: rt.Field(3).Type)]));
    fmt.Println(st, AreEqual(st, reflect.TypeOf(new main_i())), plain, AreEqual(plain, reflect.TypeOf(new main_iᴛ1())), AreEqual(st, plain));

    ref var r = ref heap(new Δrecord(), out var Ꮡr);
    var dst = reflect.ValueOf(Ꮡr).Elem();
    for (nint i = 0; i < dst.NumField(); i++) {
        var n = reflect.New(rt.Field(i).Type).Elem();
        n.Set(reflect.ValueOf(new user(10 + i)));
        dst.Field(i).Set(n);
    }
    var evalᴛ1 = r.R.Name();
    fmt.Println(r.A, evalᴛ1, r.K, r.P);

    foreach (var (i, v) in range(slice<reflect.Value>([reflect.ValueOf((nint)7), reflect.ValueOf(new user(8))]))) {
        built(rt.Field(i).Type, v);
    }
    asserted(rt.Field(0).Type, rt.Field(1).Type);
    declared();
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly object plainˢ = (@string)"plain"u8;
private static readonly object stringerˢ = (@string)"Stringer"u8;
private static readonly object noneˢ = (@string)"none"u8;
private static readonly object sentˢ = (@string)"sent"u8;

internal static partial void built(reflect.Type t, reflect.Value v) {
    [GoFunc("built.func1")] slice<reflect.Type> over(reflect.Type tΔ1) => slice<reflect.Type>([reflect.SliceOf(tΔ1), reflect.SliceOf(reflect.SliceOf(tΔ1)), reflect.MapOf(reflect.TypeFor<@string>(), tΔ1), reflect.MapOf(tΔ1, reflect.TypeFor<nint>()), reflect.ArrayOf(2, tΔ1), reflect.ChanOf(reflect.BothDir, tΔ1), reflect.FuncOf([tΔ1], [tΔ1], false), reflect.PointerTo(tΔ1), reflect.PointerTo(reflect.SliceOf(tΔ1)), reflect.StructOf(slice<reflect.StructField>([new(Name: "G", Type: reflect.SliceOf(tΔ1))]))
        ]);
    var (types, again, plain) = (over(t), over(t), over(reflect.TypeFor<any>()));
    fmt.Println("built over", t);
    foreach (var (i, b) in range(types)) {
        fmt.Println(" ", b, AreEqual(b, again[i]), AreEqual(b, plain[i]), b.AssignableTo(plain[i]), plain[i].AssignableTo(b));
    }
    var (sliceT, mapT, keyT, arrayT, chanT, funcT, structT) = (types[0], types[2], types[3], types[4], types[5], types[6], types[9]);
    fmt.Println(" ", AreEqual(sliceT.Elem(), t), AreEqual(types[1].Elem(), sliceT), AreEqual(mapT.Elem(), t), AreEqual(keyT.Key(), t), AreEqual(arrayT.Elem(), t), AreEqual(chanT.Elem(), t), AreEqual(funcT.In(0), t), AreEqual(funcT.Out(0), t), AreEqual(types[7].Elem(), t), AreEqual(structT.Field(0).Type, sliceT));

    var sliceTʗ1 = sliceT;
    var vʗ1 = v;
    [GoFunc("built.func2")] reflect.Value Δslice() {
        var s = reflect.MakeSlice(sliceTʗ1, 2, 3);
        s.Index(0).Set(vʗ1);
        return s;
    }
    var mapTʗ1 = mapT;
    var vʗ2 = v;
    [GoFunc("built.func3")] reflect.Value dict() {
        var m = reflect.MakeMap(mapTʗ1);
        m.SetMapIndex(reflect.ValueOf("k"), vʗ2);
        return m;
    }
    var arrayTʗ1 = arrayT;
    var vʗ3 = v;
    [GoFunc("built.func4")] reflect.Value Δarray() {
        var a = reflect.New(arrayTʗ1).Elem();
        a.Index(1).Set(vʗ3);
        return a;
    }
    var arrayʗ1 = Δarray;
    var dictʗ1 = dict;
    var sliceʗ1 = Δslice;
    @try("reads", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func5")] () => {
        var (s, m, a) = (sliceʗ1(), dictʗ1(), arrayʗ1());
        return fmt.Sprint(s.Type(), s.Index(0).Type(), s.Slice(0, 1).Type(), s.Index(0).Addr().Type(), m.Type(), m.MapIndex(reflect.ValueOf("k")).Type(), a.Type(), a.Index(1).Type(), a.Slice(0, 1).Type());
    });
    var sliceʗ2 = Δslice;
    var sliceTʗ2 = sliceT;
    var vʗ4 = v;
    @try("appends", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func6")] () => {
        var s = reflect.AppendSlice(reflect.Append(sliceʗ2(), vʗ4), sliceʗ2());
        var p = reflect.New(sliceTʗ2);
        p.Elem().Set(s);
        p.Elem().Grow(4);
        return fmt.Sprint(s.Type(), s.Len(), s.Index(3), reflect.Copy(p.Elem(), sliceʗ2()), p.Type(), p.Elem());
    });
    var sliceʗ3 = Δslice;
    var structTʗ1 = structT;
    var typesʗ1 = types;
    @try("nested", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func7")] () => {
        var s = reflect.MakeSlice(typesʗ1[1], 1, 1);
        s.Index(0).Set(sliceʗ3());
        var w = reflect.New(structTʗ1).Elem();
        w.Field(0).Set(sliceʗ3());
        return fmt.Sprint(s.Type(), s, w.Type(), w.Field(0).Type(), w);
    });
    var dictʗ2 = dict;
    var keyTʗ1 = keyT;
    var vʗ5 = v;
    @try("ranges", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func8")] () => {
        var it = dictʗ2().MapRange();
        it.Next();
        var k = reflect.MakeMap(keyTʗ1);
        k.SetMapIndex(vʗ5, reflect.ValueOf((nint)1));
        return fmt.Sprint(it.Value().Type(), it.Value(), k.MapKeys()[0].Type(), k.MapIndex(vʗ5));
    });
    var chanTʗ1 = chanT;
    var funcTʗ1 = funcT;
    var vʗ6 = v;
    @try("calls", [GoFunc("built.func9")] () => {
        var f = reflect.MakeFunc(funcTʗ1, [GoFunc("built.func9.1")] (slice<reflect.Value> a) => a);
        var o = f.Call([vʗ6])[0];
        var c = reflect.MakeChan(chanTʗ1, 1);
        c.Send(vʗ6);
        var (_, got, ok) = reflect.Select([new(Dir: reflect.SelectRecv, Chan: c)]);
        return fmt.Sprint(f.Type(), o.Type(), o, c.Type(), got.Type(), got, ok);
    });

    var arrayʗ2 = Δarray;
    var dictʗ3 = dict;
    var sliceʗ4 = Δslice;
    var sliceTʗ3 = sliceT;
    var vʗ7 = v;
    @try("holds", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func10")] () => {
        ref var x = ref heap<any>(out var Ꮡx);
        reflect.ValueOf(Ꮡx).Elem().Set(sliceʗ4());
        var w = reflect.ValueOf(Ꮡx.ValueSlot);
        w.Index(1).Set(vʗ7);
        var evalᴛ1 = dictʗ3();
        var evalᴛ2 = evalᴛ1.Interface();
        var evalᴛ3 = arrayʗ2();
        var evalᴛ4 = evalᴛ3.Interface();
        var evalᴛ5 = reflect.New(t);
        var evalᴛ6 = evalᴛ5.Interface();
        var evalᴛ7 = reflect.TypeOf(Ꮡx.ValueSlot);
        var evalᴛ8 = AreEqual(evalᴛ7, sliceTʗ3);
        var evalᴛ9 = w.Type();
        return fmt.Sprintf("%T %T %T %T %v %v %v"u8, Ꮡx.ValueSlot, evalᴛ2, evalᴛ4, evalᴛ6, evalᴛ8, AreEqual(evalᴛ9, sliceTʗ3), Ꮡx.ValueSlot);
    });
    var arrayʗ3 = Δarray;
    var sliceʗ5 = Δslice;
    var sliceTʗ4 = sliceT;
    var vʗ8 = v;
    @try("equal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func11")] () => {
        var (a, p) = (arrayʗ3().Interface(), reflect.New(sliceTʗ4));
        var m = new map<any, nint>{[a] = 1};
        var evalᴛ10 = arrayʗ3();
        var evalᴛ11 = evalᴛ10.Interface();
        var evalᴛ12 = AreEqual(a, evalᴛ11);
        var evalᴛ13 = AreEqual(a, ((any)(nint)1));
        var evalᴛ14 = arrayʗ3();
        var evalᴛ15 = evalᴛ14.Interface();
        var evalᴛ16 = p.Interface();
        var evalᴛ17 = p.Interface();
        var evalᴛ18 = AreEqual(evalᴛ16, evalᴛ17);
        var evalᴛ19 = p.Elem();
        var evalᴛ20 = evalᴛ19.Addr();
        var evalᴛ21 = evalᴛ20.Interface();
        var evalᴛ22 = p.Interface();
        var evalᴛ23 = AreEqual(evalᴛ21, evalᴛ22);
        var evalᴛ24 = p.Interface();
        var evalᴛ25 = reflect.New(sliceTʗ4);
        var evalᴛ26 = evalᴛ25.Interface();
        var evalᴛ27 = AreEqual(evalᴛ24, evalᴛ26);
        var evalᴛ28 = sliceʗ5();
        var evalᴛ29 = evalᴛ28.Interface();
        var evalᴛ30 = sliceʗ5();
        var evalᴛ31 = evalᴛ30.Interface();
        var evalᴛ32 = reflect.DeepEqual(evalᴛ29, evalᴛ31);
        var evalᴛ33 = sliceʗ5();
        var evalᴛ34 = evalᴛ33.Interface();
        var evalᴛ35 = vʗ8.Interface();
        var evalᴛ36 = reflect.DeepEqual(evalᴛ34, global::go.golib.DeclaredType.Of(slice<Other>([evalᴛ35, default]), typeof(slice<Otherᴅ>)));
        return fmt.Sprint(evalᴛ12, evalᴛ13, m[evalᴛ15], evalᴛ18, evalᴛ23, evalᴛ27,
            evalᴛ32, evalᴛ36);
    });
    var sliceʗ6 = Δslice;
    @try("unequal", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func12")] () => {
        var x = sliceʗ6().Interface();
        return AreEqual(x, x);
    });
    var sliceʗ7 = Δslice;
    @try("unhashed", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func13")] () => new map<any, nint>{[sliceʗ7().Interface()] = 1});
    var arrayʗ4 = Δarray;
    var dictʗ4 = dict;
    var sliceʗ8 = Δslice;
    @try("json", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func14")] () => {
        var (j, err) = json.Marshal(slice<any>([sliceʗ8().Interface(), dictʗ4().Interface(), arrayʗ4().Interface()]));
        return fmt.Sprint((@string)j, err);
    });
    var sliceʗ9 = Δslice;
    @try("not an int", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func15")] () => sliceʗ9().Interface()._<nint>());
    var sliceʗ10 = Δslice;
    @try("switch", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func16")] () => {
        switch (sliceʗ10().Interface().type()) {
        case nint _:
        case slice<any> _:
        case map<@string, any> _: {
            return plainˢ;
        }
        case {} ᴛ0 when ᴛ0._<fmt.Stringer>(out var _): {
            return stringerˢ;
        }}

        return noneˢ;
    });

    ref var odd = ref heap<reflect.Value>(reflect.ValueOf(slice<any>([(nint)1])), out var Ꮡodd);
    var oddʗ1 = odd;
    var sliceTʗ5 = sliceT;
    @try("set", [GoFunc("built.func17")] () => {
        reflect.New(sliceTʗ5).Elem().Set(oddʗ1);
        return storedˢ;
    });
    var sliceʗ11 = Δslice;
    @try("set back", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func18")] () => {
        reflect.ValueOf(@new<slice<any>>()).Elem().Set(sliceʗ11());
        return storedˢ;
    });
    var oddʗ2 = odd;
    var sliceʗ12 = Δslice;
    @try("convert", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func19")] () => sliceʗ12().Convert(oddʗ2.Type()));
    var sliceʗ13 = Δslice;
    @try("call", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func20")] () => reflect.ValueOf([GoFunc("built.func20.1")] (slice<any> _Δp0) => {
        }).Call(slice<reflect.Value>([sliceʗ13()])));
    if (t.NumMethod() > 0) {
        var oddʗ3 = odd;
        var sliceʗ14 = Δslice;
        @try("wrong element", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func21")] () => {
            sliceʗ14().Index(0).Set(oddʗ3);
            return storedˢ;
        });
        var dictʗ5 = dict;
        var oddʗ4 = odd;
        @try("wrong entry", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func22")] () => {
            dictʗ5().SetMapIndex(reflect.ValueOf("k"), oddʗ4);
            return storedˢ;
        });
        var oddʗ5 = odd;
        var sliceʗ15 = Δslice;
        @try("wrong append", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("built.func23")] () => reflect.Append(sliceʗ15(), oddʗ5));
        var chanTʗ2 = chanT;
        var oddʗ6 = odd;
        @try("wrong send", [GoFunc("built.func24")] () => {
            reflect.MakeChan(chanTʗ2, 1).Send(oddʗ6);
            return sentˢ;
        });
    }
}

internal static bool @is<T>(any x) {
    var (_, ok) = x._<T>(ᐧ, []);
    return ok;
}

internal static bool isSlice<T>(any x) {
    var (_, ok) = x._<slice<T>>(ᐧ, []);
    return ok;
}

internal static bool inSwitch<T>(any x) {
    switch (x.type()) {
    case {} ᴛ0 when ᴛ0._<slice<T>>(out var _, []): {
        return true;
    }}

    return false;
}

internal static partial void asserted(reflect.Type t, reflect.Type named) {
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("asserted.func1")] void ask(@string what, bool want, Func<bool> fΔ1) {
        @try(what, [MethodImpl(MethodImplOptions.NoInlining), GoFunc("asserted.func1.1")] () => fΔ1());
    }
    [MethodImpl(MethodImplOptions.NoInlining), GoFunc("asserted.func2")] void undecided(@string what, bool want, Func<bool> fΔ2) { GoFrame ᒐ = default; try {
        defer([GoFunc("asserted.func2.1")] () => {
            var r = recover(); if (r != nil && !strings.Contains(fmt.Sprint(r), "does not tell the two apart")) {
                fmt.Println(" ", what, "PANIC", r);
            }
        }, ref ᒐ);
        var got = fΔ2(); if (got != want) {
            fmt.Println(" ", what, "answers", got);
        }
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }
    ref var s = ref heap<reflect.Value>(out var Ꮡs);
    s = reflect.MakeSlice(reflect.SliceOf(t), 1, 1);
    ref var m = ref heap<reflect.Value>(out var Ꮡm);
    m = reflect.MakeMap(reflect.MapOf(reflect.TypeFor<@string>(), t));
    ref var a = ref heap<reflect.Value>(out var Ꮡa);
    a = reflect.New(reflect.ArrayOf(2, t)).Elem();
    ref var c = ref heap<reflect.Value>(out var Ꮡc);
    c = reflect.MakeChan(reflect.ChanOf(reflect.BothDir, t), 1);
    ref var f = ref heap<reflect.Value>(reflect.Zero(reflect.FuncOf([t], default, false)), out var Ꮡf);
    var sʗ1 = s;
    ask("[]any", false, [GoFunc("asserted.func3")] () => {
        var (_, ok) = sʗ1.Interface()._<slice<any>>(ᐧ);
        return ok;
    });
    var sʗ2 = s;
    ask("[]Any", true, [GoFunc("asserted.func4")] () => {
        var (_, ok) = sʗ2.Interface().AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
        return ok;
    });
    var sʗ3 = s;
    undecided("TypeAssert", false, [GoFunc("asserted.func5")] () => {
        var (_, ok) = reflect.TypeAssert<slice<any>>(sʗ3);
        return ok;
    });
    var mʗ1 = m;
    ask("map any", false, [GoFunc("asserted.func6")] () => {
        var (_, ok) = mʗ1.Interface()._<map<@string, any>>(ᐧ);
        return ok;
    });
    var mʗ2 = m;
    ask("map Any", true, [GoFunc("asserted.func7")] () => {
        var (_, ok) = mʗ2.Interface().AsGoType(typeof(map<@string, Anyᴅ>))._<map<@string, Any>>(ᐧ);
        return ok;
    });
    var aʗ1 = a;
    ask("[2]any", false, [GoFunc("asserted.func8")] () => {
        var (_, ok) = aʗ1.Interface().AsGoType(typeof(array<any>))._<array<any>>(ᐧ, 2);
        return ok;
    });
    var aʗ2 = a;
    ask("[2]Any", true, [GoFunc("asserted.func9")] () => {
        var (_, ok) = aʗ2.Interface().AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(ᐧ, 2);
        return ok;
    });
    var aʗ3 = a;
    ask("[3]Any", false, [GoFunc("asserted.func10")] () => {
        var (_, ok) = aʗ3.Interface().AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(ᐧ, 3);
        return ok;
    });
    var cʗ1 = c;
    undecided("chan any", false, [GoFunc("asserted.func11")] () => {
        var (_, ok) = cʗ1.Interface().AsGoType(typeof(channel<any>))._ᶜʰ<channel<any>>(ᐧ, GoChanDir.Both);
        return ok;
    });
    var cʗ2 = c;
    ask("chan Any", true, [GoFunc("asserted.func12")] () => {
        var (_, ok) = cʗ2.Interface().AsGoType(typeof(channel<Anyᴅ>))._ᶜʰ<channel<Any>>(ᐧ, GoChanDir.Both);
        return ok;
    });
    var fʗ1 = f;
    ask("func any", false, [GoFunc("asserted.func13")] () => {
        var (_, ok) = fʗ1.Interface()._ᶠ<Action<any>>(ᐧ);
        return ok;
    });
    var fʗ2 = f;
    ask("func Any", true, [GoFunc("asserted.func14")] () => {
        var (_, ok) = fʗ2.Interface().AsGoType(typeof(Action<Anyᴅ>))._ᶠ<Action<Any>>(ᐧ);
        return ok;
    });
    ask("*any", false, [GoFunc("asserted.func15")] () => {
        var (_, ok) = reflect.New(t).Interface()._<ж<any>>(ᐧ);
        return ok;
    });
    ask("*Any", true, [GoFunc("asserted.func16")] () => {
        var (_, ok) = reflect.New(t).Interface().AsGoType(typeof(ж<Anyᴅ>))._<ж<Any>>(ᐧ);
        return ok;
    });
    var sʗ4 = s;
    ask("*[]any", false, [GoFunc("asserted.func17")] () => {
        var (_, ok) = reflect.New(sʗ4.Type()).Interface()._<ж<slice<any>>>(ᐧ);
        return ok;
    });
    ask("[]Namer", false, [GoFunc("asserted.func18")] () => {
        var (_, ok) = reflect.Zero(reflect.SliceOf(named)).Interface()._<slice<Namer>>(ᐧ);
        return ok;
    });
    var aʗ4 = a;
    undecided("== []any", false, [GoFunc("asserted.func19")] () => AreEqual(aʗ4.Interface(), ((any)new any[]{}.array(2))));
    var sʗ5 = s;
    ask("[]Other", false, [GoFunc("asserted.func20")] () => {
        var (_, ok) = sʗ5.Interface().AsGoType(typeof(slice<Otherᴅ>))._<slice<Other>>(ᐧ);
        return ok;
    });
    var aʗ5 = a;
    ask("*[2]any", false, [GoFunc("asserted.func21")] () => {
        var (_, ok) = reflect.New(aʗ5.Type()).Interface().AsGoType(typeof(ж<array<any>>))._<ж<array<any>>>(ᐧ, 2);
        return ok;
    });
    var aʗ6 = a;
    ask("*[2]Any", true, [GoFunc("asserted.func22")] () => {
        var (_, ok) = reflect.New(aʗ6.Type()).Interface().AsGoType(typeof(ж<array<Anyᴅ>>))._<ж<array<Any>>>(ᐧ, 2);
        return ok;
    });
    var sʗ6 = s;
    ask("must any", false, [GoFunc("asserted.func23")] () => sʗ6.Interface()._<slice<any>>() == nil);
    var sʗ7 = s;
    ask("must Other", false, [GoFunc("asserted.func24")] () => sʗ7.Interface().AsGoType(typeof(slice<Otherᴅ>))._<slice<Other>>() == nil);
    var fʗ3 = f;
    ask("must func", false, [GoFunc("asserted.func25")] () => fʗ3.Interface()._ᶠ<Action<any>>() == nil);
    var sʗ8 = s;
    ask("must Any", true, [GoFunc("asserted.func26")] () => len(sʗ8.Interface().AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>()) == 1);
    ref var sized = ref heap<reflect.Value>(reflect.MakeFunc(reflect.FuncOf(slice<reflect.Type>([a.Type()]), default, false), [GoFunc("asserted.func27")] (slice<reflect.Value> _Δp0) => default), out var Ꮡsized);
    var sizedʗ1 = sized;
    ask("func [2]any", false, [GoFunc("asserted.func28")] () => {
        var (_, ok) = sizedʗ1.Interface().AsGoType(typeof(Action<array<any>>))._ᶠ<Action<array<any>>>(ᐧ, "func([2])");
        return ok;
    });
    var sizedʗ2 = sized;
    ask("func [2]Any", true, [GoFunc("asserted.func29")] () => {
        var (_, ok) = sizedʗ2.Interface().AsGoType(typeof(Action<array<Anyᴅ>>))._ᶠ<Action<array<Any>>>(ᐧ, "func([2])");
        return ok;
    });
    var sʗ9 = s;
    undecided("generic any", false, [GoFunc("asserted.func30")] () => @is<slice<any>>(sʗ9.Interface()));
    var sʗ10 = s;
    undecided("generic Any", true, [GoFunc("asserted.func31")] () => @is<slice<Any>>(sʗ10.Interface()));
    var fʗ4 = f;
    undecided("generic func", false, [GoFunc("asserted.func32")] () => @is<Action<any>>(fʗ4.Interface()));
    var sʗ11 = s;
    undecided("generic slice", false, [GoFunc("asserted.func33")] () => isSlice<any>(sʗ11.Interface()));
    var sʗ12 = s;
    undecided("generic switch", false, [GoFunc("asserted.func34")] () => inSwitch<any>(sʗ12.Interface()));
    var sʗ13 = s;
    ask("generic int", false, [GoFunc("asserted.func35")] () => @is<nint>(sʗ13.Interface()) || isSlice<nint>(sʗ13.Interface()) || inSwitch<nint>(sʗ13.Interface()));
    var sʗ14 = s;
    ask("switch both", true, [GoFunc("asserted.func36")] () => {
        switch (sʗ14.Interface().type()) {
        case slice<any> _:
        case {} ᴛ1 when ᴛ1.AsGoType(typeof(slice<Otherᴅ>))._<slice<Other>>(out var _): {
            return false;
        }
        case {} ᴛ0 when ᴛ0.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(out var _): {
            return true;
        }}

        return false;
    });
    var sʗ15 = s;
    ask("switch", true, [GoFunc("asserted.func37")] () => {
        switch (sʗ15.Interface().type()) {
        case nint x: {
            return x == 0;
        }
        case {} Δx when Δx.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(out var x): {
            return len(x) == 1;
        }}
        return false;
    });
    var mʗ3 = m;
    ask("switch map", true, [GoFunc("asserted.func38")] () => {
        switch (mʗ3.Interface().type()) {
        case nint _:
        case {} ᴛ1 when ᴛ1.AsGoType(typeof(map<@string, Anyᴅ>))._<map<@string, Any>>(out var _): {
            return true;
        }}

        return false;
    });
    var aʗ7 = a;
    ask("switch array", true, [GoFunc("asserted.func39")] () => {
        switch (aʗ7.Interface().type()) {
        case {} Δx when Δx.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(out var x, 3): {
            return false;
        }
        case {} Δx when Δx.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(out var x, 2): {
            x = x.Clone();
            return x[0] == nil;
        }}
        return false;
    });
    var cʗ3 = c;
    ask("switch chan", true, [GoFunc("asserted.func40")] () => {
        switch (cʗ3.Interface().type()) {
        case {} Δᴛ0 when Δᴛ0.AsGoType(typeof(/*<-*/channel<Anyᴅ>))._</*<-*/channel<Any>>(out var ᴛ0) && ᴛ0.HasDirection(GoChanDir.Recv): {
            return false;
        }
        case {} Δᴛ0 when Δᴛ0.AsGoType(typeof(channel<Anyᴅ>))._<channel<Any>>(out var ᴛ0) && ᴛ0.HasDirection(GoChanDir.Both): {
            return true;
        }}

        return false;
    });
}

internal static void declared() {
    @string kinds = "";
    foreach (var (_, x) in range(slice<any>([global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>)), global::go.golib.DeclaredType.Of(new map<@string, Any>{["k"] = (nint)1}, typeof(map<@string, Anyᴅ>)), global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>)), global::go.golib.DeclaredType.Of(new channel<Any>(0), typeof(channel<Anyᴅ>)), global::go.golib.DeclaredType.Of(new /*<-*/channel<Any>(0, GoChanDir.Recv), typeof(/*<-*/channel<Anyᴅ>)), global::go.golib.DeclaredType.Of(@new<Any>(), typeof(ж<Anyᴅ>)), global::go.golib.DeclaredType.Of(slice<Named>([default, default]), typeof(slice<Namedᴅ>)), (nint)1]))) {
        switch (x.type()) {
        case nint y: {
            kinds += fmt.Sprint("int ", y);
            break;
        }
        case {} Δy when Δy.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(out var y): {
            kinds += fmt.Sprint("slice ", len(y), " ");
            break;
        }
        case {} Δy when Δy.AsGoType(typeof(slice<Namedᴅ>))._<slice<Named>>(out var y): {
            kinds += fmt.Sprint("named ", len(y), " ");
            break;
        }
        case {} ᴛ0 when ᴛ0.AsGoType(typeof(map<@string, Anyᴅ>))._<map<@string, Any>>(out var _):
        case {} ᴛ1 when ᴛ1.AsGoType(typeof(ж<Anyᴅ>))._<ж<Any>>(out var _): {
            var y = x;
            kinds += "map or pointer "u8;
            break;
        }
        case {} Δy when Δy.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(out var y, 2): {
            y = y.Clone();
            kinds += fmt.Sprint("array ", len(y), " ");
            break;
        }
        case {} Δᴛ0 when Δᴛ0.AsGoType(typeof(/*<-*/channel<Anyᴅ>))._</*<-*/channel<Any>>(out var y) && y.HasDirection(GoChanDir.Recv): {
            kinds += fmt.Sprint("receive ", y == nil, " ");
            break;
        }
        case {} Δᴛ0 when Δᴛ0.AsGoType(typeof(channel<Anyᴅ>))._<channel<Any>>(out var y) && y.HasDirection(GoChanDir.Both): {
            kinds += fmt.Sprint("chan ", y == nil, " ");
            break;
        }}
    }
    var (_, ok) = ((any)global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>))).AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
    var (_, ok2) = ((any)global::go.golib.DeclaredType.Of(new map<@string, Any>{}, typeof(map<@string, Anyᴅ>))).AsGoType(typeof(map<@string, Anyᴅ>))._<map<@string, Any>>(ᐧ);
    fmt.Println(kinds, ok, ok2);
}

} // end main_package
