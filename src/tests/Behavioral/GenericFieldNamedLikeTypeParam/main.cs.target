namespace go;

using fmt = fmt_package;
using reflect = reflect_package;

partial class main_package {

partial struct Pair<K, V> {
    public K ΔK;
    public V ΔV;
}

public static @string String<K, V>(this Pair<K, V> p) {
    p = p.ΔClone();

    return fmt.Sprint((p.ΔK.ΔCopy()).OrTypedNilOf(), "=", (p.ΔV.ΔCopy()).OrTypedNilOf());
}

partial struct Outer {
    /*embed*/ public Pair<@string, nint> Pair;
    public nint N;
}

partial struct SP /*Pair<@string, nint>*/;

partial struct Arr<A> {
    public array<A> ΔA = new(2);
}

partial struct Other<E> {
    public E T;
}

internal static partial void main() {
    var p = new Pair<@string, nint>(ΔK: "a", ΔV: 1);
    fmt.Println(p.ΔK, p.ΔV);
    fmt.Println(p);

    var pos = new Pair<nint, bool>(1, true);
    fmt.Println(pos.ΔK, pos.ΔV);

    var o = new Outer(Pair: p, N: 2);
    o.ΔK = "b";
    fmt.Println(o.ΔK, o.ΔV, o.N);

    var sp = new SP(new Pair<@string, nint>(ΔK: "s", ΔV: 1));
    sp.ΔV++;
    fmt.Println(sp.ΔK, sp.ΔV);

    var t = reflect.TypeOf(p);
    fmt.Println(t.Field(0).Name, t.Field(1).Name);
    fmt.Printf("%+v\n"u8, new Other<nint>(T: 5));

    var a = new Arr<nint>(ΔA: array<nint>([1, 2]));
    var b = a.ΔClone();
    b.ΔA[0] = 9;
    fmt.Println(a.ΔA, b.ΔA);

    var m = new map<Pair<nint, nint>, @string>{[new(ΔK: 1, ΔV: 2)] = "x"};
    fmt.Println(m[new Pair<nint, nint>(1, 2)]);

    var ptr = Ꮡ(new Pair<@string, @string>(ΔK: "k"));
    ptr.ΔV = "v";
    fmt.Println(ptr.Value);
}

} // end main_package
