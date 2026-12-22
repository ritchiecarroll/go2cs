namespace go;

using fmt = fmt_package;

partial class main_package {

partial struct Box<T> {
    public T V;
    internal nint n;
}

partial struct Pair<K, V> {
    public K Key;
    public V Val;
}

internal static slice<ж<Box<T>>> boxes<T>(T x) {
    return [Ꮡ(new Box<T>(V: x.ΔCopy())), Ꮡ(new Box<T>(x.ΔCopy(), 2)), Ꮡ(new Box<T>(n: 3, V: golib.GoTypeArgZero.Of<T>()))];
}

internal static map<K, ж<Pair<K, V>>> table<K, V>(K k, V v) {
    k = k.ΔCopy();

    return new map<K, ж<Pair<K, V>>>{[k.ΔCopy()] = Ꮡ(new Pair<K, V>(Key: k.ΔCopy(), Val: v.ΔCopy()))};
}

internal static /*[2]*/ array<ж<Box<T>>> @fixed<T>(T x) {
    return new array<ж<Box<T>>>(2){[1] = Ꮡ(new Box<T>(V: x.ΔCopy(), n: 1))};
}

internal static slice<ж<Pair<@string, any>>> boxed<T>(T x) {
    x = x.ΔCopy();

    return [Ꮡ(new Pair<@string, any>("x", (x.ΔCopy()).OrTypedNilOf())), Ꮡ(new Pair<@string, any>(Key: "y", Val: (x.ΔCopy()).OrTypedNilOf()))];
}

internal static slice<ж<Box<T>>> both<T>(this ж<Box<T>> Ꮡb, T x) {
    return [Ꮡb, Ꮡ(new Box<T>(V: x.ΔCopy()))];
}

internal static void main() {
    var arr = array<nint>([1, 2]);
    var b = boxes(arr);
    b[0].V[0] = 10;
    b[1].V[1] = 20;
    fmt.Println(arr, b[0].V, b[1].V, b[0].n, b[1].n, b[2].n);

    var t = table((@string)"k", arr);
    t["k"].Val[0] = 30;
    fmt.Println(arr, t["k"].Key, t["k"].Val);

    var f = @fixed((@string)"s");
    fmt.Println(f[0] == nil, f[1].V, f[1].n);

    var p = boxed(arr);
    arr[0] = 5;
    fmt.Println(arr.Clone(), p[0].Key, p[0].Val, p[1].Key, p[1].Val);

    var c = b[0].both(arr);
    c[1].V[0] = 6;
    fmt.Println(arr, c[0].V, c[1].V);
}

} // end main_package
