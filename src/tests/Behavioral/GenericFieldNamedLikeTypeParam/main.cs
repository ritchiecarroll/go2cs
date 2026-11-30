namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Pair<K, V> {
    public K K;
    public V V;
}

public static @string String<K, V>(this Pair<K, V> p) { return fmt.Sprint((p.K).OrTypedNilOf(), "=", (p.V).OrTypedNilOf()); }

partial struct Outer {
    /*embed*/ public Pair<@string, nint> Pair;
    public nint N;
}

partial struct Arr<A> {
    public array<A> A = new(2);
}

partial struct Other<E> {
    public E T;
}

internal static void main() {
    var p = new Pair<@string, nint>(K: "a", V: 1);
    fmt.Println(p.K, p.V);
    fmt.Println(p);

    var pos = new Pair<nint, bool>(1, true);
    fmt.Println(pos.K, pos.V);

    var o = new Outer(Pair: p, N: 2);
    o.K = "b";
    fmt.Println(o.K, o.V, o.N);

    var t = reflect.TypeOf(p);
    fmt.Println(t.Field(0).Name, t.Field(1).Name);
    fmt.Printf("%+v\n"u8, new Other<nint>(T: 5));

    var a = new Arr<nint>(A: array<nint>([1, 2]));
    var b = a.ΔClone();
    b.A[0] = 9;
    fmt.Println(a.A, b.A);

    var m = new map<Pair<nint, nint>, @string>{[new(K: 1, V: 2)] = "x"};
    fmt.Println(m[new Pair<nint, nint>(1, 2)]);

    var ptr = Ꮡ(new Pair<@string, @string>(K: "k"));
    ptr.V = "v";
    fmt.Println(ptr.Value);
}

} // end main_package
