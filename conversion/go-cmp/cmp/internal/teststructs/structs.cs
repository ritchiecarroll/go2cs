// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

partial class teststructs_package {

partial interface InterfaceA {
    void InterfaceA();
}

partial struct StructA {
    public @string X;
}

partial struct StructB {
    public @string X;
}

partial struct StructC {
    public @string X;
}

partial struct StructD {
    public @string X;
}

partial struct StructE {
    public @string X;
}

partial struct StructF {
    public @string X;
}

partial struct StructA1 {
    /*embed*/ public StructA StructA;
    public @string X;
}

partial struct StructB1 {
    /*embed*/ public StructB StructB;
    public @string X;
}

partial struct StructC1 {
    /*embed*/ public StructC StructC;
    public @string X;
}

partial struct StructD1 {
    /*embed*/ public StructD StructD;
    public @string X;
}

partial struct StructE1 {
    /*embed*/ public StructE StructE;
    public @string X;
}

partial struct StructF1 {
    /*embed*/ public StructF StructF;
    public @string X;
}

partial struct StructA2 {
    /*embed*/ public ж<StructA> StructA;
    public @string X;
}

partial struct StructB2 {
    /*embed*/ public ж<StructB> StructB;
    public @string X;
}

partial struct StructC2 {
    /*embed*/ public ж<StructC> StructC;
    public @string X;
}

partial struct StructD2 {
    /*embed*/ public ж<StructD> StructD;
    public @string X;
}

partial struct StructE2 {
    /*embed*/ public ж<StructE> StructE;
    public @string X;
}

partial struct StructF2 {
    /*embed*/ public ж<StructF> StructF;
    public @string X;
}

partial struct StructNo {
    public @string X;
}

public delegate nint AssignA();

partial struct AssignB {
    public nint A;
}

partial struct AssignC /*chan bool*/;

partial struct AssignD /*<-chan bool*/;

internal static bool Equal⁔(/*this*/ StructA x, StructA y) { return true; }
internal static bool Equal⁔(/*this*/ ref StructB x, ж<StructB> y) { return true; }
internal static bool Equal⁔(/*this*/ StructC x, InterfaceA y) { return true; }
internal static void InterfaceA⁔(/*this*/ StructC x) { }
internal static bool Equal⁔(/*this*/ ref StructD x, InterfaceA y) { return true; }
internal static void InterfaceA⁔(/*this*/ ref StructD x) { }
internal static bool Equal⁔(/*this*/ ref StructE x, InterfaceA y) { return true; }
internal static void InterfaceA⁔(/*this*/ StructE x) { }
internal static bool Equal⁔(/*this*/ StructF x, InterfaceA y) { return true; }
internal static void InterfaceA⁔(/*this*/ ref StructF x) { }
internal static bool Equal⁔(/*this*/ StructNo x, InterfaceA y) { return true; }

internal static bool Equal⁔(/*this*/ AssignA x, Func<nint> y) { return true; }
public partial struct Equal_y /*dyn*/ {
    public nint A;
}

internal static bool Equal⁔(/*this*/ AssignB x, Equal_y y) { return true; }
internal static bool Equal⁔(/*this*/ AssignC x, channel<bool> y) { return true; }
internal static bool Equal⁔(/*this*/ AssignD x, /*<-*/channel<bool> y) { return true; }

[GoLazy] partial class lazyᴛ_ᴛ1ʗ { internal static Action<StructA, StructB, StructC, StructD, StructE, StructF, ж<StructA>, ж<StructB>, ж<StructC>, ж<StructD>, ж<StructE>, ж<StructF>, StructA1, StructB1, StructC1, StructD1, StructE1, StructF1, StructA2, StructB2, StructC2, StructD2, StructE2, StructF1> _ᴛ1ʗ = [GoFunc("init.func1")] (StructA a, StructB bʗp, StructC c, StructD dʗp, StructE e, StructF fʗp, ж<StructA> ap, ж<StructB> bp, ж<StructC> cp, ж<StructD> dp, ж<StructE> ep, ж<StructF> fp, StructA1 a1, StructB1 b1ʗp, StructC1 c1, StructD1 d1ʗp, StructE1 e1, StructF1 f1ʗp, StructA2 a2, StructB2 b2, StructC2 c2, StructD2 d2ʗp, StructE2 e2, StructF1 f2ʗp) => {
    ref var b = ref heap(bʗp, out var Ꮡb);
    ref var d = ref heap(dʗp, out var Ꮡd);
    ref var f = ref heap(fʗp, out var Ꮡf);
    ref var b1 = ref heap(b1ʗp, out var Ꮡb1);
    ref var d1 = ref heap(d1ʗp, out var Ꮡd1);
    ref var f1 = ref heap(f1ʗp, out var Ꮡf1);
    ref var d2 = ref heap(d2ʗp, out var Ꮡd2);
    ref var f2 = ref heap(f2ʗp, out var Ꮡf2);
    a.Equal(a);
    b.Equal(Ꮡb);
    c.Equal(c);
    d.Equal(new StructDжInterfaceA(Ꮡd));
    e.Equal(e);
    f.Equal(new StructFжInterfaceA(Ꮡf));

    ap.Equal(ap.Value);
    bp.Equal(bp);
    cp.Equal(cp.Value);
    dp.Equal(new StructDжInterfaceA(dp));
    ep.Equal(ep.Value);
    fp.Equal(new StructFжInterfaceA(fp));

    a1.Equal(a1.StructA);
    Ꮡb1.of(StructB1.ᏑStructB).Equal(Ꮡb1.ᏑStructB);
    c1.Equal(c1);
    Ꮡd1.of(StructD1.ᏑStructD).Equal(new StructD1жInterfaceA(Ꮡd1));
    e1.StructE.Equal(e1);
    f1.Equal(new StructF1жInterfaceA(Ꮡf1));

    a2.Equal(a2.StructA.Value);
    b2.Equal(b2.StructB);
    c2.Equal(c2);
    d2.Equal(new StructD2жInterfaceA(Ꮡd2));
    e2.Equal(e2);
    f2.Equal(new StructF1жInterfaceA(Ꮡf2));
}; }

public partial struct privateStruct {
    public nint Public;
    internal nint @private;
}

partial struct PublicStruct {
    public nint Public;
    internal nint @private;
}

partial struct ParentStructA {
    /*embed*/ internal privateStruct privateStruct;
}

partial struct ParentStructB {
    /*embed*/ public PublicStruct PublicStruct;
}

partial struct ParentStructC {
    /*embed*/ internal privateStruct privateStruct;
    public nint Public;
    internal nint @private;
}

partial struct ParentStructD {
    /*embed*/ public PublicStruct PublicStruct;
    public nint Public;
    internal nint @private;
}

partial struct ParentStructE {
    /*embed*/ internal privateStruct privateStruct;
    /*embed*/ public PublicStruct PublicStruct;
}

partial struct ParentStructF {
    /*embed*/ internal privateStruct privateStruct;
    /*embed*/ public PublicStruct PublicStruct;
    public nint Public;
    internal nint @private;
}

partial struct ParentStructG {
    /*embed*/ internal ж<privateStruct> privateStruct;
}

partial struct ParentStructH {
    /*embed*/ public ж<PublicStruct> PublicStruct;
}

partial struct ParentStructI {
    /*embed*/ internal ж<privateStruct> privateStruct;
    /*embed*/ public ж<PublicStruct> PublicStruct;
}

partial struct ParentStructJ {
    /*embed*/ internal ж<privateStruct> privateStruct;
    /*embed*/ public ж<PublicStruct> PublicStruct;
    public PublicStruct Public;
    internal privateStruct @private;
}

public static ж<ParentStructG> NewParentStructG() {
    return Ꮡ(new ParentStructG(@new<privateStruct>()));
}
public static ж<ParentStructH> NewParentStructH() {
    return Ꮡ(new ParentStructH(@new<PublicStruct>()));
}
public static ж<ParentStructI> NewParentStructI() {
    return Ꮡ(new ParentStructI(@new<privateStruct>(), @new<PublicStruct>()));
}
public static ж<ParentStructJ> NewParentStructJ() {
    return Ꮡ(new ParentStructJ(
        privateStruct: @new<privateStruct>(), PublicStruct: @new<PublicStruct>()
    ));
}
internal static void SetPrivate⁔(/*this*/ ref privateStruct s, nint i) { s.@private = i; }
internal static void SetPrivate⁔(/*this*/ ref PublicStruct s, nint i) { s.@private = i; }
internal static void SetPrivate⁔(/*this*/ ref ParentStructC s, nint i) { s.@private = i; }
internal static void SetPrivate⁔(/*this*/ ref ParentStructD s, nint i) { s.@private = i; }
internal static void SetPrivate⁔(/*this*/ ref ParentStructF s, nint i) { s.@private = i; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ж<ParentStructA> Ꮡs) { return Ꮡs.ᏑprivateStruct; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ж<ParentStructC> Ꮡs) { return Ꮡs.ᏑprivateStruct; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ж<ParentStructE> Ꮡs) { return Ꮡs.ᏑprivateStruct; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ж<ParentStructF> Ꮡs) { return Ꮡs.ᏑprivateStruct; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ref ParentStructG s) { return s.privateStruct; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ref ParentStructI s) { return s.privateStruct; }
internal static ж<privateStruct> PrivateStruct⁔(/*this*/ ref ParentStructJ s) { return s.privateStruct; }
internal static ж<privateStruct> Private⁔(/*this*/ ж<ParentStructJ> Ꮡs) { return Ꮡs.Ꮡprivate; }

} // end teststructs_package
