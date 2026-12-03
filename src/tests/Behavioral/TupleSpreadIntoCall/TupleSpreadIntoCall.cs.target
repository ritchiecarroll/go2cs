namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Node {
    internal nint a, b;
}

internal static (nint, nint) parts() {
    return (3, 4);
}

internal static ж<Node> makeNode(nint a, nint b) {
    return Ꮡ(new Node(a: a, b: b));
}

internal static nint combine(nint a, nint b) {
    return a * 10 + b;
}

internal static ж<Node> build() {
    var (ᴛ1, ᴛ2) = parts();
    var r = makeNode(ᴛ1, ᴛ2);
    return r;
}

internal static void record(nint a, nint b) {
    fmt.Println("recorded:", a, b);
}

internal static (nint, nint) tupleᴛ1ʗ = parts();
internal static nint g = combine(tupleᴛ1ʗ.Item1, tupleᴛ1ʗ.Item2);

partial struct tn {
    internal nint n;
}

internal static @string String(this ж<tn> Ꮡp) {
    ref var p = ref Ꮡp.DerefOrNull();

    if (Ꮡp == nil) {
        return "tn<nil>";
    }
    return fmt.Sprint("tn", p.n);
}

internal static (ж<tn>, ж<tn>) twoNil() { return (default, Ꮡ(new tn(n: 2))); }

internal static @string nTwo(any a, any b) { return fmt.Sprintf("%T %v %v %v"u8, a, a == nil, b, b == nil); }

internal static @string sTwo(fmt.Stringer a, fmt.Stringer b) { return a.String() + " "u8 + b.String(); }

internal static (U, U) pairU<U>(U u) {
    u = u.ΔCopy();

    return (u, u);
}

internal static @string spreadU<U>(U u) {
    var (ᴛ3, ᴛ4) = pairU(u);
    return nTwo((ᴛ3).OrTypedNilOf(), (ᴛ4).OrTypedNilOf());
}

internal static (ж<T>, ж<T>) pairP<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{ return (p, default); }

internal static @string spreadP<T>(ж<T> p)
    /* where P : *T (erased: P renders as ж<T>) */
{
    var (ᴛ5, ᴛ6) = pairP<T>(p);
    return nTwo(ᴛ5.OrTypedNil(), ᴛ6.OrTypedNil());
}

internal static void show(any a, fmt.Stringer b) { fmt.Println("deferred spread", nTwo(a, default), b.String()); }

internal static void deferred() { GoFrame ᒐ = default; try {
    defer(ᴛ1 => show(ᴛ1.Item1.OrTypedNil(), new tnжStringer(ᴛ1.Item2)), twoNil(), ref ᒐ);
    fmt.Println("before the deferred spread");
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } }

internal static void main() {
    var n = build();
    var (ᴛ7, ᴛ8) = parts();
    nint s = combine(ᴛ7, ᴛ8);
    fmt.Println(n.a, n.b, s);

    var (ᴛ9, ᴛ10) = parts();
    record(ᴛ9, ᴛ10);

    fmt.Println(g);

    var (ᴛ11, ᴛ12) = twoNil();
    var evalᴛ1 = nTwo(ᴛ11.OrTypedNil(), ᴛ12.OrTypedNil());
    var (ᴛ13, ᴛ14) = twoNil();
    fmt.Println("spread into interface", evalᴛ1, fmt.Sprint(ᴛ13.OrTypedNil(), ᴛ14.OrTypedNil()));
    var (ᴛ15, ᴛ16) = twoNil();
    fmt.Println("spread into a Stringer", sTwo(new tnжStringer(ᴛ15), new tnжStringer(ᴛ16)));
    ж<tn> ntn = default;
    fmt.Println("spread through generics", spreadU(ntn), spreadP<tn>(Ꮡ(new tn(n: 3))));
    deferred();
}

} // end main_package
