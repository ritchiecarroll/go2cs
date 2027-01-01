namespace go.ForeignDefinedEmbedNames;

using lib3 = go.ForeignDefinedEmbedNames.lib3_package;
using go.ForeignDefinedEmbedNames;

partial class own_package {

partial struct B19 {
    /*embed*/ public ж<go.ForeignDefinedEmbedNames.lib3_package.AD16> AD16;
    public nint ID;
}

internal static @string Kind⁔(/*this*/ ref B19 v) { return "B19.Kind"; }
internal static @string Tag⁔(/*this*/ B19 v) { return "B19.Tag"; }

public static ж<B19> NewB19() { return Ꮡ(new B19(lib3.New16("k"), 1)); }

partial struct b0 {
    public @string Kind;
}
public partial struct b7 {
    /*embed*/ internal b0 b0;
}
public partial struct bd17 /*b7*/;
partial struct BD18 /*bd17*/;

internal static @string Kind⁔(/*this*/ ref BD18 v) { return "BD18.Kind"; }

public static ж<BD18> NewBD18() { return Ꮡ(new BD18(new b7(new b0("deep")))); }

partial struct BD19 /*BD18*/;

public static partial @string Method() {
    var v = NewBD18();
    
    var vʗ1 = v;
    var f = [GoWrapper("(*BD18).Kind-fm")] () => vʗ1.Kind();
    ref var w = ref heap<BD18>(v.Value, out var Ꮡw);
    var g = Ꮡw.Kind;
    var x = (BD19)w;
    x.Kind += "!"u8;
    return f() + g() + (~v).b0.Kind + x.Kind;
}

partial struct B20 {
    /*embed*/ internal b20 b20;
}
partial struct b20 {
    /*embed*/ internal b21 b21;
}
partial struct b21 {
    public @string Tag;
}

internal static @string Tag⁔(/*this*/ b20 v) { return "b20.Tag"; }

public static B20 NewB20() { return new B20(new b20(new b21("x"))); }

partial struct @base {
    public nint ID, V;
}
partial struct mid {
    /*embed*/ internal @base @base;
}
partial struct Top {
    /*embed*/ internal mid mid;
}
partial struct Def /*Top*/;
partial struct PT {
    /*embed*/ internal ж<mid> mid;
}

public static PT NewPT() { return new PT(Ꮡ(new mid(new @base(31, 32)))); }

partial struct PE {
    /*embed*/ internal ж<mid> mid;
    public @string Note;
}

public static PE NewPE() { return new PE(Ꮡ(new mid(new @base(41, 42))), "n"); }

partial struct L {
    public nint ID, V;
}
partial struct hidBase {
    /*embed*/ public L L;
}
partial struct hidDef /*hidBase*/;
partial struct PubDef {
    /*embed*/ internal hidDef hidDef;
}
partial struct PtrDef {
    /*embed*/ internal ж<hidDef> hidDef;
}

public static PubDef NewPubDef() { return new PubDef(new hidDef(new hidBase(new L(2, 3)))); }
public static PtrDef NewPtrDef() { return new PtrDef(Ꮡ(new hidDef(new hidBase(new L(2, 3))))); }
internal static nint Get⁔(/*this*/ PubDef p) { return p.ID; }

partial struct hidMid {
    /*embed*/ public L L;
}
partial struct hidDeep {
    /*embed*/ internal hidMid hidMid;
}
partial struct hidDeepDef /*hidDeep*/;
partial struct PubDeep {
    /*embed*/ internal hidDeepDef hidDeepDef;
}

public static PubDeep NewPubDeep() { return new PubDeep(new hidDeepDef(new hidDeep(new hidMid(new L(51, 52))))); }

} // end own_package
