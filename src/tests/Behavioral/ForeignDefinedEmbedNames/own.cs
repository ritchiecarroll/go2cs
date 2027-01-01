namespace go;

using fmt = fmt_package;
using lib3 = ForeignDefinedEmbedNames.lib3_package;
using own = ForeignDefinedEmbedNames.own_package;
using ForeignDefinedEmbedNames;

partial class main_package {

partial struct m0O {
    internal nint id;
}
partial struct M13 {
    /*embed*/ internal m0O m0O;
}
partial struct M23 {
    /*embed*/ public ForeignDefinedEmbedNames.lib3_package.AD9 AD9;
    /*embed*/ public ж<ForeignDefinedEmbedNames.lib3_package.AD16> AD16;
    /*embed*/ public ж<M13> M13;
}
partial struct M33<T> {
    /*embed*/ public ж<M23> M23;
    internal T v;
}
partial struct plainO {
    /*embed*/ public ForeignDefinedEmbedNames.lib3_package.A9 A9;
    /*embed*/ public M13 M13;
}

partial struct M40 {
    /*embed*/ public ForeignDefinedEmbedNames.own_package.B19 B19;
}
partial struct M41 /*global::go.ForeignDefinedEmbedNames.own_package.B19*/;
partial struct M42 /*M40*/;

// Go method set entry for 'M42.Kind()', which M40 promotes from an embedded field; M42 is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Kind(this ref M42 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<M42, M40>(ref recvᴛ).B19.Kind();

// Go method set entry for 'M42.Tag()', which M40 promotes from an embedded field; M42 is defined over it.
[global::go.GoPromoted(Depth = 1)] public static @string Tag(this M42 recvᴛ) => global::System.Runtime.CompilerServices.Unsafe.As<M42, M40>(ref recvᴛ).B19.Tag();
partial struct M43 {
    /*embed*/ public M41 M41;
}

public static nint ID2(this M42 v) { return v.ID; }

partial struct S {
    /*embed*/ internal inO inO;
}
partial struct inO {
    public @string Name;
}

public static @string Name(this ref S s) { return "S.Name"; }

partial struct T {
    /*embed*/ public S S;
}
partial struct U /*S*/;
partial struct V {
    /*embed*/ public U U;
}

public static M23 NewM23() { return new M23(new lib3.AD9(), lib3.New16("a"), Ꮡ(new M13(new m0O(7)))); }

internal static partial void ownMethods() {
    var v = own.NewB19();
    @string @out = v.Kind();
    
    var vʗ1 = v;
    var f = [GoWrapper("(*B19).Kind-fm", "ForeignDefinedEmbedNames/own")] () => vʗ1.Kind();
    @out += f();
    var recvʗ1 = ~v;
    
    var vʗ2 = v;
    var g = [GoWrapper("B19.Tag-fm", "ForeignDefinedEmbedNames/own")] () => recvʗ1.Tag();
    fmt.Println(@out, g(), v.AD16.Kind, v.AD16.Tag);
    var b = own.NewBD18();
    var bʗ1 = b;
        f = [GoWrapper("(*BD18).Kind-fm", "ForeignDefinedEmbedNames/own")] () => bʗ1.Kind();
    fmt.Println(f(), b.Kind(), own.Method());
    ref var bb = ref heap<own.BD19>((own.BD19)(b.Value), out var Ꮡbb);
    bb.Kind += "?"u8;
    var pb = Ꮡbb;
    pb.Kind += "?"u8;
    fmt.Println(bb.Kind);
    var b20 = own.NewB20();
    var b20ʗ1 = b20;
        f = [GoWrapper("b20.Tag-fm", "ForeignDefinedEmbedNames/own")] () => b20ʗ1.Tag();
    fmt.Println(f(), b20.Tag());

    ref var m = ref heap<M23>(NewM23(), out var Ꮡm);
    var q = Ꮡm;
    _ = q.id;
    q.id = 9003;
    m.id++;
    fmt.Println(m.id, q.id, m.M13.id);
    ref var m3 = ref heap<M33<nint>>(new M33<nint>(Ꮡm, 1), out var Ꮡm3);
    var q3 = Ꮡm3;
    q3.id++;
    m3.id++;
    fmt.Println(m3.id, q3.id, m.id);
    ref var p = ref heap<plainO>(new plainO(M13: new M13(new m0O(3))), out var Ꮡp);
    var pp = Ꮡp;
    pp.id++;
    p.id++;
    fmt.Println(p.id, pp.id);

    ref var m4 = ref heap<M40>(new M40(v.Value), out var Ꮡm4);
    f = Ꮡm4.Kind;
    var p4 = Ꮡm4;
    var recvʗ2 = p4.of(M40.ᏑB19);
    
    var p4ʗ1 = p4;
    var h = [GoWrapper("(*B19).Kind-fm", "ForeignDefinedEmbedNames/own")] () => recvʗ2.Kind();
    fmt.Println(f(), h(), m4.B19.AD16.Kind);
    ref var m5 = ref heap<M41>((M41)(v.Value), out var Ꮡm5);
    m5.Kind += "1"u8;
    var p5 = Ꮡm5;
    p5.Value.Kind += "2"u8;
    m5.Tag += "3"u8;
    fmt.Println(m5.Kind, m5.Tag, v.AD16.Kind);
    ref var m6 = ref heap<M42>((M42)m4, out var Ꮡm6);
    f = Ꮡm6.Kind;
    fmt.Println(f(), m6.ID2());
    ref var m7 = ref heap<M43>(new M43(m5), out var Ꮡm7);
    m7.Kind += "4"u8;
    var p7 = Ꮡm7;
    p7.Value.Kind += "5"u8;
    fmt.Println(m7.Kind);

    ref var s = ref heap<S>(new S(new inO("in")), out var Ꮡs);
    f = Ꮡs.Name;
    var ps = Ꮡs;
    
    var psʗ1 = ps;
    var k = [GoWrapper("(*S).Name-fm")] () => psʗ1.Name();
    ref var t = ref heap<T>(new T(s), out var Ꮡt);
    var l = Ꮡt.Name;
    var pt = Ꮡt;
    var recvʗ3 = pt.of(T.ᏑS);
    
    var ptʗ1 = pt;
    var n = [GoWrapper("(*S).Name-fm")] () => recvʗ3.Name();
    var evalᴛ1 = f();
    var evalᴛ2 = k();
    var evalᴛ3 = l();
    var evalᴛ4 = n();
    var evalᴛ5 = s.Name();
    fmt.Println(evalᴛ1, evalᴛ2, evalᴛ3, evalᴛ4, t.inO.Name, evalᴛ5);
    ref var u = ref heap<U>((U)s, out var Ꮡu);
    u.Name += "u"u8;
    var pu = Ꮡu;
    pu.Value.Name += "p"u8;
    ref var w = ref heap<V>(new V(u), out var Ꮡw);
    w.Name += "w"u8;
    var pw = Ꮡw;
    pw.Value.Name += "x"u8;
    fmt.Println(u.Name, w.Name);
}

} // end main_package
