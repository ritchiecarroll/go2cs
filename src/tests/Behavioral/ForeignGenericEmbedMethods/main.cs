namespace go;

using fmt = fmt_package;
using lib = ForeignGenericEmbedMethods.lib_package;
using mid = ForeignGenericEmbedMethods.mid_package;
using ForeignGenericEmbedMethods;
using ꓸꓸꓸstring = variadic<@string>;

partial class main_package {

partial struct own {
    /*embed*/ public ForeignGenericEmbedMethods.lib_package.Gen<@string> Gen;
}
partial struct mine {
    /*embed*/ public ForeignGenericEmbedMethods.lib_package.Outer Outer;
}
partial struct third {
    /*embed*/ public ForeignGenericEmbedMethods.mid_package.Mid Mid;
}
partial interface getter {
    @string Get();
}
partial interface tagger :
    getter
{
    @string Tag();
}

internal static void outer() { GoFrame ᒐ = default; try {
    ref var o = ref heap<lib.Outer>(new lib.Outer(Gen: new lib.Gen<@string>(Name: "a", Val: "v")), out var Ꮡo);
    fmt.Println(o.Get(), o.Value(), Ꮡo.of(lib.Outer.ᏑGen).Tag(), o.Join((@string)"x", (@string)"y"));
    var (ᴛ1, ᴛ2) = o.With((@string)"w", 1);
    fmt.Println(ᴛ1, ᴛ2);
    var oʗ2 = o;
    var recvʗ1 = o;
    var oʗ4 = o;
    var recvʗ2 = o;
    var oʗ6 = o;
    var recvʗ3 = o;
    var oʗ8 = o;
    var recvʗ4 = o;
    
    var oʗ1 = o;
    var get = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] () => recvʗ1.Get();
    
    var oʗ3 = o;
    var val = [GoWrapper("Gen[...].Value-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] () => recvʗ2.Value();
    var tag = Ꮡo.Tag;
    var put = Ꮡo.Put;
    
    var oʗ5 = o;
    var with = [GoWrapper("Gen[...].With-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] (@string p1, nint p2) => recvʗ3.With(p1, p2);
    
    var oʗ7 = o;
    Funcꓸꓸꓸ<@string, nint> join = [GoWrapper("Gen[...].Join-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] (params ꓸꓸꓸstring p1) => recvʗ4.Join(p1);
    put("p").Put((@string)"q");
    var p = Ꮡo;
    fmt.Println(get(), val(), tag(), p.Get(), p.Value(), p.Self().Val, join("z"));
    var (ᴛ3, ᴛ4) = with("w", 2);
    fmt.Println(ᴛ3, ᴛ4);
    var recvʗ5 = p.Value.Gen;
    var pg = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] () => recvʗ5.Get();
    
    var pʗ1 = p;
    var pt = () => pʗ1.Tag();
    p.Name = "b";
    fmt.Println(pg(), pt());
    Ꮡo.of(lib.Outer.ᏑGen).Each([GoFunc("outer.func1")] (@string s) => {
        fmt.Println("each", s);
    });
    fmt.Println(((Func<lib.Outer, @string>)(global::go.ForeignGenericEmbedMethods.libᴛOuterᴛpkg.Get))(o), ((Func<ж<lib.Outer>, @string>)(global::go.ForeignGenericEmbedMethods.libᴛOuterᴛpkg.Tag))(p), ((Func<ж<lib.Outer>, @string>)([GoWrapper("(*Outer).Value", "ForeignGenericEmbedMethods/lib")] (p0) => builtin.wrapperRecv(p0).Value()))(p));
    defer(() => Ꮡo.of(lib.Outer.ᏑGen).Tag(), ref ᒐ);
    defer(ᴛ1 => fmt.Println(ᴛ1), Ꮡo.Value.Get(), ref ᒐ);
    getter g = new lib_Outerᴠgetter(o);
    tagger t = new lib_Outerжtagger(Ꮡo);
    fmt.Println(g.Get(), t.Tag(), t.Get());
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static partial void ptr() {
    ref var o = ref heap<lib.Ptr>(new lib.Ptr(Gen: Ꮡ(new lib.Gen<nint>(Name: "i", Val: 7))), out var Ꮡo);
    var oʗ1 = o;
    var recvʗ1 = o.Gen.Value;
    var recvʗ2 = o.Gen;
    var f = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<nint>))] () => recvʗ1.Get();
    var h = recvʗ2.Put;
    h(8);
    fmt.Println(f(), o.Value(), o.Gen.Tag(), (Ꮡo).Get(), ((Func<lib.Ptr, @string>)([GoWrapper("Ptr.Tag", "ForeignGenericEmbedMethods/lib")] (p0) => p0.Tag()))(o));
    tagger t = new lib_Ptrᴠtagger(o);
    fmt.Println(t.Tag());
}

internal static partial void both() {
    ref var b = ref heap<lib.Both>(new lib.Both(Gen: new lib.Gen<lib.S>(Name: "s"), Two: new lib.Two<@string, slice<nint>>(M: new map<@string, slice<nint>>{})), out var Ꮡb);
    Ꮡb.of(lib.Both.ᏑTwo).Add((@string)"k", slice<nint>([1]));
    var add = Ꮡb.Add;
    
    var bʗ1 = b;
    var at = [GoWrapper("Two[...].At-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Two<@string, slice<nint>>))] (@string p1) => bʗ1.At(p1);
    
    var bʗ2 = b;
    var n = [GoWrapper("Two[...].Len-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Two<@string, slice<nint>>))] () => bʗ2.Len();
    add("l", default);
    Ꮡb.of(lib.Both.ᏑGen).Put(new lib.S(A: 3));
    fmt.Println(b.Len(), n(), at("k"), b.At((@string)"k"), b.Get(), b.Value());
}

internal static partial void deep() {
    ref var d = ref heap<lib.Deep>(new lib.Deep(Outer: new lib.Outer(Gen: new lib.Gen<@string>(Name: "d"))), out var Ꮡd);
    ref var m = ref heap<mine>(out var Ꮡm);
    m = new mine(Outer: d.Outer);
    ref var t = ref heap<third>(out var Ꮡt);
    t = new third(Mid: new mid.Mid(Outer: d.Outer));
    var a = Ꮡd.Tag;
    var b = Ꮡm.Tag;
    var c = Ꮡt.Tag;
    var dʗ2 = d;
    var recvʗ1 = d;
    
    var dʗ1 = d;
    var e = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] () => recvʗ1.Get();
    
    var mʗ1 = m;
    var f = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] () => mʗ1.Outer.Gen.Get();
    
    var tʗ1 = t;
    var g = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<@string>))] () => tʗ1.Mid.Outer.Gen.Get();
    (d.Name, m.Name, t.Name) = ("D", "M", "T");
    fmt.Println(a(), b(), c(), e(), f(), g());
    fmt.Println(d.Get(), m.Outer.Gen.Get(), t.Mid.Outer.Gen.Get(), (Ꮡd).Value(), Ꮡm.of(mine.ᏑGen).Tag(), Ꮡt.of(third.ᏑGen).Tag());
    tagger x = new thirdжtagger(Ꮡt);
    fmt.Println(x.Get(), x.Tag());
}

internal static partial void open() {
    var o = new lib.Open<nint>(Gen: new lib.Gen<nint>(Name: "o", Val: 1));
    ref var mo = ref heap<mid.MidOpen>(new mid.MidOpen(Open: o), out var Ꮡmo);
    
    var oʗ1 = o;
    var f = [GoWrapper("Gen[...].Value-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<nint>))] () => oʗ1.Value();
    var g = Ꮡmo.Tag;
    fmt.Println(o.Get(), f(), g(), mo.Open.Gen.Get(), mo.Open.Gen.Value(), Ꮡmo.of(mid.MidOpen.ᏑOpen).of(lib.Open<nint>.ᏑGen).Put(4).Val);
    ref var w = ref heap<own>(new own(Gen: new lib.Gen<@string>(Name: "w")), out var Ꮡw);
    ref var v = ref heap<lib.Over>(new lib.Over(), out var Ꮡv);
    v.Name = "v";
    var h = Ꮡw.Tag;
    var i = Ꮡv.Tag;
    fmt.Println(h(), w.Gen.Get(), i(), v.Get(), v.Value());
    var al = new lib.Alias(Named: new libꓸNamed(Name: "al", Val: 1.5D));
    
    var alʗ1 = al;
    var j = [GoWrapper("Gen[...].Get-fm", "ForeignGenericEmbedMethods/lib", Receiver = typeof(lib.Gen<float64>))] () => alʗ1.Get();
    fmt.Println(j(), al.Value(), al.Named.Tag());
    var arr = slice<lib.Outer>([new(), new()]);
    Ꮡ(arr, 1).of(lib.Outer.ᏑGen).Put((@string)"e");
    var k = Ꮡ(arr, 1).Tag;
    arr[1].Name = "arr";
    fmt.Println(k(), arr[1].Get(), arr[1].Value());
}

internal static void main() {
    outer();
    ptr();
    both();
    deep();
    open();
}

} // end main_package
