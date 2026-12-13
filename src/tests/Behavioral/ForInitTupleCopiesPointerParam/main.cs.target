namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct node {
    internal ж<node> parent;
    internal nint v;
}

internal static nint /*d*/ depth(this ж<node> Ꮡn) {
    nint d = default;
    ref var n = ref Ꮡn.DerefOrNull();

    for (; Ꮡn != nil; Ꮡn = n.parent, n = ref Ꮡn.DerefOrNull()) {
        d++;
    }
    return d;
}

internal static slice<nint> walk(ж<node> path) {
    slice<nint> @out = default;
    if (path != nil) {
        @out = new slice<nint>(path.depth());
        for ((nint k, var p) = (len(@out) - 1, path); k >= 0; k--) {
            @out[k] = p.v;
            p = p.parent;
        }
    }
    return @out;
}

internal static nint bump(ж<node> Ꮡpath) {
    ref var path = ref Ꮡpath.DerefOrNull();

    for ((nint k, var p) = (1, Ꮡpath); p != nil; (k, p) = (k + 1, p.parent)) {
        p.v += k * 10;
    }
    return path.v;
}

internal static nint bumpGen(ж<node> Ꮡpath)
    /* where P : *node (erased: P renders as ж<node>) */
{
    ref var path = ref Ꮡpath.DerefOrNull();

    for ((nint k, var p) = (1, Ꮡpath); p != nil; (k, p) = (k + 1, ((ж<node>)(p)).Value.parent.OrTypedNil())) {
        ((ж<node>)(p)).Value.v += k * 100;
    }
    return (path).v;
}

internal static void main() {
    var leaf = Ꮡ(new node(Ꮡ(new node(Ꮡ(new node(nil, 1)), 2)), 3));
    fmt.Println("walk:", walk(leaf), walk(nil));
    fmt.Println("bump:", bump(leaf), leaf.v, leaf.parent.v, leaf.parent.parent.v);
    fmt.Println("bumpGen:", bumpGen(leaf), leaf.v, leaf.parent.v, leaf.parent.parent.v);
}

} // end main_package
