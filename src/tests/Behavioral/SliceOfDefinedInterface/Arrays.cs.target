namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸany = variadic<any>;

partial class main_package {

partial struct nest_C /*dyn*/ {
    public slice<Any> D;
}

partial struct nest {
    public array<slice<Any>> A = new(2);
    public map</*[2]*/ array<@string>, slice</*<-*/channel<nint>>> B;
    public slice<nest_C> C;
    public /*[3]*/ ж<array<Any>> E;
    public slice<Funcꓸꓸꓸ<Any, (/*<-*/channel<nint>, error)>> F;
}

internal static any lift<T>(slice<T> v) { return v; }

internal static partial void types(params ꓸꓸꓸany vsʗp) {
    var vs = vsʗp.sslice();

    foreach (var (_, v) in range(vs)) {
        var t = reflect.TypeOf(v);
        fmt.Printf("%T | %v | %v\n"u8, v, t, t.Kind());
    }
}

internal partial struct arrays_type /*dyn*/ {
    public array<Any> X = new(2);
}

internal static partial void arrays() {
    var c = new channel<nint>(0);
    ref var s = ref heap<slice<array</*<-*/channel<nint>>>>(out var Ꮡs, 2L);
    map<array<@string>, array<Any>> m = default;
    ж<array<Any>> p = ж<array<Any>>.NilBoxOfDims(2L);
    ж<ж<slice<Any>>> pp = default;
    slice<ж<array<Any>>> ps = default;
    types(global::go.golib.DeclaredType.Of(s.OrTypedNil(2L), typeof(slice<array<global::go.golib.RecvChanᴅ<nint>>>)), global::go.golib.DeclaredType.Of(m.OrTypedNilKeyDims([2L], 3L), typeof(map<array<@string>, array<Anyᴅ>>)), global::go.golib.DeclaredType.Of(p.OrTypedNil(2L), typeof(ж<array<Anyᴅ>>)), global::go.golib.DeclaredType.Of(pp.OrTypedNil(), typeof(ж<ж<slice<Anyᴅ>>>)), global::go.golib.DeclaredType.Of(ps.OrTypedNil(3L), typeof(slice<ж<array<Anyᴅ>>>)), global::go.golib.DeclaredType.Of(new slice<Any>[]{}.array(2), typeof(array<slice<Anyᴅ>>)), global::go.golib.DeclaredType.Of(new array<Any>[]{}.array(2, () => new(3)), typeof(array<array<Anyᴅ>>)), global::go.golib.DeclaredType.Of(GoReflect.WithElemDims(new array</*<-*/channel<nint>>[]{array</*<-*/channel<nint>>(2, [c.AsRecvOnly()])}.slice(), 2), typeof(slice<array<global::go.golib.RecvChanᴅ<nint>>>)), global::go.golib.DeclaredType.Of(GoReflect.WithMapKeyDims(new map<array</*<-*/channel<nint>>, slice<Any>>{}, 1), typeof(map<array<global::go.golib.RecvChanᴅ<nint>>, slice<Anyᴅ>>)), global::go.golib.DeclaredType.Of(Ꮡ(new Any[]{}.array(2)), typeof(ж<array<Anyᴅ>>)), slice<nest_C>([]), new arrays_type());
    types(global::go.golib.DeclaredType.Of<Actionꓸꓸꓸ</*<-*/channel<nint>>>([GoFunc("arrays.func1")] (params variadic</*<-*/channel<nint>> _ʗp) => {
    }, typeof(Actionꓸꓸꓸ<global::go.golib.RecvChanᴅ<nint>>)), global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<array<Any>, slice<Any>, (slice<Any>, error)>>([GoFunc("arrays.func2")] (slice<Any> x, error err) ([GoArrayDims(2)] array<Any> aΔ1, params variadic<slice<Any>> bΔ1ʗp) => {
        slice<Any> xΔ1 = default;
        error err = default;
        var bΔ1 = bΔ1ʗp.sslice();
        aΔ1 = aΔ1.Clone();
        return (xΔ1, err);
    }, typeof(Funcꓸꓸꓸ<array<Anyᴅ>, slice<Anyᴅ>, (slice<Anyᴅ>, error)>)), global::go.golib.DeclaredType.Of(new channel<slice<Any>>(0), typeof(channel<slice<Anyᴅ>>)), global::go.golib.DeclaredType.Of(new /*<-*/channel<slice<Any>>(0, GoChanDir.Recv), typeof(/*<-*/channel<slice<Anyᴅ>>)), global::go.golib.DeclaredType.Of(new channel/*<-*/<array</*<-*/channel<nint>>>(0, ChanCargo.Of(new GoChanDir[] { GoChanDir.Send }, new nint[] { 2 })), typeof(channel/*<-*/<array<global::go.golib.RecvChanᴅ<nint>>>)), global::go.golib.DeclaredType.Of(ж</*<-*/channel<nint>>.NilBoxOfChan(ChanCargo.Of(GoChanDir.Recv)), typeof(ж<global::go.golib.RecvChanᴅ<nint>>)), slice<error>([default]), global::go.golib.DeclaredType.Of(new map<error, Any>{}, typeof(map<error, Anyᴅ>)));
    var t = reflect.TypeOf(new nest());
    foreach (var i in range(t.NumField())) {
        fmt.Println(t.Field(i).Type);
    }
    fmt.Println(reflect.TypeOf(global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>))).Len(), reflect.TypeOf(global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>))).Elem(), reflect.TypeOf(global::go.golib.DeclaredType.Of(p.OrTypedNil(2L), typeof(ж<array<Anyᴅ>>))).Elem().Len(), reflect.TypeOf(global::go.golib.DeclaredType.Of(s.OrTypedNil(2L), typeof(slice<array<global::go.golib.RecvChanᴅ<nint>>>))).Elem().Len(), reflect.TypeOf(global::go.golib.DeclaredType.Of(m.OrTypedNilKeyDims([2L], 3L), typeof(map<array<@string>, array<Anyᴅ>>))).Key().Len(), reflect.TypeOf(global::go.golib.DeclaredType.Of(m.OrTypedNilKeyDims([2L], 3L), typeof(map<array<@string>, array<Anyᴅ>>))).Elem().Len());
    any x = global::go.golib.DeclaredType.Of(array<Any>([(nint)1, (nint)2]), typeof(array<Anyᴅ>));
    var (_, a) = x.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(ᐧ, 2);
    var (_, b) = x.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(ᐧ, 3);
    var (_, d) = x.AsGoType(typeof(array<any>))._<array<any>>(ᐧ, 2);
    fmt.Println(a, b, d);
    switch (x.type()) {
    case {} Δy when Δy.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(out var y, 3): {
        y = y.Clone();
        fmt.Println("3", global::go.golib.DeclaredType.Of(y.Clone(), typeof(array<Anyᴅ>)));
        break;
    }
    case array<any> y when y.Length == 2: {
        y = y.Clone();
        fmt.Println("any", y.Clone());
        break;
    }
    case {} Δy when Δy.AsGoType(typeof(array<Anyᴅ>))._<array<Any>>(out var y, 2): {
        y = y.Clone();
        y[0] = (nint)5;
        fmt.Println("2", global::go.golib.DeclaredType.Of(y.Clone(), typeof(array<Anyᴅ>)), x);
        break;
    }}
    x = global::go.golib.DeclaredType.Of(new channel<slice<Any>>(1), typeof(channel<slice<Anyᴅ>>));
    (_, a) = x.AsGoType(typeof(channel<slice<any>>))._ᶜʰ<channel<slice<any>>>(ᐧ, GoChanDir.Both);
    (_, b) = x.AsGoType(typeof(channel<slice<Anyᴅ>>))._ᶜʰ<channel<slice<Any>>>(ᐧ, GoChanDir.Both);
    (_, d) = x.AsGoType(typeof(/*<-*/channel<slice<Anyᴅ>>))._ᶜʰ</*<-*/channel<slice<Any>>>(ᐧ, GoChanDir.Recv);
    fmt.Println(a, b, d);
    switch (x.type()) {
    case channel<slice<any>> ᴛ0 when ᴛ0.HasDirection(GoChanDir.Both): {
        fmt.Println("any");
        break;
    }
    case {} Δᴛ0 when Δᴛ0.AsGoType(typeof(/*<-*/channel<slice<Anyᴅ>>))._</*<-*/channel<slice<Any>>>(out var ᴛ0) && ᴛ0.HasDirection(GoChanDir.Recv): {
        fmt.Println("recv");
        break;
    }
    case {} Δᴛ0 when Δᴛ0.AsGoType(typeof(channel<slice<Anyᴅ>>))._<channel<slice<Any>>>(out var ᴛ0) && ᴛ0.HasDirection(GoChanDir.Both): {
        fmt.Println("Any");
        break;
    }}

    var f = [GoFunc("arrays.func3")] (slice<Any> q) => len(q);
    x = global::go.golib.DeclaredType.Of<Func<slice<Any>, nint>>(f, typeof(Func<slice<Anyᴅ>, nint>));
    (_, a) = x._ᶠ<Func<slice<any>, nint>>(ᐧ);
    (var g, b) = x.AsGoType(typeof(Func<slice<Anyᴅ>, nint>))._ᶠ<Func<slice<Any>, nint>>(ᐧ);
    fmt.Println(a, b, g([(nint)1]));
    x = lift(slice<Any>([(nint)1]));
    fmt.Println(len(x.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>()));
    x = global::go.golib.DeclaredType.Of(Ꮡs.OrTypedNil(2L), typeof(ж<slice<array<global::go.golib.RecvChanᴅ<nint>>>>));
    x.AsGoType(typeof(ж<slice<array<global::go.golib.RecvChanᴅ<nint>>>>))._<ж<slice<array</*<-*/channel<nint>>>>>(2).ValueSlot = append(s, array</*<-*/channel<nint>>(2, [c.AsRecvOnly()]));
    fmt.Println(len(s), reflect.ValueOf(x).Elem().Index(0).Index(0).Type());
    var z = reflect.Zero(reflect.TypeOf(global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>))));
    fmt.Println(z.Type(), z.Len(), AreEqual(z.Interface(), ((any)global::go.golib.DeclaredType.Of(new Any[]{}.array(2), typeof(array<Anyᴅ>)))), reflect.New(reflect.TypeOf(global::go.golib.DeclaredType.Of(new /*<-*/channel<nint>[]{}.array(2), typeof(array<global::go.golib.RecvChanᴅ<nint>>)))).Elem().Index(1).Type());
}

} // end main_package
