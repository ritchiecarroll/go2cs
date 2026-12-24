namespace go.NearerNamespaceRoot.sigs.NearerNamespaceRoot;

using defaults = go.NearerNamespaceRoot.defaults_package;
using gentype = go.NearerNamespaceRoot.gentype_package;
using go.NearerNamespaceRoot;
using meta = go.NearerNamespaceRoot.meta_package;

partial class typed_package {

partial struct Gateway {
    internal @string name;
    public nint N;
}

internal static @string GetName⁔(/*this*/ ref Gateway g) { return g.name; }

partial struct GatewayList {
    internal @string name;
    public slice<Gateway> Items;
}

internal static @string GetName⁔(/*this*/ ref GatewayList l) { return l.name; }

partial interface GatewayInterface {
    (ж<Gateway>, @string) Get();
    (ж<GatewayList>, @string) List();
}

partial struct gateways {
    /*embed*/ public ж<go.NearerNamespaceRoot.gentype_package.ClientWithList<ж<Gateway>, ж<GatewayList>, go.NearerNamespaceRoot.gentype_package.objectWithMetaΔshapeDyn<ж<Gateway>>, go.NearerNamespaceRoot.gentype_package.metaꓸObjectΔshapeDyn<ж<GatewayList>>>> ClientWithList;
    /*embed*/ public go.NearerNamespaceRoot.gentype_package.Pair<@string, go.NearerNamespaceRoot.gentype_package.Pair<nint, bool>> Pair;
}

public static GatewayInterface NewGateways() { return new gatewaysжGatewayInterface(newGateways()); }

internal static ж<gateways> newGateways() {
    return Ꮡ(new gateways(
        gentype.NewClientWithList<ж<Gateway>, ж<GatewayList>, gentype.objectWithMetaΔshapeDyn<ж<Gateway>>, gentype.metaꓸObjectΔshapeDyn<ж<GatewayList>>>("c:",
            [GoFunc("newGateways.func1")] () => Ꮡ(new Gateway("g", 1)),
            [GoFunc("newGateways.func2")] () => Ꮡ(new GatewayList("l", [new("i", 2)]))),
        new gentype.Pair<@string, gentype.Pair<nint, bool>>(First: "first", Second: new gentype.Pair<nint, bool>(First: 3, Second: true))
    ));
}

public static (@string, @string) Version() {
    ref var gv = ref heap<go.NearerNamespaceRoot.meta_package.GroupVersion>(defaults.Version, out var Ꮡgv);
    var at = Ꮡgv;
    ref var owner = ref heap<go.NearerNamespaceRoot.meta_package.Meta>(defaults.Owner().Value, out var Ꮡowner);
    var named = Ꮡowner;
    named.Name += "!"u8;

    var evalᴛ1 = at.Bump();
    var evalᴛ2 = owner.GetName();
    return (evalᴛ1 + " " + gv.Version, evalᴛ2);
}

public static (@string, nint, bool) Second() {
    var g = newGateways();

    return (g.First, g.Second.First, g.Second.Second);
}

} // end typed_package
