namespace go.NearerNamespaceRoot.sigs.NearerNamespaceRoot;

using defaults = go.NearerNamespaceRoot.defaults_package;
using gentype = go.NearerNamespaceRoot.gentype_package;
using meta = go.NearerNamespaceRoot.meta_package;
using go.NearerNamespaceRoot;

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
    ref var gv = ref heap<meta.GroupVersion>(defaults.Version, out var Ꮡgv);
    var at = Ꮡgv;
    ref var owner = ref heap<meta.Meta>(defaults.Owner().Value, out var Ꮡowner);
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

partial interface Handler {
    @string Handle(any at);
}

partial struct handlerFor<T> {
    internal nint calls;
    internal Func<T, @string> name;
}

internal static partial @string Handle⁔<T>(/*this*/ ref handlerFor<T> h, any at) {
    h.calls++;

    return h.name(at._<T>([]));
}

internal delegate @string naming<T>(T _);

internal static partial @string Handle⁔<T>(/*this*/ naming<T> n, any at) { return n(at._<T>([])); }

internal static Handler newHandler<T>(Func<T, @string> name) { return new handlerForжHandler<T>(Ꮡ(new handlerFor<T>(name: name))); }

internal static partial @string objectName(meta.Object o) { return o.GetName(); }

public static partial (@string, @string, @string, nint) Handled() {
    var counted = Ꮡ(new handlerFor<meta.Object>(name: objectName));

    Handler handler = new handlerForжHandler<go.NearerNamespaceRoot.meta_package.Object>(counted);
    var g = Ꮡ(new Gateway(name: "h"));

    return (handler.Handle(g.OrTypedNil()), newHandler<meta.Object>(objectName).Handle(g.OrTypedNil()), ((Handler)new namingᴠHandler<meta.Object>(new naming<meta.Object>(objectName))).Handle(g.OrTypedNil()), counted.calls);
}

} // end typed_package
