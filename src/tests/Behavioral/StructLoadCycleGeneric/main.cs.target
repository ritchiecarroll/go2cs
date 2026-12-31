namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Wrap<T> {
    internal nint n;
    internal slice<T> items;
    internal ж<T> last;
}

public static void Add<T>(this ref Wrap<T> w, T t) {
    w.items = append(w.items, t.ΔCopy());
    w.n++;
    w.last = Ꮡ(w.items, len(w.items) - 1);
}

public static nint Len<T>(this Wrap<T> w) { return len(w.items); }

partial struct A {
    internal B b;
    internal nint v;
}
partial struct B {
    [global::go.golib.GoTwinField(typeof(Wrap<A>), "kids")] internal Wrap<EmptyStruct> ᵂkids;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] internal readonly ref Wrap<A> kids => ref global::go.golib.GoTwin.Shape<Wrap<EmptyStruct>, Wrap<A>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂkids));
    [global::go.golib.GoTwinField(typeof(List<A>), "List")] internal List<EmptyStruct> ᵂList;
    [global::System.Diagnostics.CodeAnalysis.UnscopedRef] public readonly ref List<A> List => ref global::go.golib.GoTwin.Shape<List<EmptyStruct>, List<A>>(ref global::System.Runtime.CompilerServices.Unsafe.AsRef(in ᵂList));
    internal @string s;
}
partial struct List<T> /*[]T*/;

public static nint Count<T>(this List<T> l) { return len(l); }

internal static void main() {
    tree();
    shapes();
    constraints();
    packages();
    blanks();
    kept();
}

internal static partial void tree() {
    ref var a = ref heap<A>(new A(v: 1), out var Ꮡa);
    a.b.kids.Add(new A(v: 2));
    a.b.kids.Add(new A(v: 3));
    a.b.kids.items[0].v = 9;
    a.b.kids.items = append(a.b.kids.items, new A(v: 4));
    ref var c = ref heap<A>(a, out var Ꮡc);
    c.b.kids.n = 77;
    c.b.List = append(c.b.List, a, c);
    c.b.List[0].b.kids.Add(new A(v: 5));
    var p = Ꮡc.Ꮡb.Ꮡkids;
    p.n++;
    var q = Ꮡa.Ꮡb;
    q.kids.n += 5;
    var evalᴛ1 = a.b.kids.Len();
    var evalᴛ2 = c.b.List.Count();
    fmt.Println(a.b.kids.n, c.b.kids.n, evalᴛ1, c.b.kids.items[2].v, evalᴛ2, len(c.b.List[0].b.kids.items), a.b.kids.last.v);
    var w = a.b.kids;
    w.n = 0;
    fmt.Println(a.b.kids.n, w.n, new B(kids: new Wrap<A>(n: 3)).kids.n, len(new A().b.List));
    var f = Ꮡa.Ꮡb.Ꮡkids.Add;
    f(new A(v: 6));
    fmt.Printf("%v %+v\n"u8, a.b.kids.items[3], new B(s: "x"));
    fmt.Printf("%T %T\n"u8, a.b.kids, c.b.List);
}

} // end main_package
