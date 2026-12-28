namespace go;

using fmt = fmt_package;

partial class main_package {

internal static bool a1(any a) {
    var (_, ok) = a._<slice<askSlice_type>>(ᐧ);
    return ok;
}

internal static bool a2(any a) {
    var (_, ok) = a._<ж<askPkgPtr_type>>(ᐧ);
    return ok;
}

internal partial struct a3_type /*dyn*/ {
    public nint I;
}

internal static bool a3(any a) {
    var (_, ok) = a._<ж<a3_type>>(ᐧ);
    return ok;
}

internal partial struct a4_type /*dyn*/ {
    public nint J;
}

internal static bool a4(any a) {
    var (_, ok) = a._<ж<a4_type>>(ᐧ);
    return ok;
}

internal partial struct a5_type /*dyn*/ {
    public nint K;
}

internal static bool a5(any a) {
    var (_, ok) = a._<slice<ж<a5_type>>>(ᐧ);
    return ok;
}

internal static bool a6(any a) {
    var (_, ok) = a._<ж<askPlain_type>>(ᐧ);
    return ok;
}

internal static slice<askSlice_type> v1 = [new()];
internal static ж<askPkgPtr_type> v2 = Ꮡ(new askPkgPtr_type());
internal static ж<a3_type> v3 = @new<a3_type>();
internal static readonly ж<a4_type> Ꮡv4 = new StaticBox<a4_type>(default(a4_type));
internal static ref a4_type v4 => ref ((StaticBox<a4_type>)Ꮡv4).ValueSlot;
internal static slice<ж<a5_type>> v5 = [Ꮡ(new a5_type(1))];
internal static any v6 = Ꮡ(new askPlain_type());

public partial struct b1_type /*dyn*/ {
    public nint X;
}

internal static bool b1(any a) {
    var (_, ok) = a._<ж<b1_type>>(ᐧ);
    return ok;
}

internal static bool b2(any a) {
    var (_, ok) = a._<ж<Holder_F>>(ᐧ);
    return ok;
}

public partial struct b3_type /*dyn*/ {
    public nint Z;
}

internal partial struct b3_typeᴛ1 /*dyn*/ {
    public @string Z;
}

internal partial struct b3_typeᴛ2 /*dyn*/ {
    public nint Z; /*`json:"z"`*/
}

internal static @string b3(any a) {
    switch (a.type()) {
    case {} ᴛ0 when ᴛ0._<ж<b3_type>>(out var _): {
        return "z";
    }
    case {} ᴛ0 when ᴛ0._<ж<b3_typeᴛ1>>(out var _): {
        return "zs";
    }
    case {} ᴛ0 when ᴛ0._<ж<b3_typeᴛ2>>(out var _): {
        return "tag";
    }}

    return "-";
}

public static ж<b1_type> Pub = Ꮡ(new b1_type(1));

public partial struct Holder_F /*dyn*/ {
    public slice<nint> Y;
}

partial struct Holder {
    public ж<Holder_F> F;
}

public static ж<b3_type> Make() { return Ꮡ(new b3_type()); }
public static ж<Holder_F> M(this Holder _) { return Ꮡ(new Holder_F()); }

internal static bool @is<T>(any a) {
    var (_, ok) = a._<T>(ᐧ, []);
    return ok;
}

internal partial struct mk_type /*dyn*/ {
    public nint G;
}

internal static any mk() { return Ꮡ(new mk_type(1)); }

internal static bool same(any a) {
    var p = a._<ж<askPlain_type>>();
    p.Value.N = 9;
    return AreEqual(a, ((any)p.OrTypedNil()));
}

internal partial struct forms_type /*dyn*/ {
    public @string G;
}

internal static void forms() {
    fmt.Println(b1(Pub.OrTypedNil()), b2(new Holder(Ꮡ(new Holder_F())).F.OrTypedNil()), b2(new Holder().M().OrTypedNil()), b3(Make().OrTypedNil()), b3(Ꮡ(new b3_typeᴛ1())), b3(Ꮡ(new b3_typeᴛ2())));
    fmt.Println(@is<ж<mk_type>>(mk()), @is<ж<forms_type>>(mk()), @is<mk_type>(mk()));
    fmt.Println(same(v6), (~v6._<ж<askPlain_type>>()).N);
    var m = new map<any, nint>{[v6] = 1};
    fmt.Println(m[v6._<ж<askPlain_type>>().OrTypedNil()]);
}

internal static void main() {
    fmt.Println(a1(v1), a2(v2.OrTypedNil()), a3(v3.OrTypedNil()), a4(Ꮡv4), a5(v5), a6(v6));
    forms();
    functions();

    ownTypes();
    unnamedAfterOwnTypes();
}

} // end main_package
