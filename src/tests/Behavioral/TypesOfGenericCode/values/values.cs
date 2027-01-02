global using Any = object;

namespace go.TypesOfGenericCode;

using fmt = fmt_package;
using static reflect_package;
using sort = sort_package;
using MethodImplAttribute = global::System.Runtime.CompilerServices.MethodImplAttribute;
using MethodImplOptions = global::System.Runtime.CompilerServices.MethodImplOptions;
using reflect = reflect_package;
using ꓸꓸꓸAny = variadic<Any>;

partial class values_package {

partial struct D /*[]Any*/;
[GoType("[]/*<-*/channel<nint>")] partial struct DR;
[GoDescriptorType(Self = typeof(Func<slice<Anyᴅ>, global::go.golib.RecvChanᴅ<nint>, slice<Anyᴅ>>))] public delegate slice<Any> FD(slice<Any> _Δp0, /*<-*/channel<nint> _Δp1);
partial struct S {
    public slice<Any> L;
    public slice</*<-*/channel<nint>> C;
    public map<@string, Any> M;
    public Func<slice<Any>, nint> F;
    public Box<slice<Any>> B;
    public array<Any> A = new(2);
    public ж<slice<Any>> P;
}
partial struct Box<T> {
    public T V;
}

internal static any toAny<T>(T v) {
    v = v.ΔCopy();

    return (v).OrTypedNilOf();
}

internal static reflect.Value val<T>(T v) {
    v = v.ΔCopy();

    return ValueOf((v).OrTypedNilOf());
}

internal static reflect.Type typ<T>(T v) {
    v = v.ΔCopy();

    return TypeOf((v).OrTypedNilOf());
}

internal static partial reflect.Value zero<T>() { return Zero(TypeOf((ж<T>)nil).Elem()); }
internal static reflect.Value made<T, Tᴺ>() { return New(TypeFor<Tᴺ>()).Elem(); }
internal static reflect.Value made2<T>() { return made<T, T>(); }

internal static partial void @try(@string n, Func<any> f) { GoFrame ᒐ = default; try {
    defer([GoFunc("try.func1")] () => {
        var r = recover(); if (r != nil) {
            fmt.Println(n, "PANIC", r);
        }
    }, ref ᒐ);
    fmt.Println(n, f());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal partial struct Run_d /*dyn*/ {
    public D D;
    public DR R;
    public FD F;
}

public static void Run() {
    var ch = new channel<nint>(1);
    ref var L = ref heap<slice<Any>>(out var ᏑL);
    L = slice<Any>([(nint)1, (@string)"a"]);
    var C = slice</*<-*/channel<nint>>([ch.AsRecvOnly()]);
    @try("append", [GoFunc("Run.func1")] () => Append(ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>))), val(ᏑL.ValueSlot)).Len());
    @try("appendslice", [GoFunc("Run.func2")] () => AppendSlice(ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>))), val(ᏑL.ValueSlot)).Len());
    @try("appendslice2", [GoFunc("Run.func3")] () => AppendSlice(val(ᏑL.ValueSlot), ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>)))).Len());
    var Cʗ1 = C;
    @try("appendslice c", [GoFunc("Run.func4")] () => AppendSlice(ValueOf(global::go.golib.DeclaredType.Of(Cʗ1, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), val(Cʗ1)).Len());
    var Cʗ2 = C;
    @try("appendslice c2", [GoFunc("Run.func5")] () => AppendSlice(val(Cʗ2), ValueOf(global::go.golib.DeclaredType.Of(Cʗ2, typeof(slice<global::go.golib.RecvChanᴅ<nint>>)))).Len());
    @try("copy", [GoFunc("Run.func6")] () => Copy(ValueOf(global::go.golib.DeclaredType.Of(slice<Any>([(nint)0, (nint)0]), typeof(slice<Anyᴅ>))), val(ᏑL.ValueSlot)));
    var Cʗ3 = C;
    @try("copy c", [GoFunc("Run.func7")] () => Copy(ValueOf(global::go.golib.DeclaredType.Of(slice</*<-*/channel<nint>>([default]), typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), val(Cʗ3)));
    var Cʗ4 = C;
    @try("copy c2", [GoFunc("Run.func8")] () => Copy(val(slice</*<-*/channel<nint>>([default])), ValueOf(global::go.golib.DeclaredType.Of(Cʗ4, typeof(slice<global::go.golib.RecvChanᴅ<nint>>)))));
    ref var s = ref heap(new S(), out var Ꮡs);
    ref var v = ref heap<reflect.Value>(ValueOf(Ꮡs).Elem(), out var Ꮡv);
    var vʗ1 = v;
    @try("set L", [GoFunc("Run.func9")] () => {
        vʗ1.Field(0).Set(val(ᏑL.ValueSlot));
        return global::go.golib.DeclaredType.Of(Ꮡs.Value.L, typeof(slice<Anyᴅ>));
    });
    var Cʗ5 = C;
    var vʗ2 = v;
    @try("set C", [GoFunc("Run.func10")] () => {
        vʗ2.Field(1).Set(val(Cʗ5));
        return len(Ꮡs.Value.C);
    });
    var vʗ3 = v;
    @try("set M", [GoFunc("Run.func11")] () => {
        vʗ3.Field(2).Set(val(new map<@string, Any>{["k"] = (nint)1}));
        return global::go.golib.DeclaredType.Of(Ꮡs.Value.M, typeof(map<@string, Anyᴅ>));
    });
    var vʗ4 = v;
    @try("set F", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func12")] () => {
        vʗ4.Field(3).Set(val([GoFunc("Run.func12.1")] nint (slice<Any> x) => len(x)));
        return Ꮡs.Value.F(ᏑL.ValueSlot);
    });
    var vʗ5 = v;
    @try("set B", [GoFunc("Run.func13")] () => {
        vʗ5.Field(4).Set(val(new Box<slice<Any>>(ᏑL.ValueSlot)));
        return Ꮡs.Value.B;
    });
    var vʗ6 = v;
    @try("set A", [GoFunc("Run.func14")] () => {
        vʗ6.Field(5).Set(val(array<Any>([(nint)1, (nint)2])));
        return global::go.golib.DeclaredType.Of(Ꮡs.Value.A.Clone(), typeof(array<Anyᴅ>));
    });
    var vʗ7 = v;
    @try("set P", [GoFunc("Run.func15")] () => {
        vʗ7.Field(6).Set(val(ᏑL));
        return global::go.golib.DeclaredType.Of(Ꮡs.Value.P.ValueSlot, typeof(slice<Anyᴅ>));
    });
    ref var d = ref heap(new Run_d(), out var Ꮡd);
    ref var dv = ref heap<reflect.Value>(ValueOf(Ꮡd).Elem(), out var Ꮡdv);
    var dvʗ1 = dv;
    @try("set D", [GoFunc("Run.func16")] () => {
        dvʗ1.Field(0).Set(val(ᏑL.ValueSlot));
        return Ꮡd.Value.D;
    });
    var Cʗ6 = C;
    var dvʗ2 = dv;
    @try("set R", [GoFunc("Run.func17")] () => {
        dvʗ2.Field(1).Set(val(Cʗ6));
        return len(Ꮡd.Value.R);
    });
    var dvʗ3 = dv;
    @try("set FD", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func18")] () => {
        dvʗ3.Field(2).Set(val([GoFunc("Run.func18.1")] slice<Any> (slice<Any> a, /*<-*/channel<nint> c) => a));
        return global::go.golib.DeclaredType.Of(Ꮡd.Value.F(ᏑL.ValueSlot, default), typeof(slice<Anyᴅ>));
    });
    var vʗ8 = v;
    @try("set L D", [GoFunc("Run.func19")] () => {
        vʗ8.Field(0).Set(val((D)ᏑL.ValueSlot));
        return global::go.golib.DeclaredType.Of(Ꮡs.Value.L, typeof(slice<Anyᴅ>));
    });
    @try("fd", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func20")] () => fmt.Sprint(typ([GoFunc("Run.func20.1")] slice<Any> (slice<Any> a, /*<-*/channel<nint> c) => a).AssignableTo(TypeFor<FD>()), AreEqual(typ(default(FD)!), TypeFor<FD>())));
    var Cʗ7 = C;
    var vʗ9 = v;
    @try("setidx", [GoFunc("Run.func21")] () => {
        vʗ9.Field(1).Index(0).Set(val(Cʗ7).Index(0));
        return len(Ꮡs.Value.C);
    });
    @try("elem set", [GoFunc("Run.func22")] () => {
        val(Ꮡs).Elem().Field(0).Set(zero<slice<Any>>());
        return Ꮡs.Value.L == nil;
    });
    @try("made", [GoFunc("Run.func23")] () => {
        var m = made<slice<Any>, slice<Anyᴅ>>();
        m.Set(val(ᏑL.ValueSlot));
        return m.Len();
    });
    @try("made2", [GoFunc("Run.func24")] () => {
        var m = made2<slice<Any>>();
        m.Set(ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>))));
        return m.Len();
    });
    var Cʗ8 = C;
    @try("made2 c", [GoFunc("Run.func25")] () => {
        var m = made2<slice</*<-*/channel<nint>>>();
        m.Set(ValueOf(global::go.golib.DeclaredType.Of(Cʗ8, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))));
        return m.Len();
    });
    var mm = new map<@string, slice<Any>>{};
    var mmʗ1 = mm;
    @try("mapset", [GoFunc("Run.func26")] () => {
        ValueOf(global::go.golib.DeclaredType.Of(mmʗ1, typeof(map<@string, slice<Anyᴅ>>))).SetMapIndex(ValueOf("a"), val(ᏑL.ValueSlot));
        return global::go.golib.DeclaredType.Of(mmʗ1, typeof(map<@string, slice<Anyᴅ>>));
    });
    var mmʗ2 = mm;
    @try("mapset2", [GoFunc("Run.func27")] () => {
        val(mmʗ2).SetMapIndex(ValueOf("b"), ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>))));
        return len(mmʗ2);
    });
    var mc = new map<@string, slice</*<-*/channel<nint>>>{};
    var Cʗ9 = C;
    var mcʗ1 = mc;
    @try("mapset c", [GoFunc("Run.func28")] () => {
        ValueOf(global::go.golib.DeclaredType.Of(mcʗ1, typeof(map<@string, slice<global::go.golib.RecvChanᴅ<nint>>>))).SetMapIndex(ValueOf("a"), val(Cʗ9));
        return len(mcʗ1);
    });
    Funcꓸꓸꓸ<slice<Any>, Any, @string> f = [GoFunc("Run.func29")] @string (slice<Any> a, params ꓸꓸꓸAny bʗp) => {
        var b = bʗp.sslice();
        return fmt.Sprint(len(a), len(b));
    };
    var fʗ1 = f;
    @try("call", [GoFunc("Run.func30")] () => ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<slice<Any>, Any, @string>>(fʗ1, typeof(Funcꓸꓸꓸ<slice<Anyᴅ>, Anyᴅ, @string>))).Call(slice<reflect.Value>([val(ᏑL.ValueSlot), val<nint>(1)]))[0]);
    var fʗ2 = f;
    @try("callslice", [GoFunc("Run.func31")] () => ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<slice<Any>, Any, @string>>(fʗ2, typeof(Funcꓸꓸꓸ<slice<Anyᴅ>, Anyᴅ, @string>))).CallSlice(slice<reflect.Value>([val(ᏑL.ValueSlot), val(ᏑL.ValueSlot)]))[0]);
    var fʗ3 = f;
    @try("call g", [GoFunc("Run.func32")] () => val(fʗ3).CallSlice(slice<reflect.Value>([ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>))), ValueOf(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>)))]))[0]);
    Funcꓸꓸꓸ<slice</*<-*/channel<nint>>, /*<-*/channel<nint>, @string> g = [GoFunc("Run.func33")] @string (slice</*<-*/channel<nint>> a, params variadic</*<-*/channel<nint>> bʗp) => {
        var b = bʗp.sslice();
        return fmt.Sprint(len(a), len(b));
    };
    var Cʗ10 = C;
    var gʗ1 = g;
    @try("callslice c", [GoFunc("Run.func34")] () => ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<slice</*<-*/channel<nint>>, /*<-*/channel<nint>, @string>>(gʗ1, typeof(Funcꓸꓸꓸ<slice<global::go.golib.RecvChanᴅ<nint>>, global::go.golib.RecvChanᴅ<nint>, @string>))).CallSlice(slice<reflect.Value>([val(Cʗ10), val(Cʗ10)]))[0]);
    var Cʗ11 = C;
    var gʗ2 = g;
    @try("call c", [GoFunc("Run.func35")] () => val(gʗ2).Call(slice<reflect.Value>([ValueOf(global::go.golib.DeclaredType.Of(Cʗ11, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), ValueOf((Cʗ11[0]).AsRecvOnly())]))[0]);
    @try("convert", [GoFunc("Run.func36")] () => val(ᏑL.ValueSlot).Convert(TypeFor<D>()).Type());
    @try("convert2", [GoFunc("Run.func37")] () => ValueOf((D)ᏑL.ValueSlot).Convert(typ(ᏑL.ValueSlot)).Len());
    var Cʗ12 = C;
    @try("convert c", [GoFunc("Run.func38")] () => val(Cʗ12).Convert(TypeFor<DR>()).Type());
    var Cʗ13 = C;
    @try("assign D", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func39")] () => fmt.Sprint(typ(ᏑL.ValueSlot).AssignableTo(TypeFor<D>()), TypeFor<D>().AssignableTo(typ(ᏑL.ValueSlot)), typ(Cʗ13).AssignableTo(TypeFor<DR>()), TypeFor<DR>().AssignableTo(typ(Cʗ13)), typ(new Box<slice<Any>>()).AssignableTo(TypeFor<Box<slice<Any>>>())));
    @try("conv box", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func40")] () => fmt.Sprint(typ(new Box<slice<Any>>()).ConvertibleTo(TypeFor<Box<slice<Any>>>()), val(new Box<slice<Any>>(ᏑL.ValueSlot)).Convert(TypeFor<Box<slice<Any>>>()).Field(0).Len()));
    @try("makeslice", [GoFunc("Run.func41")] () => MakeSlice(typ(ᏑL.ValueSlot), 2, 2).Interface().AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>()[0] == nil);
    var mmʗ3 = mm;
    @try("makemap", [GoFunc("Run.func42")] () => len(MakeMap(typ(mmʗ3)).Interface().AsGoType(typeof(map<@string, slice<Anyᴅ>>))._<map<@string, slice<Any>>>()));
    var fʗ4 = f;
    @try("makefunc", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func43")] () => MakeFunc(typ(fʗ4), [GoFunc("Run.func43.1")] (slice<reflect.Value> a) => slice<reflect.Value>([ValueOf("made")])).Interface().AsGoType(typeof(Funcꓸꓸꓸ<slice<Anyᴅ>, Anyᴅ, @string>))._ᶠ<Funcꓸꓸꓸ<slice<Any>, Any, @string>>()(ᏑL.ValueSlot));
    @try("makefunc r", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func44")] () => {
        var h = [GoFunc("Run.func44.1")] slice<Any> () => default;
        return len(MakeFunc(TypeOf(global::go.golib.DeclaredType.Of<Func<slice<Any>>>(h, typeof(Func<slice<Anyᴅ>>))), [GoFunc("Run.func44.2")] (slice<reflect.Value> a) => slice<reflect.Value>([val(ᏑL.ValueSlot)])).Interface().AsGoType(typeof(Func<slice<Anyᴅ>>))._ᶠ<Func<slice<Any>>>()());
    });
    @try("send", [GoFunc("Run.func45")] () => {
        var c = new channel<slice<Any>>(1);
        ValueOf(global::go.golib.DeclaredType.Of(c, typeof(channel<slice<Anyᴅ>>))).Send(val(ᏑL.ValueSlot));
        return len(ᐸꟷ(c));
    });
    var Cʗ14 = C;
    @try("deep", [GoFunc("Run.func46")] () => {
        var evalᴛ1 = toAny(ᏑL.ValueSlot);
        var evalᴛ2 = DeepEqual(evalᴛ1, global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>)));
        var evalᴛ3 = toAny(ᏑL.ValueSlot);
        return fmt.Sprint(evalᴛ2, DeepEqual(global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>)), evalᴛ3), DeepEqual(toAny(Cʗ14), global::go.golib.DeclaredType.Of(Cʗ14, typeof(slice<global::go.golib.RecvChanᴅ<nint>>))), DeepEqual(new S(L: ᏑL.ValueSlot), new S(L: ᏑL.ValueSlot)), DeepEqual((any)slice<any>([toAny(ᏑL.ValueSlot)]), (any)slice<any>([global::go.golib.DeclaredType.Of(ᏑL.ValueSlot, typeof(slice<Anyᴅ>))])));
    });
    @try("equal", [GoFunc("Run.func47")] () => fmt.Sprint(val(array<Any>([(nint)1])).Equal(ValueOf(global::go.golib.DeclaredType.Of(array<Any>([(nint)1]), typeof(array<Anyᴅ>)))), AreEqual(toAny(array<Any>([(nint)1])), ((any)global::go.golib.DeclaredType.Of(array<Any>([(nint)1]), typeof(array<Anyᴅ>)))), AreEqual(toAny(ᏑL), ((any)(global::go.golib.DeclaredType.Of(ᏑL, typeof(ж<slice<Anyᴅ>>))))), val(ᏑL.ValueSlot).Comparable()));
    var Cʗ15 = C;
    var fʗ5 = f;
    var mmʗ4 = mm;
    @try("as", [GoFunc("Run.func48")] () => {
        var (_, a) = toAny(ᏑL.ValueSlot).AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
        var (_, b) = toAny(Cʗ15).AsGoType(typeof(slice<global::go.golib.RecvChanᴅ<nint>>))._<slice</*<-*/channel<nint>>>(ᐧ);
        var (_, c) = toAny(mmʗ4).AsGoType(typeof(map<@string, slice<Anyᴅ>>))._<map<@string, slice<Any>>>(ᐧ);
        var (_, dΔ1) = toAny(fʗ5).AsGoType(typeof(Funcꓸꓸꓸ<slice<Anyᴅ>, Anyᴅ, @string>))._ᶠ<Funcꓸꓸꓸ<slice<Any>, Any, @string>>(ᐧ);
        return fmt.Sprint(a, b, c, dΔ1);
    });
    @try("typeassert", [GoFunc("Run.func49")] () => {
        var (a, ok) = val(ᏑL.ValueSlot).Interface().AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
        return fmt.Sprint(len(a), ok);
    });
    @try("seterrs", [GoFunc("Run.func50")] () => {
        ref var x = ref heap<slice<any>>(slice<any>([(nint)1]), out var Ꮡx);
        var y = ValueOf(Ꮡx).Elem();
        y.Set(val(slice<any>([(nint)2])));
        return Ꮡx.ValueSlot;
    });
    var vʗ10 = v;
    @try("fields", [MethodImpl(MethodImplOptions.NoInlining), GoFunc("Run.func51")] () => {
        slice<@string> n = default;
        foreach (var i in range(TypeOf(Ꮡs.Value.ΔClone()).NumField())) {
            n = append(n, fmt.Sprint(AreEqual(TypeOf(Ꮡs.Value.ΔClone()).Field(i).Type, TypeOf(toAny(vʗ10.Field(i).Interface()))), AreEqual(TypeOf(Ꮡs.Value.ΔClone()).Field(i).Type, TypeOf(vʗ10.Field(i).Interface()))));
        }
        sort.Strings(n);
        return n;
    });
}

} // end values_package
