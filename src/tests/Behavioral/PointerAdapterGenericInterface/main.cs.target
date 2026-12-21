namespace go;

using fmt = fmt_package;
using cache = PointerAdapterGenericInterface.cache_package;
using PointerAdapterGenericInterface;

partial class main_package {

partial struct pod {
    internal @string name;
}

internal static @string GetName(this ref pod p) { return p.name; }

partial struct svc {
    internal @string name;
}

internal static @string GetName(this ref svc s) { return "svc "u8 + s.name; }

internal static partial void main() {
    var pods = cache.NewTypedInformer<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>(cache.NewInformer("pods"));
    pods.AddTyped(Ꮡ(new pod(name: "a")));
    pods.AddTyped(Ꮡ(new pod(name: "b")));
    fmt.Println(pods.Run(), pods.Names(), pods.First().Key());

    var svcs = cache.NewTypedInformer<ж<svc>, cache.ObjectΔshapeDyn<ж<svc>>>(cache.NewInformer("svcs"));
    svcs.AddTyped(Ꮡ(new svc(name: "s1")));
    fmt.Println(svcs.Run(), svcs.Names(), svcs.First().Key());

    var nodes = cache.NewValueTypedInformer<ж<svc>, cache.ObjectΔshapeDyn<ж<svc>>>(cache.NewInformer("nodes"));
    nodes.AddTyped(Ꮡ(new svc(name: "n1")));
    fmt.Println(nodes.Run(), nodes.Names(), nodes.First().Key());

    cache.Informer i = pods;
    fmt.Println(i.Run());
    var (_, typed) = i._<cache.TypedInformer<ж<pod>, cache.ObjectΔshapeDyn<ж<pod>>>>(ᐧ);
    var (_, other) = i._<cache.TypedInformer<ж<svc>, cache.ObjectΔshapeDyn<ж<svc>>>>(ᐧ);
    fmt.Println("typed:", typed, other);
}

} // end main_package
