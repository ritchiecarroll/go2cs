namespace go;

using json = encoding.json_package;
using fmt = fmt_package;
using reflect = reflect_package;
using encoding;

partial class main_package {

partial struct Expected<T> {
    public bool Null;
    public T Value;
}
partial struct C {
    public Expected<slice<@string>> E;
    [global::go.golib.GoTwinField(typeof(Expected<slice<F>>), "Back")] internal Expected<slice<EmptyStruct>> ᵂBack;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref Expected<slice<F>> Back => ref global::go.golib.GoTwin.Shape<Expected<slice<EmptyStruct>>, Expected<slice<F>>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂBack));
}
partial struct F {
    public Expected<C> M;
    public nint N;
}
partial struct E1<T> {
    public slice<T> V;
}
partial struct G1<T> {
    public G2<T> B;
    public T X;
}
partial struct G2<T> {
    [global::go.golib.GoTwinField(typeof(E1<>), "A")] internal E1<EmptyStruct> ᵂA;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref E1<G1<T>> A => ref global::go.golib.GoTwin.Shape<E1<EmptyStruct>, E1<G1<T>>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂA));
}
partial struct H1<T> {
    public H2<T> B;
    public T X;
}
partial struct H2<T> {
    [global::go.golib.GoTwinField(typeof(E1<H1<nint>>), "A")] internal E1<EmptyStruct> ᵂA;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref E1<H1<nint>> A => ref global::go.golib.GoTwin.Shape<E1<EmptyStruct>, E1<H1<nint>>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂA));
}

partial struct Pair<K, V> {
    public K Key;
    public slice<V> Vals;
    public map<K, V> M;
}
partial struct Deep<T> {
    public Pair<@string, T> P;
    public E1<T> E;
    public Func<T, nint> F; /*`json:"-"`*/
    public array<ж<T>> A = new(2);
    public array<nint> Z = new(3);
}
partial struct Node {
    public Link L;
    public @string Name;
}
partial struct Link {
    [global::go.golib.GoTwinField(typeof(Pair<nint, Node>), "P")] internal Pair<nint, EmptyStruct> ᵂP;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref Pair<nint, Node> P => ref global::go.golib.GoTwin.Shape<Pair<nint, EmptyStruct>, Pair<nint, Node>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂP));
    [global::go.golib.GoTwinField(typeof(Deep<Node>), "D")] internal Deep<EmptyStruct> ᵂD;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref Deep<Node> D => ref global::go.golib.GoTwin.Shape<Deep<EmptyStruct>, Deep<Node>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂD));
    [global::go.golib.GoTwinField(typeof(chan2<Node>), "C")] internal chan2<EmptyStruct> ᵂC;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref chan2<Node> C => ref global::go.golib.GoTwin.Shape<chan2<EmptyStruct>, chan2<Node>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂC));
}
public partial struct chan2<T> {
    internal channel<T> c;
    internal map<@string, slice<T>> m;
}
partial struct Tree_In /*dyn*/ {
    [global::go.golib.GoTwinField(typeof(E1<Tree>), "Kids")] internal E1<EmptyStruct> ᵂKids;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref E1<Tree> Kids => ref global::go.golib.GoTwin.Shape<E1<EmptyStruct>, E1<Tree>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂKids));
    public nint N;
}

partial struct Tree {
    public Tree_In In;
    public nint ID;
}

internal static partial void shapes() {
    var f = new F(N: 1);
    f.M.Value.Back.Value = append(f.M.Value.Back.Value, new F(N: 2), new F(N: 3));
    f.M.Value.E.Value = ["s"];
    var g = f;
    g.M.Value.Back.Null = true;
    g.M.Value.Back.Value[0].N = 20;
    fmt.Println(f.M.Value.Back.Null, g.M.Value.Back.Null, f.M.Value.Back.Value[0].N, len(f.M.Value.Back.Value));
    var (b, err) = json.Marshal(f);
    fmt.Println((@string)b, err);
    ref var back = ref heap(new F(), out var Ꮡback);
    fmt.Println(json.Unmarshal(b, Ꮡback), reflect.DeepEqual(f, back), back.M.Value.Back.Value[1].N);

    ref var x = ref heap<G1<@string>>(new G1<@string>(X: "x"), out var Ꮡx);
    x.B.A.V = append(x.B.A.V, new G1<@string>(X: "y"));
    var h = new H1<@string>(X: "h");
    h.B.A.V = append(h.B.A.V, new H1<nint>(X: 4));
    fmt.Println(x.B.A.V[0].X, h.B.A.V[0].X, x, h);
    fmt.Printf("%T %T\n"u8, x.B.A, h.B.A);
    var pa = Ꮡx.ᏑB.ᏑA;
    pa.V = append(pa.V, new G1<@string>(X: "z"));
    var ra = reflect.ValueOf(Ꮡx.ᏑB).Elem().Field(0).Addr().Interface()._<ж<E1<G1<@string>>>>();
    var evalᴛ1 = len(x.B.A.V);
    var evalᴛ2 = pa == ra;
    var evalᴛ3 = reflect.TypeOf(x.B);
    var evalᴛ4 = evalᴛ3.Field(0);
    fmt.Println(evalᴛ1, evalᴛ2, ra.V[1].X, evalᴛ4.Name);

    ref var n = ref heap<Node>(new Node(Name: "root"), out var Ꮡn);
    n.L.P = new Pair<nint, Node>(Key: 5, Vals: [new(Name: "a")], M: new map<nint, Node>{[1] = new(Name: "m")});
    n.L.D.P.Key = "k";
    n.L.D.Z[1] = 7;
    n.L.D.F = [GoFunc("shapes.func1")] (Node nΔ1) => {
        nΔ1 = nΔ1.ΔClone();
        return len(nΔ1.Name);
    };
    n.L.D.A[0] = Ꮡ(new Node(Name: "ptr"));
    n.L.C.m = new map<@string, slice<Node>>{["q"] = [n.ΔClone()]};
    n.L.C.c = new channel<Node>(1);
    n.L.C.c.ᐸꟷ(n.ΔClone());
    var m = n.ΔClone();
    m.L.D.Z[1] = 8;
    m.L.P.Key++;
    var evalᴛ5 = n.L.D.F(n);
    var evalᴛ6 = ᐸꟷ(m.L.C.c);
    fmt.Println(n.L.D.Z.Clone(), m.L.D.Z.Clone(), n.L.P.Key, m.L.P.Key, evalᴛ5, n.L.D.A[0].Name, (evalᴛ6).L.P.Vals[0].Name, m.L.C.m["q"][0].L.P.M[1].Name);
    var arr = array<Node>([n.ΔClone(), m.ΔClone()]);
    arr[0].L.D.Z[0] = 1;
    fmt.Println(n.L.D.Z, arr[0].L.D.Z, arr[1].L.D.Z);

    var t = new Tree(ID: 1);
    t.In.Kids.V = append(t.In.Kids.V, new Tree(ID: 2));
    fmt.Println(t.In.Kids.V[0].ID, t.In.N, t);

    var rt = reflect.TypeOf(new Link());
    foreach (var i in range(rt.NumField())) {
        fmt.Println(rt.Field(i).Name, rt.Field(i).Type);
    }
    var rv = reflect.ValueOf(Ꮡn).Elem().FieldByName("L").FieldByName("P");
    rv.FieldByName("Key").SetInt(42);
    var evalᴛ7 = rv.FieldByName("Vals");
    var evalᴛ8 = evalᴛ7.Len();
    var evalᴛ9 = rv.Type();
    var evalᴛ10 = rv.CanSet();
    fmt.Println(n.L.P.Key, evalᴛ8, evalᴛ9, evalᴛ10);
    rv.Set(reflect.ValueOf(new Pair<nint, Node>(Key: 1)));
    var evalᴛ11 = len(n.L.P.Vals);
    var evalᴛ12 = reflect.DeepEqual(n.L.P, m.L.P);
    fmt.Println(n.L.P.Key, evalᴛ11, evalᴛ12);
}

} // end main_package
