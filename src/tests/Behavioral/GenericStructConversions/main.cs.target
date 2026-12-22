namespace go;

using fmt = fmt_package;
using gsclib = GenericStructConversions.gsclib_package;
using GenericStructConversions;

partial class main_package {

partial struct A<T> {
    public T V;
}

partial struct B<T> {
    public T V;
}

partial struct Two<K, V> {
    public V ΔV;
}

partial struct Plain {
    public nint V;
}

partial struct Loc<T> {
    public T X, Y;
}

partial struct Over<T> /*A<T>*/;

partial struct Node<T> {
    public T Val;
    public ж<Node<T>> Next;
    public slice<@string> Tags;
}

partial struct Link<T> {
    public T Val;
    public ж<Node<T>> Next;
    public slice<@string> Tags;
}

partial struct @base<T> {
    public T ID;
}

partial struct Left<T> {
    /*embed*/ internal @base<T> @base;
    public @string Name;
}

partial struct Right<T> {
    /*embed*/ internal @base<T> @base;
    public @string Name;
}

public static T Get<T>(this A<T> a) { return a.V.ΔCopy(); }

partial interface getter {
    nint Get();
}

internal static A<T> toA<T>(B<T> b) {
    b = b.ΔClone();

    return (A<T>)b;
}

internal static gsclib.Pt<T> toPt<T>(Loc<T> l) {
    l = l.ΔClone();

    return (gsclib.Pt<T>)l;
}

internal static A<array<T>> grid<T>(B<array<T>> b) {
    b = b.ΔClone();

    return ((A<array<T>>)b).ΔClone();
}

internal static @string show(A<@string> a) { return "<"u8 + a.V + ">"u8; }

internal partial struct main_type /*dyn*/ {
    public nint V;
}

internal static partial void main() {
    var a = (A<nint>)new B<nint>(V: 5);
    fmt.Printf("%v %T\n"u8, a, a);
    fmt.Println(((Plain)a).V, ((A<nint>)new Plain(V: 6)).V, ((A<nint>)new Over<nint>(new A<nint>(V: 7))).V, ((Over<nint>)a).V);
    fmt.Println(((A<nint>)new Two<@string, nint>(ΔV: 8)).V, ((Two<@string, nint>)a).ΔV, ((A<nint>)new B<nint>(V: 9)).Get());

    fmt.Println(toA<@string>(new B<@string>(V: "s")).V, toA<float64>(new B<float64>(V: 1.5D)).V, show((A<@string>)new B<@string>(V: "arg")));

    var pt = (gsclib.Pt<nint>)new Loc<nint>(X: 1, Y: 2);
    fmt.Println(pt, (Loc<nint>)pt, (gsclib.Raw)new Loc<nint>(X: 5, Y: 6), (Loc<nint>)new gsclib.Raw(X: 7, Y: 8));
    fmt.Println(toPt<@string>(new Loc<@string>(X: "x", Y: "y")));

    var n = new Node<@string>(Val: "head", Next: Ꮡ(new Node<@string>(Val: "tail")), Tags: ["t"]);
    var l = (Link<@string>)n;
    l.Next.Val = "shared";
    l.Val = "copy";
    fmt.Println(n.Val, n.Next.Val, l.Val, ((Node<@string>)l).Next.Val, l.Tags);

    var r = (Right<nint>)new Left<nint>(new @base<nint>(ID: 3), "left");
    fmt.Println(r.ID, r.Name);

    var b = new B<array<nint>>(V: array<nint>([1, 2]));
    var c = ((A<array<nint>>)b).ΔClone();
    c.V[0] = 9;
    var d = grid<nint>(b);
    d.V[1] = 9;
    fmt.Println(b, c, d);

    getter g = new Aᴠgetter(((A<nint>)new B<nint>(V: 10)));
    var @as = slice<A<nint>>([(A<nint>)new B<nint>(V: 11), new(V: 12)]);
    var m = new map<@string, A<nint>>{["k"] = ((A<nint>)new Two<bool, nint>(ΔV: 13))};
    fmt.Println(g.Get(), @as, m["k"], ((A<nint>)new B<nint>(V: 14)) == a, AreEqual(((any)((A<nint>)new B<nint>(V: 5))), ((any)a)));

    var p = Ꮡ(new B<nint>(V: 15)).Reinterpret<B<nint>, A<nint>>();
    p.V++;
    fmt.Println(p.V, ((main_type)a).V, ((A<nint>)new main_type(V: 16)).V);
}

} // end main_package
