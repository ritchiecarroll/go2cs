namespace go;

using fmt = fmt_package;
using reflect = reflect_package;
using ꓸꓸꓸAny = variadic<Any>;

partial class main_package {

internal partial struct more_pt /*dyn*/ {
    public Any X, Y;
}

internal static partial void more() { GoFrame ᒐ = default; try {
    ref var a = ref heap<slice<Any>>(append(slice<Any>([]), (Any)((nint)5), (Any)2.5D, (Any)((rune)'x'), (Any)((@string)"s")), out var Ꮡa);
    var (_, isInt) = a[0]._<nint>(ᐧ);
    fmt.Printf("%v %T %T %T %T\n"u8, isInt, a[0], a[1], a[2], a[3]);
    fmt.Println(reflect.DeepEqual(gen(slice<Any>([(nint)1])), global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>))), AreEqual(gen(array<Any>([(nint)1])), ((any)global::go.golib.DeclaredType.Of(array<Any>([(nint)1]), typeof(array<Anyᴅ>)))));
    var p = Ꮡa;
    var v = reflect.ValueOf(global::go.golib.DeclaredType.Of(p.OrTypedNil(), typeof(ж<slice<Anyᴅ>>))).Elem();
    var evalᴛ1 = v.Type();
    var evalᴛ2 = v.Interface();
    var evalᴛ3 = evalᴛ2.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>();
    var evalᴛ4 = v.Interface();
    var evalᴛ5 = @is<slice<Any>>(evalᴛ4);
    fmt.Println(evalᴛ1, evalᴛ3[0], evalᴛ5);
    fmt.Println(@is<slice<Any>>(reflect.ValueOf(new Holder(A: a)).Field(0).Interface()), @is<map<@string, Any>>(reflect.ValueOf(Ꮡ(new Holder(M: new map<@string, Any>{}))).Elem().Field(1).Interface()));
    var mm = new map<@string, slice<Any>>{["q"] = [(nint)1]};
    var it = reflect.ValueOf(global::go.golib.DeclaredType.Of(mm, typeof(map<@string, slice<Anyᴅ>>))).MapRange();
    while (it.Next()) {
        fmt.Println(it.Value().Type(), @is<slice<Any>>(it.Value().Interface()), kind(it.Value().Interface()));
    }
    fmt.Println(@is<slice<Any>>(reflect.ValueOf(global::go.golib.DeclaredType.Of(mm, typeof(map<@string, slice<Anyᴅ>>))).MapIndex(reflect.ValueOf("q")).Interface()), kind(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice<slice<Any>>([[(nint)1]]), typeof(slice<slice<Anyᴅ>>))).Index(0).Interface()));
    fmt.Println(kind(reflect.ValueOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).Slice(0, 1).Interface()), kind(reflect.New(reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)))).Interface()), kind(reflect.Zero(reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)))).Interface()));
    ref var h = ref heap(new Holder(), out var Ꮡh);
    reflect.ValueOf(Ꮡh).Elem().Field(0).Set(reflect.MakeSlice(reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))), 2, 2));
    @try("set", [GoFunc("more.func1")] () => {
        reflect.ValueOf(Ꮡh).Elem().Field(0).Set(reflect.ValueOf(global::go.golib.DeclaredType.Of(slice<Else>([(nint)1]), typeof(slice<Elseᴅ>))));
    });
    fmt.Println(len(h.A), h);
    fmt.Println(new more_pt((nint)1, (nint)2));
    var ch = new channel<slice<Any>>(1);
    ch.ᐸꟷ(a);
    var (x, _) = reflect.ValueOf(global::go.golib.DeclaredType.Of(ch, typeof(channel<slice<Anyᴅ>>))).Recv();
    fmt.Println(x.Type(), kind(x.Interface()), reflect.TypeOf(global::go.golib.DeclaredType.Of(ch, typeof(channel<slice<Anyᴅ>>))));
    var f = [GoFunc("more.func2")] (slice<Any> q) => q;
    var @out = reflect.ValueOf(global::go.golib.DeclaredType.Of<Func<slice<Any>, slice<Any>>>(f, typeof(Func<slice<Anyᴅ>, slice<Anyᴅ>>))).Call(slice<reflect.Value>([reflect.ValueOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)))]));
    fmt.Println(@out[0].Type(), kind(@out[0].Interface()), reflect.TypeOf(global::go.golib.DeclaredType.Of<Func<slice<Any>, slice<Any>>>(f, typeof(Func<slice<Anyᴅ>, slice<Anyᴅ>>))));
    fmt.Println(reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).AssignableTo(reflect.TypeOf(global::go.golib.DeclaredType.Of(slice<Else>([]), typeof(slice<Elseᴅ>)))), reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).ConvertibleTo(reflect.TypeOf(new Named(new Any[]{}.slice()))), reflect.TypeOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))).AssignableTo(reflect.TypeOf(new Named(new Any[]{}.slice()))));
    ref var count = ref heap<reflect.Value>(reflect.ValueOf(global::go.golib.DeclaredType.Of<Funcꓸꓸꓸ<Any, nint>>([GoFunc("more.func3")] nint (params ꓸꓸꓸAny qʗp) => {
        var q = qʗp.sslice();
        return len(q);
    }, typeof(Funcꓸꓸꓸ<Anyᴅ, nint>))), out var Ꮡcount);
    var evalᴛ6 = reflect.ValueOf((nint)1);
    var evalᴛ7 = reflect.ValueOf("x");
    var evalᴛ8 = count.Call(slice<reflect.Value>([evalᴛ6, evalᴛ7]));
    var evalᴛ9 = reflect.ValueOf(global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)));
    var evalᴛ10 = count.CallSlice(slice<reflect.Value>([evalᴛ9]));
    var evalᴛ11 = count.Type();
    fmt.Println(evalᴛ8[0], evalᴛ10[0], evalᴛ11);
    var countʗ1 = count;
    @try("slice", [GoFunc("more.func4")] () => {
        countʗ1.CallSlice(slice<reflect.Value>([reflect.ValueOf(global::go.golib.DeclaredType.Of(slice<Else>([(nint)1]), typeof(slice<Elseᴅ>)))]));
    });
    @try("equal", [GoFunc("more.func5")] () => {
        fmt.Println(AreEqual(((any)global::go.golib.DeclaredType.Of(Ꮡa.ValueSlot, typeof(slice<Anyᴅ>))), ((any)global::go.golib.DeclaredType.Of(Ꮡa.ValueSlot, typeof(slice<Anyᴅ>)))));
    });
    var fʗ1 = f;
    @try("equal func", [GoFunc("more.func6")] () => {
        fmt.Println(AreEqual(((any)global::go.golib.DeclaredType.Of<Func<slice<Any>, slice<Any>>>(fʗ1, typeof(Func<slice<Anyᴅ>, slice<Anyᴅ>>))), ((any)global::go.golib.DeclaredType.Of<Func<slice<Any>, slice<Any>>>(fʗ1, typeof(Func<slice<Anyᴅ>, slice<Anyᴅ>>)))));
    });
    var nested = slice<any>([global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), slice<any>([(nint)1]), global::go.golib.DeclaredType.Of(new map<@string, Any>{["a"] = global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>))}, typeof(map<@string, Anyᴅ>))]);
    foreach (var (_, n) in range(nested)) {
        fmt.Printf("%T "u8, n);
    }
    fmt.Println();
    var evalᴛ12 = fmt.Errorf("e"u8);
    foreach (var (_, n) in range(slice<any>([global::go.golib.DeclaredType.Of(a, typeof(slice<Anyᴅ>)), slice<any>([(nint)1]), (nint)5, evalᴛ12]))) {
        switch (n.type()) {
        case slice<any> xΔ1: {
            fmt.Print("plain ", len(xΔ1), " ");
            break;
        }
        case {} ΔxΔ1 when ΔxΔ1._<error>(out var xΔ1): {
            fmt.Print("error ", xΔ1, " ");
            break;
        }
        case any _: {
            any xΔ1 = n;
            var (_, ok) = xΔ1.AsGoType(typeof(slice<Anyᴅ>))._<slice<Any>>(ᐧ);
            fmt.Printf("%T %v "u8, xΔ1, ok);
            break;
        }}
        var switchᴛ1 = gen(n);
        switch (switchᴛ1.type()) {
        case any _: {
            ref var xΔ2 = ref heap(((any)switchᴛ1), out var ᏑxΔ2);
            var pΔ1 = ᏑxΔ2;
            fmt.Printf("%T "u8, pΔ1.ValueSlot);
            pΔ1.ValueSlot = (nint)1;
            break;
        }}
        switch (n.type()) {
        case nint _:
        case slice<any> _: {
            var xΔ3 = n;
            fmt.Print("multi ", xΔ3, " ");
            break;
        }
        default: {
            var xΔ3 = n;
            fmt.Printf("%T "u8, xΔ3);
            break;
        }}
    }
    fmt.Println();
    defer([GoFunc("more.func7")] () => {
        fmt.Printf("%T\n"u8, recover());
    }, ref ᒐ);
    throw panic(global::go.golib.DeclaredType.Of(slice<Any>([(nint)1]), typeof(slice<Anyᴅ>)));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

} // end main_package
