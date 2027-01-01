namespace go.InterfaceAsTypeArgument;

using context = context_package;

partial class proxysink_package {

partial interface Backend<T> {
    void Put(context.Context _Δp0, T _Δp1);
}

partial struct Proxy<T> {
    internal Backend<T> backend;
    internal slice<T> queue;
}

public static ж<Proxy<T>> New<T>(Backend<T> b) { return Ꮡ(new Proxy<T>(backend: b)); }

internal static void Put⁔<T>(/*this*/ ref Proxy<T> p, context.Context ctx, T v) { p.queue = append(p.queue, v.ΔCopy()); }

internal static partial nint Run⁔<T>(/*this*/ ref Proxy<T> p, context.Context ctx) {
    foreach (var (_, v) in range(p.queue)) {
        p.backend.Put(ctx, v);
    }
    nint n = len(p.queue);
    p.queue = default;
    return n;
}

} // end proxysink_package
