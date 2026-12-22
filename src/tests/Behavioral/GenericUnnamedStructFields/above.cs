namespace go;

partial class main_package {

internal partial struct paired_type<A, B> /*dyn*/ {
    public B K;
    public A V;
}

internal static ж<Pair<B, A>> paired<A, B>(B k, A v) {
    k = k.ΔCopy();
    v = v.ΔCopy();

    var p = @new<Pair<B, A>, A>();
    p.E = append(p.E, new paired_type<A, B>(k.ΔCopy(), v.ΔCopy()));
    return p;
}

} // end main_package
