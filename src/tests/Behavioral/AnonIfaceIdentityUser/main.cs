namespace go;

using fmt = fmt_package;
using lib = AnonIfaceIdentityLib_package;
using AnonIfaceIdentityLib = AnonIfaceIdentityLib_package;

partial class main_package {


partial struct local {
    internal AnonIfaceIdentityLib_package.Options_Resolver resolver;
}


partial struct embedded {
    public AnonIfaceIdentityLib_package.Options_Resolver TypeResolver;
}

partial interface byName {
    (nint, error) FindByName(@string name);
}

internal static partial void main() {
    var t = new lib.Table(Base: 10);

    var l = new local(resolver: new AnonIfaceIdentityLib_TableᴠOptions_Resolver(t));
    fmt.Println("method list -> lib field:", lib.Use(new lib.Options(Resolver: l.resolver, Depth: 2)));

    var e = new embedded(TypeResolver: new AnonIfaceIdentityLib_TableᴠOptions_Resolver(t));
    fmt.Println("embedding -> lib field:", lib.Use(new lib.Options(Resolver: e.TypeResolver, Depth: 3)));

    var back = new local(resolver: new lib.Options(Resolver: new AnonIfaceIdentityLib_TableᴠOptions_Resolver(t)).Resolver);
    var (n, _) = back.resolver.FindByName("xy");
    fmt.Println("lib field -> local:", n);

    var got = lib.Get(new lib.Options(Resolver: e.TypeResolver));
    var l2 = new local(resolver: got);
    var (s, _) = l2.resolver.FindByNumber(5);
    fmt.Println("lib result -> local:", s);

    local nilLocal = default;
    fmt.Println("nil method list -> lib field:", lib.Use(new lib.Options(Resolver: nilLocal.resolver)));
    fmt.Println("nil stays nil:", lib.Get(new lib.Options(Resolver: nilLocal.resolver)) == nil);

    byName bn = AnonIfaceIdentityLib_Options_ResolverᴠbyName.ᐧFrom(l.resolver);
    var (k, _) = bn.FindByName("four");
    fmt.Println("foreign anonymous -> local named:", k);

    byName bnNil = AnonIfaceIdentityLib_Options_ResolverᴠbyName.ᐧFrom(nilLocal.resolver);
    fmt.Println("foreign anonymous nil -> local named stays nil:", bnNil == nil);

    byName bn2 = AnonIfaceIdentityLib_Options_ResolverᴠbyName.ᐧFrom(lib.Get(new lib.Options(Resolver: new AnonIfaceIdentityLib_TableᴠOptions_Resolver(t))));
    var (k2, _) = bn2.FindByName("x");
    fmt.Println("lib result -> local named:", k2);

    var (_, ok) = got._<lib.Table>(ᐧ);
    fmt.Printf("dynamic type survives: %v %T\n"u8, ok, got);
}

} // end main_package
